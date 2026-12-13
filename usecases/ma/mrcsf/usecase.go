package mrcsf

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/systemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MRCSF struct {
	*systemfunction.SystemFunction
}

var _ ucapi.MaMRCSFInterface = (*MRCSF)(nil)

// Add support for the Monitoring of Room Cooling System Function (MRCSF)
// use case as a Monitoring Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewMRCSF(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MRCSF {
	return &MRCSF{
		SystemFunction: systemfunction.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeMonitoringOfRoomCoolingSystemFunction,
			model.HvacSystemFunctionTypeTypeCooling,
			UseCaseSupportUpdate,
			DataUpdateOperationMode,
			nil,
		),
	}
}
