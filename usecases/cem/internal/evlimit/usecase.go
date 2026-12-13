package evlimit

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// EVLimit implements the CEM actor shared by the OPEV and OSCEV use cases,
// which differ in the load control limit category and scope
type EVLimit struct {
	*usecase.UseCaseBase

	category model.LoadControlCategoryType
	scope    model.ScopeTypeType
	setup    bool // subscribe, bind and request load control data of a new EV

	currentLimitsEvent api.EventType
	limitEvent         api.EventType
}

func New(
	localEntity spineapi.EntityLocalInterface,
	eventCB api.EntityEventCallback,
	useCaseName model.UseCaseNameType,
	category model.LoadControlCategoryType,
	scope model.ScopeTypeType,
	setup bool,
	useCaseSupportEvent, currentLimitsEvent, limitEvent api.EventType,
) *EVLimit {
	validActorTypes := []model.UseCaseActorType{
		model.UseCaseActorTypeEV,
	}
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeEV,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:  model.UseCaseScenarioSupportType(1),
			Mandatory: true,
			ServerFeatures: []model.FeatureTypeType{
				model.FeatureTypeTypeLoadControl,
				model.FeatureTypeTypeElectricalConnection,
			},
		},
		{
			Scenario:  model.UseCaseScenarioSupportType(2),
			Mandatory: true,
		},
		{
			Scenario:  model.UseCaseScenarioSupportType(3),
			Mandatory: true,
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeCEM,
		useCaseName,
		"1.0.1",
		"release",
		useCaseScenarios,
		eventCB,
		useCaseSupportEvent,
		validActorTypes,
		validEntityTypes,
		false,
	)

	uc := &EVLimit{
		UseCaseBase:        usecase,
		category:           category,
		scope:              scope,
		setup:              setup,
		currentLimitsEvent: currentLimitsEvent,
		limitEvent:         limitEvent,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *EVLimit) AddFeatures() error {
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
	f.AddFunctionType(model.FunctionTypeDeviceDiagnosisStateData, true, false)
	f.AddFunctionType(model.FunctionTypeDeviceDiagnosisHeartbeatData, true, false)

	return nil
}
