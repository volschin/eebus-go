package mdt

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/temperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type MDT struct {
	*temperature.Monitoring
}

var _ ucapi.MaMDTInterface = (*MDT)(nil)

// Add support for the Monitoring of Domestic Hot Water (DHW) Temperature (MDT)
// use case as a Monitoring Appliance actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewMDT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *MDT {
	return &MDT{
		Monitoring: temperature.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeMonitoringOfDhwTemperature,
			model.UseCaseActorTypeDHWCircuit,
			model.EntityTypeTypeDHWCircuit,
			model.CommodityTypeTypeDomestichotwater,
			model.ScopeTypeTypeDhwTemperature,
			UseCaseSupportUpdate,
			DataUpdateTemperature,
		),
	}
}
