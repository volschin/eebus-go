package mob

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	usecase "github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MOB struct {
	*usecase.UseCaseBase
}

var _ ucapi.MaMOBInterface = (*MOB)(nil)

// Add support for the Monitoring of Battery (MOB) use case as a Monitoring Appliance actor
func NewMOB(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MOB {
	validActorTypes := []model.UseCaseActorType{model.UseCaseActorTypeBattery}
	validEntityTypes := []model.EntityTypeType{model.EntityTypeTypeBattery}
	measurementFeatures := []model.FeatureTypeType{
		model.FeatureTypeTypeElectricalConnection,
		model.FeatureTypeTypeMeasurement,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeDeviceClassification},
		},
		{
			Scenario:  model.UseCaseScenarioSupportType(2),
			Mandatory: true,
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeDeviceDiagnosis,
				model.FeatureTypeTypeElectricalConnection,
				model.FeatureTypeTypeMeasurement,
			},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(3),
			Mandatory:      true,
			ServerFeatures: measurementFeatures,
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(4),
			Mandatory:      true,
			ServerFeatures: measurementFeatures,
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(5),
			Mandatory:      true,
			ServerFeatures: measurementFeatures,
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(6),
			ServerFeatures: measurementFeatures,
		},
		{
			Scenario: model.UseCaseScenarioSupportType(7),
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeDeviceConfiguration,
				model.FeatureTypeTypeMeasurement,
			},
		},
		{
			Scenario:  model.UseCaseScenarioSupportType(8),
			Mandatory: true,
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeDeviceConfiguration,
				model.FeatureTypeTypeElectricalConnection,
			},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(9),
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeMeasurement},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeMonitoringAppliance,
		model.UseCaseNameTypeMonitoringOfBattery,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &MOB{
		UseCaseBase: usecase,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *MOB) AddFeatures() error {
	// client features
	var clientFeatures = []model.FeatureTypeType{
		model.FeatureTypeTypeGeneric,
	}
	for _, feature := range clientFeatures {
		if f := e.LocalEntity.GetOrAddFeature(feature, model.RoleTypeClient); f == nil {
			return errors.New("failed to add feature: " + string(feature))
		}
	}

	return nil
}
