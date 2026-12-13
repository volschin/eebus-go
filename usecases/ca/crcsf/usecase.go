package crcsf

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ca/internal/systemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type CRCSF struct {
	*systemfunction.SystemFunction
}

var _ ucapi.CaCRCSFInterface = (*CRCSF)(nil)

// Add support for the Configuration of Room Cooling System Function (CRCSF)
// use case as a Configuration Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewCRCSF(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *CRCSF {
	return &CRCSF{
		SystemFunction: systemfunction.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeConfigurationOfRoomCoolingSystemFunction,
			model.HvacSystemFunctionTypeTypeCooling,
			UseCaseSupportUpdate,
			DataUpdateOperationMode,
			nil,
		),
	}
}
