package crht

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ca/internal/roomtemperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type CRHT struct {
	*roomtemperature.RoomTemperature
}

var _ ucapi.CaCRHTInterface = (*CRHT)(nil)

// Add support for the Configuration of Room Heating Temperature (CRHT)
// use case as a Configuration Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewCRHT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *CRHT {
	return &CRHT{
		RoomTemperature: roomtemperature.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeConfigurationOfRoomHeatingTemperature,
			model.UseCaseActorTypeHVACRoom,
			model.EntityTypeTypeHvacRoom,
			model.HvacSystemFunctionTypeTypeHeating,
			model.ScopeTypeTypeRoomAirTemperature,
			UseCaseSupportUpdate,
			DataUpdateSetpoints,
			DataUpdateSetpointConstraints,
		),
	}
}
