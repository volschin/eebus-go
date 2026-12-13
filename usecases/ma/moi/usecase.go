package moi

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	usecase "github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MOI struct {
	*usecase.UseCaseBase
}

var _ ucapi.MaMOIInterface = (*MOI)(nil)

// Add support for the Monitoring of Inverter (MOI) use case as a Monitoring Appliance actor
// eventCB is the optional callback to be called when an event is triggered
func NewMOI(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MOI {
	validActorTypes := []model.UseCaseActorType{model.UseCaseActorTypeInverter}
	validEntityTypes := []model.EntityTypeType{model.EntityTypeTypeInverter}
	measurementFeatures := []model.FeatureTypeType{
		model.FeatureTypeTypeMeasurement,
		model.FeatureTypeTypeElectricalConnection,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:  model.UseCaseScenarioSupportType(1),
			Mandatory: true,
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeDeviceClassification,
				model.FeatureTypeTypeDeviceConfiguration,
			},
		},
		{
			Scenario:  model.UseCaseScenarioSupportType(2),
			Mandatory: true,
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeDeviceConfiguration,
				model.FeatureTypeTypeDeviceDiagnosis,
				model.FeatureTypeTypeStateInformation,
			},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(3),
			Mandatory:      false,
			ServerFeatures: measurementFeatures,
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(4),
			Mandatory:      true,
			ServerFeatures: measurementFeatures,
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(5),
			Mandatory:      false,
			ServerFeatures: measurementFeatures,
		},
		{
			Scenario:  model.UseCaseScenarioSupportType(6),
			Mandatory: false,
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeDeviceConfiguration,
				model.FeatureTypeTypeElectricalConnection,
			},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(7),
			Mandatory:      false,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeMeasurement},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeMonitoringAppliance,
		model.UseCaseNameTypeMonitoringOfInverter,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &MOI{
		UseCaseBase: usecase,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *MOI) AddFeatures() error {
	// client features
	var clientFeatures = []model.FeatureTypeType{
		model.FeatureTypeTypeGeneric,
	}
	for _, feature := range clientFeatures {
		if f := e.LocalEntity.GetOrAddFeature(feature, model.RoleTypeClient); f == nil {
			return errors.New("could not add feature: " + string(feature))
		}
	}

	return nil
}
