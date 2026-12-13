package powerlimit

import (
	"errors"
	"sync"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	"github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Config holds what differs between the LPC and LPP use cases
type Config struct {
	Name             string // used in log messages, e.g. "LPC"
	UseCase          model.UseCaseNameType
	Direction        model.EnergyDirectionType
	FailsafeLimitKey model.DeviceConfigurationKeyNameType

	// characteristic types for the nominal max, see characteristicType
	PowerNominalMax       model.ElectricalConnectionCharacteristicTypeType
	ContractualNominalMax model.ElectricalConnectionCharacteristicTypeType

	// do not support scenario 4, which is only recommended for a Controllable System
	NoNominalMax bool

	UseCaseSupportUpdate               api.EventType
	DataUpdateLimit                    api.EventType
	LimitWriteApprovalRequired         api.EventType
	ConfigurationWriteApprovalRequired api.EventType
	DataUpdateFailsafeLimit            api.EventType
	DataUpdateFailsafeDurationMinimum  api.EventType
	DataUpdateHeartbeat                api.EventType
}

// PowerLimit implements the Controllable System actor of the
// Limitation of Power Consumption (LPC) and Production (LPP) use cases
type PowerLimit struct {
	*usecase.UseCaseBase

	cfg Config

	pendingMux    sync.Mutex
	pendingLimits map[model.MsgCounterType]*spineapi.Message

	pendingDeviceConfigMux sync.Mutex
	pendingDeviceConfigs   map[model.MsgCounterType]*spineapi.Message

	heartbeatMux      sync.Mutex
	heartbeatEntity   spineapi.EntityRemoteInterface
	heartbeatReceived time.Time // local receipt time, the heartbeat timestamp is set by the remote clock
}

func New(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback, cfg Config) *PowerLimit {
	validActorTypes := []model.UseCaseActorType{model.UseCaseActorTypeEnergyGuard}
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeGridGuard,
		model.EntityTypeTypeCEM,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:  model.UseCaseScenarioSupportType(1),
			Mandatory: true,
		},
		{
			Scenario:  model.UseCaseScenarioSupportType(2),
			Mandatory: true,
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(3),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeDeviceDiagnosis},
		},
	}
	if !cfg.NoNominalMax {
		useCaseScenarios = append(useCaseScenarios, api.UseCaseScenario{
			Scenario:  model.UseCaseScenarioSupportType(4),
			Mandatory: true,
		})
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeControllableSystem,
		cfg.UseCase,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		cfg.UseCaseSupportUpdate,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &PowerLimit{
		UseCaseBase:          usecase,
		cfg:                  cfg,
		pendingLimits:        make(map[model.MsgCounterType]*spineapi.Message),
		pendingDeviceConfigs: make(map[model.MsgCounterType]*spineapi.Message),
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *PowerLimit) loadControlServerAndLimitId() (lc *server.LoadControl, limitid model.LoadControlLimitIdType, err error) {
	limitid = model.LoadControlLimitIdType(0)

	lc, err = server.NewLoadControl(e.LocalEntity)
	if err != nil {
		return
	}

	filter := model.LoadControlLimitDescriptionDataType{
		LimitType:      util.Ptr(model.LoadControlLimitTypeTypeSignDependentAbsValueLimit),
		LimitCategory:  util.Ptr(model.LoadControlCategoryTypeObligation),
		LimitDirection: util.Ptr(e.cfg.Direction),
		ScopeType:      util.Ptr(model.ScopeTypeTypeActivePowerLimit),
	}
	descriptions, err := lc.GetLimitDescriptionsForFilter(filter)
	if err != nil {
		return
	}
	if len(descriptions) != 1 || descriptions[0].LimitId == nil {
		return lc, limitid, api.ErrDataNotAvailable
	}

	return lc, *descriptions[0].LimitId, nil
}

func (e *PowerLimit) approveOrDenyLimit(msg *spineapi.Message, approve bool, reason string) {
	f := e.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)

	result := model.ErrorType{
		ErrorNumber: model.ErrorNumberType(0),
	}

	if !approve {
		result.ErrorNumber = model.ErrorNumberType(7)
		result.Description = util.Ptr(model.DescriptionType(reason))
	}
	f.ApproveOrDenyWrite(msg, result)
}

// callback invoked on incoming write messages to this
// loadcontrol server feature.
// the implementation only considers write messages for this use case and
// approves all others
func (e *PowerLimit) loadControlWriteCB(msg *spineapi.Message) {
	if msg.RequestHeader == nil || msg.RequestHeader.MsgCounter == nil ||
		msg.Cmd.LoadControlLimitListData == nil {
		logging.Log().Debugf("%s loadControlWriteCB: invalid message", e.cfg.Name)
		// without a msg counter spine has no pending approval to answer
		if msg.RequestHeader != nil && msg.RequestHeader.MsgCounter != nil {
			go e.approveOrDenyLimit(msg, false, "invalid message")
		}
		return
	}

	_, limitId, err := e.loadControlServerAndLimitId()
	if err != nil {
		logging.Log().Debugf("%s loadControlWriteCB: error getting limit id", e.cfg.Name)
		go e.approveOrDenyLimit(msg, false, "limit not available")
		return
	}

	data := msg.Cmd.LoadControlLimitListData

	// we assume there is always only one limit
	if data == nil || len(data.LoadControlLimitData) == 0 {
		logging.Log().Debugf("%s loadControlWriteCB: no data", e.cfg.Name)
		go e.approveOrDenyLimit(msg, false, "no data")
		return
	}

	e.pendingMux.Lock()

	// check if there is a matching limitId in the data
	for _, item := range data.LoadControlLimitData {
		if item.LimitId == nil ||
			limitId != *item.LimitId {
			continue
		}

		// LPC TS and LPP TS 2.8.1: consumption limit >= 0, production limit <= 0
		if item.Value != nil && e.wrongSign(item.Value.GetValue()) {
			e.pendingMux.Unlock()
			logging.Log().Debugf("%s loadControlWriteCB: limit with wrong sign", e.cfg.Name)
			go e.approveOrDenyLimit(msg, false, "limit has the wrong sign")
			return
		}

		if _, ok := e.pendingLimits[*msg.RequestHeader.MsgCounter]; !ok {
			e.pendingLimits[*msg.RequestHeader.MsgCounter] = msg
			internal.ExpirePendingWrite(&e.pendingMux, e.pendingLimits, msg)
			e.pendingMux.Unlock()
			if e.EventCB != nil {
				e.EventCB(msg.DeviceRemote.Ski(), msg.DeviceRemote, msg.EntityRemote, e.cfg.LimitWriteApprovalRequired)
			}
			return
		}

		// pending writes are keyed by message counter only, so a colliding write can not be offered for approval
		e.pendingMux.Unlock()
		go e.approveOrDenyLimit(msg, false, "message counter already pending")
		return
	}
	e.pendingMux.Unlock()

	// approve, because this is no request for this usecase
	go e.approveOrDenyLimit(msg, true, "")
}

// wrongSign reports whether a limit value breaks the passive sign convention of the use case
func (e *PowerLimit) wrongSign(value float64) bool {
	if e.cfg.Direction == model.EnergyDirectionTypeProduce {
		return value > 0
	}
	return value < 0
}

func (e *PowerLimit) approveOrDenyDeviceConfiguration(msg *spineapi.Message, approve bool, reason string) {
	f := e.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeDeviceConfiguration, model.RoleTypeServer)

	result := model.ErrorType{
		ErrorNumber: model.ErrorNumberType(0),
	}

	if !approve {
		result.ErrorNumber = model.ErrorNumberType(7)
		result.Description = util.Ptr(model.DescriptionType(reason))
	}

	f.ApproveOrDenyWrite(msg, result)
}

// callback invoked on incoming write messages to this
// DeviceConfiguration server feature.
// the implementation only considers write messages for this use case and
// approves all others
func (e *PowerLimit) deviceConfigurationWriteCB(msg *spineapi.Message) {
	configsToApprove := map[model.DeviceConfigurationKeyNameType]struct{}{
		e.cfg.FailsafeLimitKey: {},
		model.DeviceConfigurationKeyNameTypeFailsafeDurationMinimum: {},
	}
	approvalRequired, err := internal.ConfigurationWriteRequiresApproval(msg, e.LocalEntity, configsToApprove)
	if err != nil {
		logging.Log().Errorf("%s deviceConfigurationWriteCB: %s", e.cfg.Name, err.Error())
		if msg.RequestHeader != nil && msg.RequestHeader.MsgCounter != nil {
			go e.approveOrDenyDeviceConfiguration(msg, false, err.Error())
		}
		return
	}

	if approvalRequired {
		e.pendingDeviceConfigMux.Lock()
		if _, exists := e.pendingDeviceConfigs[*msg.RequestHeader.MsgCounter]; !exists {
			e.pendingDeviceConfigs[*msg.RequestHeader.MsgCounter] = msg
			internal.ExpirePendingWrite(&e.pendingDeviceConfigMux, e.pendingDeviceConfigs, msg)
			// Unlock before calling EventCB to avoid deadlock (EventCB will need to read pendingDeviceConfigs)
			e.pendingDeviceConfigMux.Unlock()
			if e.EventCB != nil {
				e.EventCB(msg.DeviceRemote.Ski(), msg.DeviceRemote, msg.EntityRemote, e.cfg.ConfigurationWriteApprovalRequired)
			}
			return
		}
		e.pendingDeviceConfigMux.Unlock()
		go e.approveOrDenyDeviceConfiguration(msg, false, "message counter already pending")
		return
	}

	// If neither a failsafe duration nor a failsafe limit were set this message does not pertain to this use case so we accept
	go e.approveOrDenyDeviceConfiguration(msg, true, "")
}

func (e *PowerLimit) AddFeatures() error {
	// client features
	if f := e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeGeneric, model.RoleTypeClient); f == nil {
		return errors.New("could not add feature: " + string(model.FeatureTypeTypeGeneric))
	}

	// server features
	f := e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	if f == nil {
		return errors.New("could not add feature: " + string(model.FeatureTypeTypeLoadControl))
	}

	f.AddFunctionType(model.FunctionTypeLoadControlLimitDescriptionListData, true, false)
	f.AddFunctionType(model.FunctionTypeLoadControlLimitListData, true, true)
	if err := f.AddWriteApprovalCallback(e.loadControlWriteCB); err != nil {
		return err
	}

	measurementId := internal.GetPowerTotalMeasurementId(e.LocalEntity)
	newLimitDesc := model.LoadControlLimitDescriptionDataType{
		LimitType:      util.Ptr(model.LoadControlLimitTypeTypeSignDependentAbsValueLimit),
		LimitCategory:  util.Ptr(model.LoadControlCategoryTypeObligation),
		LimitDirection: util.Ptr(e.cfg.Direction),
		MeasurementId:  util.Ptr(measurementId),
		Unit:           util.Ptr(model.UnitOfMeasurementTypeW),
		ScopeType:      util.Ptr(model.ScopeTypeTypeActivePowerLimit),
	}

	lc, err := server.NewLoadControl(e.LocalEntity)
	if err != nil {
		return err
	}

	limitId := lc.AddLimitDescription(newLimitDesc)

	newLimiData := []api.LoadControlLimitDataForID{
		{
			Data: model.LoadControlLimitDataType{
				Value:             model.NewScaledNumberType(0),
				IsLimitChangeable: util.Ptr(true),
				IsLimitActive:     util.Ptr(false),
			},
			Id: *limitId,
		},
	}
	if err := lc.UpdateLimitDataForIds(newLimiData); err != nil {
		return err
	}

	f = e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeDeviceConfiguration, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData, true, false)
	f.AddFunctionType(model.FunctionTypeDeviceConfigurationKeyValueListData, true, true)
	_ = f.AddWriteApprovalCallback(e.deviceConfigurationWriteCB)

	dcs, err := server.NewDeviceConfiguration(e.LocalEntity)
	if err != nil {
		return err
	}

	dcs.AddKeyValueDescription(
		model.DeviceConfigurationKeyValueDescriptionDataType{
			KeyName:   util.Ptr(e.cfg.FailsafeLimitKey),
			ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
			Unit:      util.Ptr(model.UnitOfMeasurementTypeW),
		},
	)

	// only add if it doesn't exist yet
	filter := model.DeviceConfigurationKeyValueDescriptionDataType{
		KeyName: util.Ptr(model.DeviceConfigurationKeyNameTypeFailsafeDurationMinimum),
	}
	if data, err := dcs.GetKeyValueDescriptionsForFilter(filter); err == nil && len(data) == 0 {
		dcs.AddKeyValueDescription(
			model.DeviceConfigurationKeyValueDescriptionDataType{
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeFailsafeDurationMinimum),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeDuration),
			},
		)
	}

	value := &model.DeviceConfigurationKeyValueValueType{
		ScaledNumber: model.NewScaledNumberType(0),
	}
	if err := dcs.UpdateKeyValueDataForFilter(
		model.DeviceConfigurationKeyValueDataType{
			Value:             value,
			IsValueChangeable: util.Ptr(true),
		},
		nil,
		model.DeviceConfigurationKeyValueDescriptionDataType{
			KeyName: util.Ptr(e.cfg.FailsafeLimitKey),
		},
	); err != nil {
		return err
	}

	// LPC and LPP share this value: keep an existing one, else preset the spec minimum of 2h
	if _, err := dcs.GetKeyValueDataForFilter(filter); err != nil {
		value = &model.DeviceConfigurationKeyValueValueType{
			Duration: model.NewDurationType(2 * time.Hour),
		}
		if err := dcs.UpdateKeyValueDataForFilter(
			model.DeviceConfigurationKeyValueDataType{
				Value:             value,
				IsValueChangeable: util.Ptr(true),
			},
			nil,
			filter,
		); err != nil {
			return err
		}
	}

	f = e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeDeviceDiagnosisHeartbeatData, true, false)

	if e.cfg.NoNominalMax {
		return nil
	}

	f = e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeElectricalConnectionCharacteristicListData, true, false)

	ec, err := server.NewElectricalConnection(e.LocalEntity)
	if err != nil {
		return err
	}
	electricalConnectionId := internal.GetElectricalConnectionId(e.LocalEntity)
	parameterId := internal.GetParameterIdForACPowerTotalMeasurement(e.LocalEntity, electricalConnectionId, measurementId)
	newCharData := model.ElectricalConnectionCharacteristicDataType{
		ElectricalConnectionId: util.Ptr(electricalConnectionId),
		ParameterId:            util.Ptr(parameterId),
		CharacteristicContext:  util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
		CharacteristicType:     util.Ptr(e.characteristicType()),
		Unit:                   util.Ptr(model.UnitOfMeasurementTypeW),
	}
	if _, err := ec.AddCharacteristic(newCharData); err != nil {
		return err
	}

	return nil
}
