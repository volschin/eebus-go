package crct

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ca/internal/roomtemperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type CRCT struct {
	*roomtemperature.RoomTemperature
}

var _ ucapi.CaCRCTInterface = (*CRCT)(nil)

// Add support for the Configuration of Room Cooling Temperature (CRCT)
// use case as a Configuration Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewCRCT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *CRCT {
	return &CRCT{
		RoomTemperature: roomtemperature.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeConfigurationOfRoomCoolingTemperature,
			model.UseCaseActorTypeHVACRoom,
			model.EntityTypeTypeHvacRoom,
			model.HvacSystemFunctionTypeTypeCooling,
			model.ScopeTypeTypeRoomAirTemperature,
			UseCaseSupportUpdate,
			DataUpdateSetpoints,
			DataUpdateSetpointConstraints,
		),
	}
}
