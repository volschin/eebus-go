package mdsf

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/systemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MDSF struct {
	*systemfunction.SystemFunction
}

var _ ucapi.MaMDSFInterface = (*MDSF)(nil)

// Add support for the Monitoring of DHW System Function (MDSF)
// use case as a Monitoring Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewMDSF(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MDSF {
	uc := &MDSF{}
	uc.SystemFunction = systemfunction.New(
		localEntity,
		eventCB,
		model.UseCaseNameTypeMonitoringOfDhwSystemFunction,
		model.HvacSystemFunctionTypeTypeDhw,
		UseCaseSupportUpdate,
		DataUpdateOperationMode,
		&systemfunction.Extension{
			ActorType:  model.UseCaseActorTypeDHWCircuit,
			EntityType: model.EntityTypeTypeDHWCircuit,
			Scenarios: []api.UseCaseScenario{
				{
					Scenario:       model.UseCaseScenarioSupportType(1),
					Mandatory:      true,
					ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeHvac},
				},
				{
					Scenario:       model.UseCaseScenarioSupportType(2),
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
