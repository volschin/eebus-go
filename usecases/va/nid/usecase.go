package nid

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type NID struct {
	*usecase.UseCaseBase
}

var _ ucapi.VaNIDInterface = (*NID)(nil)

// Add support for the Node Identification (NID) use case
// as a Visualization Appliance actor
func NewNID(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *NID {
	validActorTypes := []model.UseCaseActorType{
		model.UseCaseActorTypeIdentifiableNode,
	}
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeDHWCircuit,
		model.EntityTypeTypeGridConnectionPointOfPremises,
		model.EntityTypeTypeHeatingZone,
		model.EntityTypeTypeHeatPumpAppliance,
		model.EntityTypeTypeHvacRoom,
		model.EntityTypeTypeSubMeterElectricity,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeDeviceClassification},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeVisualizationAppliance,
		model.UseCaseNameTypeNodeIdentification,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &NID{
		UseCaseBase: usecase,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *NID) AddFeatures() error {
	// client features
	var clientFeatures = []model.FeatureTypeType{
		model.FeatureTypeTypeDeviceClassification,
	}
	for _, feature := range clientFeatures {
		if f := e.LocalEntity.GetOrAddFeature(feature, model.RoleTypeClient); f == nil {
			return errors.New("could not add feature: " + string(feature))
		}
	}

	return nil
}
