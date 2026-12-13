package vabd

import (
	"github.com/evcc-io/eebus-go/features/client"
	"github.com/evcc-io/eebus-go/usecases/cem/internal/inverter"
	"github.com/evcc-io/eebus-go/usecases/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// handle SPINE events
func (e *VABD) HandleEvent(payload spineapi.EventPayload) {
	// only about events from an SGMW entity or device changes for this remote device

	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		inverter.Connected(e.LocalEntity, payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	switch payload.Data.(type) {
	case *model.MeasurementDescriptionListDataType:
		inverter.MeasurementDescriptionDataUpdate(e.LocalEntity, payload.Entity)

	case *model.MeasurementListDataType:
		e.inverterMeasurementDataUpdate(payload)
	}
}

// the measurement data of an SMGW was updated
func (e *VABD) inverterMeasurementDataUpdate(payload spineapi.EventPayload) {
	if measurement, err := client.NewMeasurement(e.LocalEntity, payload.Entity); err == nil {
		// Scenario 1
		filter := model.MeasurementDescriptionDataType{
			ScopeType: util.Ptr(model.ScopeTypeTypeACPowerTotal),
		}
		if measurement.CheckEventPayloadDataForFilter(payload.Data, filter) && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdatePower)
		}

		// Scenario 2
		filter.ScopeType = util.Ptr(model.ScopeTypeTypeCharge)
		if measurement.CheckEventPayloadDataForFilter(payload.Data, filter) && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateEnergyCharged)
		}

		// Scenario 3
		filter.ScopeType = util.Ptr(model.ScopeTypeTypeDischarge)
		if measurement.CheckEventPayloadDataForFilter(payload.Data, filter) && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateEnergyDischarged)
		}

		// Scenario 4
		filter.ScopeType = util.Ptr(model.ScopeTypeTypeStateOfCharge)
		if measurement.CheckEventPayloadDataForFilter(payload.Data, filter) && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateStateOfCharge)
		}
	}
}
