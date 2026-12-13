package roomtemperature

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	usecase "github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// RoomTemperature implements the Configuration Appliance actor shared by CRCT, CRHT
// and CDT, which differ in remote actor, HVAC system function and setpoint scope
type RoomTemperature struct {
	*usecase.UseCaseBase

	systemFunction   model.HvacSystemFunctionTypeType
	scopeType        model.ScopeTypeType
	setpointsEvent   api.EventType
	constraintsEvent api.EventType
}

func New(
	localEntity spineapi.EntityLocalInterface,
	eventCB api.EntityEventCallback,
	useCaseName model.UseCaseNameType,
	actor model.UseCaseActorType,
	entityType model.EntityTypeType,
	systemFunction model.HvacSystemFunctionTypeType,
	scopeType model.ScopeTypeType,
	useCaseSupportEvent, setpointsEvent, constraintsEvent api.EventType,
) *RoomTemperature {
	validActorTypes := []model.UseCaseActorType{actor}
	validEntityTypes := []model.EntityTypeType{entityType}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:  model.UseCaseScenarioSupportType(1),
			Mandatory: true,
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeSetpoint,
				model.FeatureTypeTypeHvac,
			},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeConfigurationAppliance,
		useCaseName,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		useCaseSupportEvent,
		validActorTypes,
		validEntityTypes,
		false)

	uc := &RoomTemperature{
		UseCaseBase:      usecase,
		systemFunction:   systemFunction,
		scopeType:        scopeType,
		setpointsEvent:   setpointsEvent,
		constraintsEvent: constraintsEvent,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *RoomTemperature) AddFeatures() error {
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
