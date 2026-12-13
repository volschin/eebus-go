package mot

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/temperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MOT struct {
	*temperature.Monitoring
}

var _ ucapi.MaMOTInterface = (*MOT)(nil)

// Add support for the Monitoring of Outdoor Temperature (MOT)
// use case as a Monitoring Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewMOT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MOT {
	return &MOT{
		Monitoring: temperature.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeMonitoringOfOutdoorTemperature,
			model.UseCaseActorTypeOutdoorTemperatureSensor,
			model.EntityTypeTypeTemperatureSensor,
			model.CommodityTypeTypeAir,
			model.ScopeTypeTypeOutsideAirTemperature,
			UseCaseSupportUpdate,
			DataUpdateTemperature,
		),
	}
}
