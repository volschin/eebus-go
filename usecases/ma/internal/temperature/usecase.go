package temperature

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	usecase "github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Monitoring implements the Monitoring Appliance actor shared by the MDT, MOT
// and MRT use cases, which differ in the monitored entity and measurement scope
type Monitoring struct {
	*usecase.UseCaseBase

	commodity        model.CommodityTypeType
	scope            model.ScopeTypeType
	temperatureEvent api.EventType
}

func New(
	localEntity spineapi.EntityLocalInterface,
	eventCB api.EntityEventCallback,
	useCaseName model.UseCaseNameType,
	actorType model.UseCaseActorType,
	entityType model.EntityTypeType,
	commodity model.CommodityTypeType,
	scope model.ScopeTypeType,
	useCaseSupportEvent, temperatureEvent api.EventType,
) *Monitoring {
	validActorTypes := []model.UseCaseActorType{actorType}
	validEntityTypes := []model.EntityTypeType{entityType}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeMeasurement},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeMonitoringAppliance,
		useCaseName,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		useCaseSupportEvent,
		validActorTypes,
		validEntityTypes,
		false)

	uc := &Monitoring{
		UseCaseBase:      usecase,
		commodity:        commodity,
		scope:            scope,
		temperatureEvent: temperatureEvent,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *Monitoring) AddFeatures() error {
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
