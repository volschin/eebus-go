package evcs

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type EVCS struct {
	*usecase.UseCaseBase
}

var _ ucapi.CemEVCSInterface = (*EVCS)(nil)

// Add support for the EV Charging Summary (EVCS) use case as an Energy Broker actor
// eventCB is called when an event is triggered (optional, can be nil)
func NewEVCS(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *EVCS {
	validActorTypes := []model.UseCaseActorType{
		model.UseCaseActorTypeEVSE,
	}
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeEVSE,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeBill},
		},
	}

	// "CEM" as Energy Guard and Energy Broker share the CEM entity
	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeCEM,
		model.UseCaseNameTypeEVChargingSummary,
		"1.0.1",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &EVCS{
		UseCaseBase: usecase,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *EVCS) AddFeatures() error {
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
