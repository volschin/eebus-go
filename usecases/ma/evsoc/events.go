package evsoc

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenarios 1, 3 and 4
var measurementEvents = map[model.ScopeTypeType]api.EventType{
	model.ScopeTypeTypeStateOfCharge: DataUpdateStateOfCharge,
	model.ScopeTypeTypeStateOfHealth: DataUpdateStateOfHealth,
	model.ScopeTypeTypeTravelRange:   DataUpdateTravelRange,
}

// Scenario 2
var nominalCapacityFilter = model.ElectricalConnectionCharacteristicDataType{
	CharacteristicContext: util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
	CharacteristicType:    util.Ptr(model.ElectricalConnectionCharacteristicTypeTypeEnergyCapacityNominalMax),
}

// handle SPINE events
func (e *EVSOC) HandleEvent(payload spineapi.EventPayload) {
	// only about events from an EV entity or device changes for this remote device

	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.evConnected(payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	switch payload.Data.(type) {
	case *model.MeasurementListDataType:
		e.evMeasurementDataUpdate(payload)
	case *model.ElectricalConnectionCharacteristicListDataType:
		e.evElectricalConnectionCharacteristicDataUpdate(payload)
	default:
		return
	}
}

// an EV was connected
func (e *EVSOC) evConnected(entity spineapi.EntityRemoteInterface) {
	// initialise features, e.g. subscriptions, descriptions
	// TODO: Don't do these requests for now, only add it once SPINE supports handling filtering identical pending subscription requests
	// Also: these are covered by EVCEM anyway, which is required
	/*
			if evMeasurement, err := client.NewMeasurement(e.LocalEntity, entity); err == nil {
				if _, err := evMeasurement.Subscribe(); err != nil {
					logging.Log().Debug(err)
				}

				// get measurement descriptions
				if _, err := evMeasurement.RequestDescriptions(nil, nil); err != nil {
					logging.Log().Debug(err)
				}

				// get measurement constraints
				if _, err := evMeasurement.RequestConstraints(nil, nil); err != nil {
					logging.Log().Debug(err)
				}
		}
	*/

	// Scenario 2: no other EV use case requests the characteristics
	if evElectricalConnection, err := client.NewElectricalConnection(e.LocalEntity, entity); err == nil {
		if _, err := evElectricalConnection.RequestCharacteristics(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the measurement data of an EV was updated
func (e *EVSOC) evMeasurementDataUpdate(payload spineapi.EventPayload) {
	evMeasurement, err := client.NewMeasurement(e.LocalEntity, payload.Entity)
	if err != nil || e.EventCB == nil {
		return
	}

	for scope, event := range measurementEvents {
		filter := model.MeasurementDescriptionDataType{
			ScopeType: util.Ptr(scope),
		}
		if evMeasurement.CheckEventPayloadDataForFilter(payload.Data, filter) {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, event)
		}
	}
}

// the electrical connection characteristics of an EV were updated
func (e *EVSOC) evElectricalConnectionCharacteristicDataUpdate(payload spineapi.EventPayload) {
	evElectricalConnection, err := client.NewElectricalConnection(e.LocalEntity, payload.Entity)
	if err != nil || e.EventCB == nil {
		return
	}

	if evElectricalConnection.CheckEventPayloadDataForFilterDescriptionList(payload.Data, nominalCapacityFilter) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateNominalCapacity)
	}
}
