package cdsf

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ca/internal/systemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type CDSF struct {
	*systemfunction.SystemFunction
}

var _ ucapi.CaCDSFInterface = (*CDSF)(nil)

// Add support for the Configuration of DHW System Function (CDSF)
// use case as a Configuration Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewCDSF(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *CDSF {
	uc := &CDSF{}
	uc.SystemFunction = systemfunction.New(
		localEntity,
		eventCB,
		model.UseCaseNameTypeConfigurationOfDhwSystemFunction,
		model.HvacSystemFunctionTypeTypeDhw,
		UseCaseSupportUpdate,
		DataUpdateOperationMode,
		&systemfunction.Extension{
			ActorType:  model.UseCaseActorTypeDHWCircuit,
			EntityType: model.EntityTypeTypeDHWCircuit,
			// the DHW circuit has to support at least one of the scenarios 1 and 2
			Scenarios: []api.UseCaseScenario{
				{
					Scenario:       model.UseCaseScenarioSupportType(1),
					Mandatory:      false,
					ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeHvac},
				},
				{
					Scenario:       model.UseCaseScenarioSupportType(2),
					Mandatory:      false,
					ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeHvac},
				},
				{
					Scenario:       model.UseCaseScenarioSupportType(3),
					Mandatory:      false,
					ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeHvac},
				},
			},
			Connected:             uc.requestOverrunDescriptions,
			DescriptionDataUpdate: uc.requestOverruns,
			DataUpdate:            uc.hvacOverrunDataUpdate,
		},
	)

	return uc
}
