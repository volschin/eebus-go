package cob

import (
	"slices"

	"github.com/evcc-io/eebus-go/features/client"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// handle SPINE events
func (e *COB) HandleEvent(payload spineapi.EventPayload) {
	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.connected(payload.Entity)
		return
	}

	if internal.IsHeartbeat(payload) && e.EventCB != nil {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateHeartbeat)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	switch payload.Data.(type) {
	case *model.SetpointDescriptionListDataType:
		e.setpointDescriptionDataUpdate(payload.Entity)

	case *model.SetpointListDataType:
		e.setpointDataUpdate(payload)

	case *model.SetpointConstraintsListDataType:
		e.setpointConstraintsDataUpdate(payload)

	case *model.DeviceConfigurationKeyValueDescriptionListDataType:
		e.configurationDescriptionDataUpdate(payload.Entity)

	case *model.DeviceConfigurationKeyValueListDataType:
		e.configurationDataUpdate(payload)
	}
}

// the remote entity was connected
func (e *COB) connected(entity spineapi.EntityRemoteInterface) {
	if setpoint, err := client.NewSetpoint(e.LocalEntity, entity); err == nil {
		if !setpoint.HasSubscription() {
			if _, err := setpoint.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if !setpoint.HasBinding() {
			if _, err := setpoint.Bind(); err != nil {
				logging.Log().Debug(err)
			}
		}

		// don't use selectors, as the three setpoint scopes would need three partial reads
		if _, err := setpoint.RequestSetpointDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}

	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		if !deviceConfiguration.HasSubscription() {
			if _, err := deviceConfiguration.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if !deviceConfiguration.HasBinding() {
			if _, err := deviceConfiguration.Bind(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := deviceConfiguration.RequestKeyValueDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}

	// COB 3.4.5.1: binding SHOULD NOT be used for the heartbeat
	if deviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, entity); err == nil {
		if !deviceDiagnosis.HasSubscription() {
			if _, err := deviceDiagnosis.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := deviceDiagnosis.RequestHeartbeat(); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the setpoint description data was updated
func (e *COB) setpointDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	if setpoint, err := client.NewSetpoint(e.LocalEntity, entity); err == nil {
		if _, err := setpoint.RequestSetpointConstraints(nil, nil); err != nil {
			logging.Log().Debug(err)
		}

		if _, err := setpoint.RequestSetpoints(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the setpoint data was updated
func (e *COB) setpointDataUpdate(payload spineapi.EventPayload) {
	data, ok := payload.Data.(*model.SetpointListDataType)
	if !ok || e.EventCB == nil {
		return
	}

	ids := e.setpointIds(payload.Entity)
	if slices.ContainsFunc(data.SetpointData, func(d model.SetpointDataType) bool {
		return d.SetpointId != nil && slices.Contains(ids, *d.SetpointId)
	}) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdatePowerSetpoint)
	}
}

// the setpoint constraints data was updated
func (e *COB) setpointConstraintsDataUpdate(payload spineapi.EventPayload) {
	data, ok := payload.Data.(*model.SetpointConstraintsListDataType)
	if !ok || e.EventCB == nil {
		return
	}

	ids := e.setpointIds(payload.Entity)
	if slices.ContainsFunc(data.SetpointConstraintsData, func(d model.SetpointConstraintsDataType) bool {
		return d.SetpointId != nil && slices.Contains(ids, *d.SetpointId)
	}) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdatePowerSetpointConstraints)
	}
}

// the configuration key description data was updated
func (e *COB) configurationDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		if _, err := deviceConfiguration.RequestKeyValues(nil, nil); err != nil {
			logging.Log().Debug("Error getting configuration key values:", err)
		}
	}
}

// the configuration key data was updated
func (e *COB) configurationDataUpdate(payload spineapi.EventPayload) {
	dc, err := client.NewDeviceConfiguration(e.LocalEntity, payload.Entity)
	if err != nil || e.EventCB == nil {
		return
	}

	contains := func(keys ...model.DeviceConfigurationKeyNameType) bool {
		return slices.ContainsFunc(keys, func(key model.DeviceConfigurationKeyNameType) bool {
			filter := model.DeviceConfigurationKeyValueDescriptionDataType{KeyName: util.Ptr(key)}
			return dc.CheckEventPayloadDataForFilter(payload.Data, filter)
		})
	}

	if contains(powerConfigurationKeys...) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdatePowerConfiguration)
	}
	if contains(model.DeviceConfigurationKeyNameTypeBatteryActiveControlMode) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateActiveControlMode)
	}
	if contains(model.DeviceConfigurationKeyNameTypeFailsafeDurationMinimum) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateFailsafeDurationMinimum)
	}
}
