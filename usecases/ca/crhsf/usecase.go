package crhsf

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ca/internal/systemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type CRHSF struct {
	*systemfunction.SystemFunction
}

var _ ucapi.CaCRHSFInterface = (*CRHSF)(nil)

// Add support for the Configuration of Room Heating System Function (CRHSF)
// use case as a Configuration Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewCRHSF(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *CRHSF {
	return &CRHSF{
		SystemFunction: systemfunction.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeConfigurationOfRoomHeatingSystemFunction,
			model.HvacSystemFunctionTypeTypeHeating,
			UseCaseSupportUpdate,
			DataUpdateOperationMode,
			nil,
		),
	}
}
