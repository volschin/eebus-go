package cdt

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ca/internal/roomtemperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type CDT struct {
	*roomtemperature.RoomTemperature
}

var _ ucapi.CaCDTInterface = (*CDT)(nil)

// Add support for the Configuration of DHW Temperature (CDT)
// use case as a Configuration Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewCDT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *CDT {
	return &CDT{
		RoomTemperature: roomtemperature.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeConfigurationOfDhwTemperature,
			model.UseCaseActorTypeDHWCircuit,
			model.EntityTypeTypeDHWCircuit,
			model.HvacSystemFunctionTypeTypeDhw,
			model.ScopeTypeTypeDhwTemperature,
			UseCaseSupportUpdate,
			DataUpdateSetpoints,
			DataUpdateSetpointConstraints,
		),
	}
}
