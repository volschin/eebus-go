package mrt

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/temperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MRT struct {
	*temperature.Monitoring
}

var _ ucapi.MaMRTInterface = (*MRT)(nil)

// Add support for the Monitoring of Room Temperature (MRT)
// use case as a Monitoring Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewMRT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MRT {
	return &MRT{
		Monitoring: temperature.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeMonitoringOfRoomTemperature,
			model.UseCaseActorTypeHVACRoom,
			model.EntityTypeTypeHvacRoom,
			model.CommodityTypeTypeAir,
			model.ScopeTypeTypeRoomAirTemperature,
			UseCaseSupportUpdate,
			DataUpdateTemperature,
		),
	}
}
