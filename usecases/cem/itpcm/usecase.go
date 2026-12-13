package itpcm

import (
	"errors"
	"sync"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type ITPCM struct {
	*usecase.UseCaseBase

	// incentive tables with a write awaiting its result, see pendingKey
	pending sync.Map
}

var _ ucapi.CemITPCMInterface = (*ITPCM)(nil)

// Add support for the Incentive Table based Power Consumption Management (ITPCM) use case as a CEM actor
func NewITPCM(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *ITPCM {
	validActorTypes := []model.UseCaseActorType{
		model.UseCaseActorTypeEnergyConsumer,
	}
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeHeatPumpAppliance,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeDeviceConfiguration},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(2),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeIncentiveTable, model.FeatureTypeTypeTimeSeries},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(3),
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeIncentiveTable, model.FeatureTypeTypeTimeSeries},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(4),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeIncentiveTable},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(5),
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeTimeSeries},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeCEM,
		model.UseCaseNameTypeIncentiveTableBasedPowerConsumptionManagement,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &ITPCM{
		UseCaseBase: usecase,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *ITPCM) AddFeatures() error {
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
