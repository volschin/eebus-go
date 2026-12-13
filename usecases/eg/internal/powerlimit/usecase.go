package powerlimit

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	usecase "github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Events are the event types a PowerLimit use case reports
type Events struct {
	UseCaseSupportUpdate    api.EventType
	Limit                   api.EventType
	FailsafeLimit           api.EventType
	FailsafeDurationMinimum api.EventType
	Heartbeat               api.EventType
	NominalMax              api.EventType
}

// PowerLimit implements the Energy Guard actor shared by the LPC and LPP
// use cases, which differ only in the energy direction they limit
type PowerLimit struct {
	*usecase.UseCaseBase

	direction             model.EnergyDirectionType
	failsafeLimitKey      model.DeviceConfigurationKeyNameType
	nominalMax            model.ElectricalConnectionCharacteristicTypeType
	contractualNominalMax model.ElectricalConnectionCharacteristicTypeType
	events                Events
}

func New(
	localEntity spineapi.EntityLocalInterface,
	eventCB api.EntityEventCallback,
	useCaseName model.UseCaseNameType,
	direction model.EnergyDirectionType,
	validEntityTypes []model.EntityTypeType,
	events Events,
) *PowerLimit {
	validActorTypes := []model.UseCaseActorType{model.UseCaseActorTypeControllableSystem}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeLoadControl},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(2),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeDeviceConfiguration},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(3),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeDeviceDiagnosis},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(4),
			Mandatory:      false,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeElectricalConnection},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeEnergyGuard,
		useCaseName,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		events.UseCaseSupportUpdate,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &PowerLimit{
		UseCaseBase:           usecase,
		direction:             direction,
		failsafeLimitKey:      model.DeviceConfigurationKeyNameTypeFailsafeConsumptionActivePowerLimit,
		nominalMax:            model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax,
		contractualNominalMax: model.ElectricalConnectionCharacteristicTypeTypeContractualConsumptionNominalMax,
		events:                events,
	}

	if direction == model.EnergyDirectionTypeProduce {
		uc.failsafeLimitKey = model.DeviceConfigurationKeyNameTypeFailsafeProductionActivePowerLimit
		uc.nominalMax = model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax
		uc.contractualNominalMax = model.ElectricalConnectionCharacteristicTypeTypeContractualProductionNominalMax
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *PowerLimit) AddFeatures() error {
	// client features
	var clientFeatures = []model.FeatureTypeType{
		model.FeatureTypeTypeGeneric,
	}
	for _, feature := range clientFeatures {
		if f := e.LocalEntity.GetOrAddFeature(feature, model.RoleTypeClient); f == nil {
			return errors.New("could not add feature: " + string(feature))
		}
	}

	// server features
	f := e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	if f == nil {
		return errors.New("could not add feature: " + string(model.FeatureTypeTypeDeviceDiagnosis))
	}
	f.AddFunctionType(model.FunctionTypeDeviceDiagnosisHeartbeatData, true, false)

	return nil
}
