package mrhsf

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/systemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MRHSF struct {
	*systemfunction.SystemFunction
}

var _ ucapi.MaMRHSFInterface = (*MRHSF)(nil)

// Add support for the Monitoring of Room Heating System Function (MRHSF)
// use case as a Monitoring Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewMRHSF(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MRHSF {
	return &MRHSF{
		SystemFunction: systemfunction.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeMonitoringOfRoomHeatingSystemFunction,
			model.HvacSystemFunctionTypeTypeHeating,
			UseCaseSupportUpdate,
			DataUpdateOperationMode,
			nil,
		),
	}
}
