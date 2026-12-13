package moi

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/measurement"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

var configurationEvents = map[model.DeviceConfigurationKeyNameType]api.EventType{
	model.DeviceConfigurationKeyNameTypeInverterGridCode:           DataUpdateGridCode,
	model.DeviceConfigurationKeyNameTypePvStringAvailabilityStatus: DataUpdatePvStringAvailabilityStatus,
	model.DeviceConfigurationKeyNameTypeBatteryAvailabilityStatus:  DataUpdateBatteryAvailabilityStatus,
	model.DeviceConfigurationKeyNameTypeGridConnectionStatus:       DataUpdateGridConnectionStatus,
	model.DeviceConfigurationKeyNameTypeTimeToAcChargePowerMax:     DataUpdateTimeToAcChargePowerMax,
	model.DeviceConfigurationKeyNameTypeTimeToAcDischargePowerMax:  DataUpdateTimeToAcDischargePowerMax,
}

var measurementEvents = map[model.ScopeTypeType]api.EventType{
	model.ScopeTypeTypeACPowerApparentTotal: DataUpdateApparentPower,
	model.ScopeTypeTypeACPowerApparent:      DataUpdateApparentPowerPerPhase,
	model.ScopeTypeTypeACPowerReactiveTotal: DataUpdateReactivePower,
	model.ScopeTypeTypeACPowerReactive:      DataUpdateReactivePowerPerPhase,
	model.ScopeTypeTypeACYieldTotal:         DataUpdateYieldTotal,
	model.ScopeTypeTypeACYieldDay:           DataUpdateYieldDay,
	model.ScopeTypeTypeACYieldMonth:         DataUpdateYieldMonth,
	model.ScopeTypeTypeACYieldYear:          DataUpdateYieldYear,
	model.ScopeTypeTypeACCosPhi:             DataUpdatePowerFactor,
	model.ScopeTypeTypeComponentTemperature: DataUpdateTemperature,
}

var measurementSeriesEvents = map[model.ScopeTypeType]api.EventType{
	model.ScopeTypeTypeACYieldDay:   DataUpdateYieldDayHistory,
	model.ScopeTypeTypeACYieldMonth: DataUpdateYieldMonthHistory,
	model.ScopeTypeTypeACYieldYear:  DataUpdateYieldYearHistory,
}

// handle SPINE events
func (e *MOI) HandleEvent(payload spineapi.EventPayload) {
	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.inverterConnected(payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	switch payload.Data.(type) {
	case *model.DeviceClassificationManufacturerDataType:
		e.notify(payload, DataUpdateManufacturerData)

	case *model.DeviceConfigurationKeyValueDescriptionListDataType:
		e.configurationDescriptionDataUpdate(payload.Entity)

	case *model.DeviceConfigurationKeyValueListDataType:
		e.configurationDataUpdate(payload)

	case *model.DeviceDiagnosisStateDataType:
		e.notify(payload, DataUpdateOperatingState)

	case *model.StateInformationListDataType:
		e.notify(payload, DataUpdateStateInformation)

	case *model.ElectricalConnectionCharacteristicListDataType:
		e.notify(payload, DataUpdateCharacteristics)

	case *model.MeasurementDescriptionListDataType:
		e.measurementDescriptionDataUpdate(payload.Entity)

	case *model.MeasurementListDataType:
		e.measurementDataUpdate(payload, measurementEvents)

	case *model.MeasurementSeriesListDataType:
		e.measurementDataUpdate(payload, measurementSeriesEvents)
	}
}

func (e *MOI) notify(payload spineapi.EventPayload, event api.EventType) {
	if e.EventCB != nil {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, event)
	}
}

// subscribe to and request all data of a connected inverter
func (e *MOI) inverterConnected(entity spineapi.EntityRemoteInterface) {
	if deviceClassification, err := client.NewDeviceClassification(e.LocalEntity, entity); err == nil {
		if !deviceClassification.HasSubscription() {
			if _, err := deviceClassification.Subscribe(); err != nil {
				logging.Log().Error(err)
			}
		}

		if _, err := deviceClassification.RequestManufacturerDetails(); err != nil {
			logging.Log().Debug(err)
		}
	}

	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		if !deviceConfiguration.HasSubscription() {
			if _, err := deviceConfiguration.Subscribe(); err != nil {
				logging.Log().Error(err)
			}
		}

		if _, err := deviceConfiguration.RequestKeyValueDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}

	if deviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, entity); err == nil {
		if !deviceDiagnosis.HasSubscription() {
			if _, err := deviceDiagnosis.Subscribe(); err != nil {
				logging.Log().Error(err)
			}
		}

		if _, err := deviceDiagnosis.RequestState(); err != nil {
			logging.Log().Debug(err)
		}
	}

	if stateInformation, err := client.NewStateInformation(e.LocalEntity, entity); err == nil {
		if !stateInformation.HasSubscription() {
			if _, err := stateInformation.Subscribe(); err != nil {
				logging.Log().Error(err)
			}
		}

		if _, err := stateInformation.RequestData(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}

	measurement.Connected(e.LocalEntity, entity)

	if electricalConnection, err := client.NewElectricalConnection(e.LocalEntity, entity); err == nil {
		if _, err := electricalConnection.RequestCharacteristics(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the configuration key descriptions of an inverter were updated
func (e *MOI) configurationDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		if _, err := deviceConfiguration.RequestKeyValues(nil, nil); err != nil {
			logging.Log().Debug("Error getting configuration key values:", err)
		}
	}
}

// the configuration key data of an inverter was updated
func (e *MOI) configurationDataUpdate(payload spineapi.EventPayload) {
	if dc, err := client.NewDeviceConfiguration(e.LocalEntity, payload.Entity); err == nil {
		for keyName, event := range configurationEvents {
			filter := model.DeviceConfigurationKeyValueDescriptionDataType{
				KeyName: util.Ptr(keyName),
			}
			if dc.CheckEventPayloadDataForFilter(payload.Data, filter) {
				e.notify(payload, event)
			}
		}
	}
}

// the measurement descriptions of an inverter were updated, request the current and historical values
func (e *MOI) measurementDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	measurement.DescriptionDataUpdate(e.LocalEntity, entity)

	if m, err := client.NewMeasurement(e.LocalEntity, entity); err == nil {
		if _, err := m.RequestSeries(nil, nil); err != nil {
			logging.Log().Debug("Error getting measurement series values:", err)
		}
	}
}

// the measurement or measurement series data of an inverter was updated
func (e *MOI) measurementDataUpdate(payload spineapi.EventPayload, events map[model.ScopeTypeType]api.EventType) {
	if m, err := client.NewMeasurement(e.LocalEntity, payload.Entity); err == nil {
		for scope, event := range events {
			filter := model.MeasurementDescriptionDataType{
				ScopeType: util.Ptr(scope),
			}
			if m.CheckEventPayloadDataForFilter(payload.Data, filter) {
				e.notify(payload, event)
			}
		}
	}
}
