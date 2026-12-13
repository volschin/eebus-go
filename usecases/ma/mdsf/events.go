package mdsf

import (
	"github.com/evcc-io/eebus-go/features/client"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// request the overrun descriptions when a DHW circuit device entity is connected
func (e *MDSF) requestOverrunDescriptions(hvac *client.Hvac) {
	if _, err := hvac.RequestHvacOverrunDescriptions(nil, nil); err != nil {
		logging.Log().Debug(err)
	}
}

// request the overruns once the HVAC system function descriptions are known
func (e *MDSF) requestOverruns(hvac *client.Hvac) {
	if _, err := hvac.RequestHvacOverruns(nil, nil); err != nil {
		logging.Log().Debug(err)
	}
}

// the HVAC overrun data of a device was updated
func (e *MDSF) hvacOverrunDataUpdate(payload spineapi.EventPayload) {
	if data, ok := payload.Data.(*model.HvacOverrunListDataType); ok &&
		len(data.HvacOverrunData) > 0 && e.EventCB != nil {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateOverrun)
	}
}
