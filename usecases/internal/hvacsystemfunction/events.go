package hvacsystemfunction

import (
	"github.com/evcc-io/eebus-go/features/client"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// handle SPINE events
func (e *SystemFunction) HandleEvent(payload spineapi.EventPayload) {
	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.entityConnected(payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	switch payload.Data.(type) {
	case *model.HvacSystemFunctionDescriptionListDataType:
		e.hvacSystemFunctionDescriptionDataUpdate(payload.Entity)

	case *model.HvacSystemFunctionOperationModeRelationListDataType,
		*model.HvacOperationModeDescriptionListDataType:
		// OperationModes needs both, and they may arrive after the system function data
		if e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, e.operationModeEvent)
		}

	case *model.HvacSystemFunctionListDataType:
		e.hvacSystemFunctionDataUpdate(payload)

	default:
		if e.ext.DataUpdate != nil {
			e.ext.DataUpdate(payload)
		}
	}
}

// process required steps when a remote device entity is connected
func (e *SystemFunction) entityConnected(entity spineapi.EntityRemoteInterface) {
	if hvac, err := client.NewHvac(e.LocalEntity, entity); err == nil {
		if !hvac.HasSubscription() {
			if _, err := hvac.Subscribe(); err != nil {
				logging.Log().Error(err)
			}
		}

		if e.bind && !hvac.HasBinding() {
			if _, err := hvac.Bind(); err != nil {
				logging.Log().Error(err)
			}
		}

		if _, err := hvac.RequestHvacSystemFunctionDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}

		if _, err := hvac.RequestHvacOperationModeDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}

		if e.ext.Connected != nil {
			e.ext.Connected(hvac)
		}
	}
}

// the HVAC system function description data of a device was updated
func (e *SystemFunction) hvacSystemFunctionDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	if hvac, err := client.NewHvac(e.LocalEntity, entity); err == nil {
		// system function descriptions received, now get the relations and data
		if _, err := hvac.RequestHvacSystemFunctionOperationModeRelations(nil, nil); err != nil {
			logging.Log().Debug(err)
		}

		if _, err := hvac.RequestHvacSystemFunctions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}

		if e.ext.DescriptionDataUpdate != nil {
			e.ext.DescriptionDataUpdate(hvac)
		}
	}
}

// the HVAC system function data of a device was updated
func (e *SystemFunction) hvacSystemFunctionDataUpdate(payload spineapi.EventPayload) {
	if hvac, err := client.NewHvac(e.LocalEntity, payload.Entity); err == nil {
		systemFunctionId, err := e.SystemFunctionId(payload.Entity)
		if err != nil {
			return
		}

		filter := model.HvacSystemFunctionDataType{SystemFunctionId: &systemFunctionId}
		if hvac.CheckEventPayloadDataForFilter(payload.Data, filter) && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, e.operationModeEvent)
		}
	}
}
