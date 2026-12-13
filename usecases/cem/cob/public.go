package cob

import (
	"slices"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

var (
	setpointScopes = []model.ScopeTypeType{
		model.ScopeTypeTypeBatteryAcPower,
		model.ScopeTypeTypeBatteryDcPower,
		model.ScopeTypeTypePccPower,
	}

	// COB-001/2: always positive
	maxPowerKeys = []model.DeviceConfigurationKeyNameType{
		model.DeviceConfigurationKeyNameTypeMaxAcChargePower,
		model.DeviceConfigurationKeyNameTypeMaxAcDischargePower,
		model.DeviceConfigurationKeyNameTypeMaxDcChargePower,
		model.DeviceConfigurationKeyNameTypeMaxDcDischargePower,
	}

	failsafeSetpointKeys = []model.DeviceConfigurationKeyNameType{
		model.DeviceConfigurationKeyNameTypeFailsafeAcPowerSetpoint,
		model.DeviceConfigurationKeyNameTypeFailsafeDcPowerSetpoint,
		model.DeviceConfigurationKeyNameTypeFailsafePccPowerSetpoint,
	}

	// COB-030/2: not changeable by the CEM
	defaultPowerKeys = []model.DeviceConfigurationKeyNameType{
		model.DeviceConfigurationKeyNameTypeDefaultAcPower,
		model.DeviceConfigurationKeyNameTypeDefaultDcPower,
		model.DeviceConfigurationKeyNameTypeDefaultPccPower,
	}

	powerConfigurationKeys = slices.Concat(maxPowerKeys, failsafeSetpointKeys, defaultPowerKeys)
)

// Scenario 1 & 2

func (e *COB) PowerSetpoint(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (ucapi.LoadLimit, error) {
	sp, id, err := e.setpoint(entity, scope)
	if err != nil {
		return ucapi.LoadLimit{}, err
	}

	data, err := sp.GetSetpointForId(id)
	if err != nil {
		return ucapi.LoadLimit{}, api.ErrDataNotAvailable
	}

	// an inactive setpoint is ignored and need not carry a value
	isActive := data.IsSetpointActive != nil && *data.IsSetpointActive
	if data.Value == nil && isActive {
		return ucapi.LoadLimit{}, api.ErrDataNotAvailable
	}

	setpoint := ucapi.LoadLimit{
		IsActive:     isActive,
		IsChangeable: data.IsSetpointChangeable != nil && *data.IsSetpointChangeable,
	}
	if data.Value != nil {
		setpoint.Value = data.Value.GetValue()
	}
	if data.TimePeriod != nil && data.TimePeriod.EndTime != nil {
		if duration, err := data.TimePeriod.GetDuration(); err == nil {
			setpoint.Duration = duration
		}
	}

	return setpoint, nil
}

func (e *COB) PowerSetpointConstraints(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (ucapi.SetpointConstraints, error) {
	sp, id, err := e.setpoint(entity, scope)
	if err != nil {
		return ucapi.SetpointConstraints{}, err
	}

	data, err := sp.GetSetpointConstraintsForId(id)
	if err != nil || data.SetpointRangeMin == nil || data.SetpointRangeMax == nil {
		return ucapi.SetpointConstraints{}, api.ErrDataNotAvailable
	}

	constraints := ucapi.SetpointConstraints{
		Id:       uint(id),
		MinValue: data.SetpointRangeMin.GetValue(),
		MaxValue: data.SetpointRangeMax.GetValue(),
	}
	if data.SetpointStepSize != nil {
		constraints.StepSize = data.SetpointStepSize.GetValue()
	}

	return constraints, nil
}

func (e *COB) WritePowerSetpoint(
	entity spineapi.EntityRemoteInterface,
	scope model.ScopeTypeType,
	setpoint ucapi.LoadLimit,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	sp, id, err := e.setpoint(entity, scope)
	if err != nil {
		return nil, err
	}

	current, err := sp.GetSetpointForId(id)
	if err != nil {
		return nil, api.ErrDataNotAvailable
	}

	if current.IsSetpointChangeable != nil && !*current.IsSetpointChangeable {
		return nil, api.ErrNotSupported
	}

	// COB-980/1/1, COB-980/1/2, COB-980/2/1, COB-980/2/2: the value SHALL stay within the range
	if c, err := sp.GetSetpointConstraintsForId(id); err == nil &&
		(c.SetpointRangeMin != nil && setpoint.Value < c.SetpointRangeMin.GetValue() ||
			c.SetpointRangeMax != nil && setpoint.Value > c.SetpointRangeMax.GetValue()) {
		return nil, api.ErrDataInvalid
	}

	data := model.SetpointDataType{
		SetpointId:       util.Ptr(id),
		Value:            model.NewScaledNumberType(setpoint.Value),
		IsSetpointActive: util.Ptr(setpoint.IsActive),
	}
	if setpoint.Duration > 0 {
		data.TimePeriod = &model.TimePeriodType{
			EndTime: model.NewAbsoluteOrRelativeTimeTypeFromDuration(setpoint.Duration),
		}
	}

	// COB 3.4.1.4: a setpoint without duration has to delete a previous endTime
	var deleteSelectors *model.SetpointListDataSelectorsType
	var deleteElements *model.SetpointDataElementsType
	if setpoint.DeleteDuration || (setpoint.Duration == 0 && current.TimePeriod != nil) {
		deleteSelectors = &model.SetpointListDataSelectorsType{SetpointId: util.Ptr(id)}
		deleteElements = &model.SetpointDataElementsType{
			TimePeriod: &model.TimePeriodElementsType{EndTime: &model.ElementTagType{}},
		}
	}

	msgCounter, err := sp.WriteSetpointListData([]model.SetpointDataType{data}, deleteSelectors, deleteElements)
	registerResultCallback(sp.Feature, msgCounter, resultCB)

	return msgCounter, err
}

// Scenario 2, 3 & 4

func (e *COB) PowerConfiguration(entity spineapi.EntityRemoteInterface, key model.DeviceConfigurationKeyNameType) (float64, error) {
	if !slices.Contains(powerConfigurationKeys, key) {
		return 0, api.ErrNotSupported
	}

	data, err := e.keyValue(entity, key, model.DeviceConfigurationKeyValueTypeTypeScaledNumber)
	if err != nil {
		return 0, err
	}
	if data.Value.ScaledNumber == nil {
		return 0, api.ErrDataNotAvailable
	}

	return data.Value.ScaledNumber.GetValue(), nil
}

func (e *COB) WritePowerConfiguration(
	entity spineapi.EntityRemoteInterface,
	key model.DeviceConfigurationKeyNameType,
	value float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	isMaxPower := slices.Contains(maxPowerKeys, key)
	if !isMaxPower && !slices.Contains(failsafeSetpointKeys, key) {
		return nil, api.ErrNotSupported
	}

	if isMaxPower && value < 0 {
		return nil, api.ErrDataInvalid
	}

	return e.writeKeyValue(entity, key, model.DeviceConfigurationKeyValueTypeTypeScaledNumber,
		model.DeviceConfigurationKeyValueValueType{ScaledNumber: model.NewScaledNumberType(value)}, resultCB)
}

// Scenario 3

func (e *COB) ActiveControlMode(entity spineapi.EntityRemoteInterface) (ucapi.BatteryControlModeType, bool, error) {
	data, err := e.keyValue(entity, model.DeviceConfigurationKeyNameTypeBatteryActiveControlMode, model.DeviceConfigurationKeyValueTypeTypeString)
	if err != nil {
		return "", false, err
	}
	if data.Value.String == nil {
		return "", false, api.ErrDataNotAvailable
	}

	return ucapi.BatteryControlModeType(*data.Value.String), data.IsValueChangeable != nil && *data.IsValueChangeable, nil
}

func (e *COB) WriteActiveControlMode(
	entity spineapi.EntityRemoteInterface,
	mode ucapi.BatteryControlModeType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	// COB-030/3: the CEM is not permitted to set "auto"
	if mode != ucapi.BatteryControlModeTypePower && mode != ucapi.BatteryControlModeTypePcc {
		return nil, api.ErrNotSupported
	}

	return e.writeKeyValue(entity, model.DeviceConfigurationKeyNameTypeBatteryActiveControlMode,
		model.DeviceConfigurationKeyValueTypeTypeString,
		model.DeviceConfigurationKeyValueValueType{String: util.Ptr(model.DeviceConfigurationKeyValueStringType(mode))}, resultCB)
}

// Scenario 4

func (e *COB) FailsafeDurationMinimum(entity spineapi.EntityRemoteInterface) (time.Duration, error) {
	data, err := e.keyValue(entity, model.DeviceConfigurationKeyNameTypeFailsafeDurationMinimum, model.DeviceConfigurationKeyValueTypeTypeDuration)
	if err != nil {
		return 0, err
	}
	if data.Value.Duration == nil {
		return 0, api.ErrDataNotAvailable
	}

	return data.Value.Duration.GetTimeDuration()
}

func (e *COB) WriteFailsafeDurationMinimum(
	entity spineapi.EntityRemoteInterface,
	duration time.Duration,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	// COB-044/3
	if duration < 2*time.Hour || duration > 24*time.Hour {
		return nil, api.ErrDataInvalid
	}

	return e.writeKeyValue(entity, model.DeviceConfigurationKeyNameTypeFailsafeDurationMinimum,
		model.DeviceConfigurationKeyValueTypeTypeDuration,
		model.DeviceConfigurationKeyValueValueType{Duration: model.NewDurationType(duration)}, resultCB)
}

// Scenario 5

func (e *COB) StartHeartbeat() {
	if hm := e.LocalEntity.HeartbeatManager(); hm != nil {
		_ = hm.StartHeartbeat()
	}
}

func (e *COB) StopHeartbeat() {
	if hm := e.LocalEntity.HeartbeatManager(); hm != nil {
		hm.StopHeartbeat()
	}
}

func (e *COB) IsHeartbeatWithinDuration(entity spineapi.EntityRemoteInterface) bool {
	dd, err := client.NewDeviceDiagnosis(e.LocalEntity, entity)
	if err != nil {
		return false
	}

	return dd.IsHeartbeatWithinDuration(2 * time.Minute)
}

// return the setpoint feature and the id of the setpoint for the scope
func (e *COB) setpoint(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (*client.Setpoint, model.SetpointIdType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, 0, api.ErrNoCompatibleEntity
	}

	if !slices.Contains(setpointScopes, scope) {
		return nil, 0, api.ErrNotSupported
	}

	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, 0, api.ErrDataNotAvailable
	}

	filter := model.SetpointDescriptionDataType{
		SetpointType: util.Ptr(model.SetpointTypeTypeValueAbsolute),
		Unit:         util.Ptr(model.UnitOfMeasurementTypeW),
		ScopeType:    util.Ptr(scope),
	}
	descs, err := sp.GetSetpointDescriptionsForFilter(filter)
	if err != nil || len(descs) != 1 || descs[0].SetpointId == nil {
		return nil, 0, api.ErrDataNotAvailable
	}

	return sp, *descs[0].SetpointId, nil
}

// return the ids of all setpoints of this use case
func (e *COB) setpointIds(entity spineapi.EntityRemoteInterface) []model.SetpointIdType {
	var ids []model.SetpointIdType
	for _, scope := range setpointScopes {
		if _, id, err := e.setpoint(entity, scope); err == nil {
			ids = append(ids, id)
		}
	}

	return ids
}

// return the data of the configuration key, its value is set
func (e *COB) keyValue(
	entity spineapi.EntityRemoteInterface,
	key model.DeviceConfigurationKeyNameType,
	valueType model.DeviceConfigurationKeyValueTypeType,
) (*model.DeviceConfigurationKeyValueDataType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	dc, err := client.NewDeviceConfiguration(e.LocalEntity, entity)
	if err != nil {
		return nil, api.ErrDataNotAvailable
	}

	filter := model.DeviceConfigurationKeyValueDescriptionDataType{
		KeyName:   util.Ptr(key),
		ValueType: util.Ptr(valueType),
	}
	data, err := dc.GetKeyValueDataForFilter(filter)
	if err != nil || data == nil || data.Value == nil {
		return nil, api.ErrDataNotAvailable
	}

	return data, nil
}

// write the value of the configuration key, if the inverter marks it changeable
func (e *COB) writeKeyValue(
	entity spineapi.EntityRemoteInterface,
	key model.DeviceConfigurationKeyNameType,
	valueType model.DeviceConfigurationKeyValueTypeType,
	value model.DeviceConfigurationKeyValueValueType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	dc, err := client.NewDeviceConfiguration(e.LocalEntity, entity)
	if err != nil {
		return nil, api.ErrDataNotAvailable
	}

	filter := model.DeviceConfigurationKeyValueDescriptionDataType{
		KeyName:   util.Ptr(key),
		ValueType: util.Ptr(valueType),
	}
	descs, err := dc.GetKeyValueDescriptionsForFilter(filter)
	if err != nil || len(descs) != 1 || descs[0].KeyId == nil {
		return nil, api.ErrDataNotAvailable
	}

	// COB-030/1: the inverter declines changes of a value that is not changeable
	if data, err := dc.GetKeyValueDataForKeyId(*descs[0].KeyId); err == nil &&
		data.IsValueChangeable != nil && !*data.IsValueChangeable {
		return nil, api.ErrNotSupported
	}

	keyData := []model.DeviceConfigurationKeyValueDataType{
		{
			KeyId: descs[0].KeyId,
			Value: &value,
		},
	}

	msgCounter, err := dc.WriteKeyValues(keyData)
	registerResultCallback(dc.Feature, msgCounter, resultCB)

	return msgCounter, err
}

// surface the device result of a write to the caller, a non-zero ErrorNumber is a rejection
func registerResultCallback(
	feature *client.Feature,
	msgCounter *model.MsgCounterType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) {
	if resultCB == nil || msgCounter == nil {
		return
	}

	cb := func(msg spineapi.ResponseMessage) {
		if response, ok := msg.Data.(*model.ResultDataType); ok {
			resultCB(*response, *msgCounter)
		}
	}
	if err := feature.AddResponseCallback(*msgCounter, cb); err != nil {
		logging.Log().Debugf("failed to add response callback for msgCounter %v: %v", *msgCounter, err)
	}
}
