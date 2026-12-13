package nid

import (
	"github.com/evcc-io/eebus-go/features/client"
	"github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// handle SPINE events
func (e *NID) HandleEvent(payload spineapi.EventPayload) {
	// only about events from an identifiable node entity or device changes for this remote device

	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.nodeConnected(payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	if _, ok := payload.Data.(*model.DeviceClassificationManufacturerDataType); ok {
		e.manufacturerDataUpdate(payload)
	}
}

// an identifiable node was connected
func (e *NID) nodeConnected(entity spineapi.EntityRemoteInterface) {
	if deviceClassification, err := client.NewDeviceClassification(e.LocalEntity, entity); err == nil {
		if !deviceClassification.HasSubscription() {
			if _, err := deviceClassification.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := deviceClassification.RequestManufacturerDetails(); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the manufacturer data of an identifiable node was updated
func (e *NID) manufacturerDataUpdate(payload spineapi.EventPayload) {
	if deviceClassification, err := client.NewDeviceClassification(e.LocalEntity, payload.Entity); err == nil {
		if _, err := deviceClassification.GetManufacturerDetails(); err == nil && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateManufacturerData)
		}
	}
}
