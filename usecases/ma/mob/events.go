package mob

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

// handle SPINE events
func (e *MOB) HandleEvent(payload spineapi.EventPayload) {
	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.batteryConnected(payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	switch payload.Data.(type) {
	case *model.DeviceClassificationManufacturerDataType:
		e.batteryManufacturerDataUpdate(payload)

	case *model.DeviceDiagnosisStateDataType:
		e.batteryStateUpdate(payload)

	case *model.DeviceConfigurationKeyValueDescriptionListDataType:
		e.batteryConfigurationDescriptionDataUpdate(payload.Entity)

	case *model.DeviceConfigurationKeyValueListDataType:
		e.batteryConfigurationDataUpdate(payload)

	case *model.ElectricalConnectionCharacteristicListDataType:
		e.batteryCharacteristicDataUpdate(payload)

	case *model.MeasurementDescriptionListDataType:
		measurement.DescriptionDataUpdate(e.LocalEntity, payload.Entity)

	case *model.MeasurementListDataType:
		e.batteryMeasurementDataUpdate(payload)
	}
}

// subscribe to and request the battery data when a battery is connected
func (e *MOB) batteryConnected(entity spineapi.EntityRemoteInterface) {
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

	if deviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, entity); err == nil {
		if !deviceDiagnosis.HasSubscription() {
			if _, err := deviceDiagnosis.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := deviceDiagnosis.RequestState(); err != nil {
			logging.Log().Debug(err)
		}
	}

	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		if !deviceConfiguration.HasSubscription() {
			if _, err := deviceConfiguration.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := deviceConfiguration.RequestKeyValueDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}

	measurement.Connected(e.LocalEntity, entity)

	// subscribed by measurement.Connected, the characteristics are only needed by MOB
	if electricalConnection, err := client.NewElectricalConnection(e.LocalEntity, entity); err == nil {
		if _, err := electricalConnection.RequestCharacteristics(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the manufacturer data of a battery was updated
func (e *MOB) batteryManufacturerDataUpdate(payload spineapi.EventPayload) {
	if deviceClassification, err := client.NewDeviceClassification(e.LocalEntity, payload.Entity); err == nil {
		if _, err := deviceClassification.GetManufacturerDetails(); err == nil && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateManufacturerData)
		}
	}
}

// the operating state of a battery was updated
func (e *MOB) batteryStateUpdate(payload spineapi.EventPayload) {
	if deviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, payload.Entity); err == nil {
		if _, err := deviceDiagnosis.GetState(); err == nil && e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateOperatingState)
		}
	}
}

// the configuration key descriptions of a battery were updated
func (e *MOB) batteryConfigurationDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		// key value descriptions received, now get the data
		if _, err := deviceConfiguration.RequestKeyValues(nil, nil); err != nil {
			logging.Log().Debug("Error getting configuration key values:", err)
		}
	}
}

// the configuration key data of a battery was updated
func (e *MOB) batteryConfigurationDataUpdate(payload spineapi.EventPayload) {
	if dc, err := client.NewDeviceConfiguration(e.LocalEntity, payload.Entity); err == nil {
		for keyName, event := range map[model.DeviceConfigurationKeyNameType]api.EventType{
			model.DeviceConfigurationKeyNameTypeBatteryType:         DataUpdateBatteryType,
			model.DeviceConfigurationKeyNameTypeMaxCycleCountPerDay: DataUpdateMaxCycleCountPerDay,
		} {
			filter := model.DeviceConfigurationKeyValueDescriptionDataType{
				KeyName: util.Ptr(keyName),
			}
			if dc.CheckEventPayloadDataForFilter(payload.Data, filter) && e.EventCB != nil {
				e.EventCB(payload.Ski, payload.Device, payload.Entity, event)
			}
		}
	}
}

// the electrical connection characteristics of a battery were updated
func (e *MOB) batteryCharacteristicDataUpdate(payload spineapi.EventPayload) {
	if ec, err := client.NewElectricalConnection(e.LocalEntity, payload.Entity); err == nil {
		for characteristicType, event := range map[model.ElectricalConnectionCharacteristicTypeType]api.EventType{
			model.ElectricalConnectionCharacteristicTypeTypeEnergyCapacityNominalMax:   DataUpdateCapacityNominalMax,
			model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax: DataUpdateChargePowerNominalMax,
			model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax:  DataUpdateDischargePowerNominalMax,
		} {
			filter := model.ElectricalConnectionCharacteristicDataType{
				CharacteristicContext: util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
				CharacteristicType:    util.Ptr(characteristicType),
			}
			if ec.CheckEventPayloadDataForFilterDescriptionList(payload.Data, filter) && e.EventCB != nil {
				e.EventCB(payload.Ski, payload.Device, payload.Entity, event)
			}
		}
	}
}

// the measurement data of a battery was updated
func (e *MOB) batteryMeasurementDataUpdate(payload spineapi.EventPayload) {
	if m, err := client.NewMeasurement(e.LocalEntity, payload.Entity); err == nil {
		for scope, event := range map[model.ScopeTypeType]api.EventType{
			model.ScopeTypeTypeStateOfCharge:        DataUpdateStateOfCharge,
			model.ScopeTypeTypeStateOfHealth:        DataUpdateStateOfHealth,
			model.ScopeTypeTypeStateOfEnergy:        DataUpdateStateOfEnergy,
			model.ScopeTypeTypeUseableCapacity:      DataUpdateUsableCapacity,
			model.ScopeTypeTypeDCPower:              DataUpdatePower,
			model.ScopeTypeTypeDCCurrent:            DataUpdateCurrent,
			model.ScopeTypeTypeDCVoltage:            DataUpdateVoltage,
			model.ScopeTypeTypeDCChargeEnergy:       DataUpdateEnergyCharged,
			model.ScopeTypeTypeDCDischargeEnergy:    DataUpdateEnergyDischarged,
			model.ScopeTypeTypeLoadCycleCount:       DataUpdateLoadCycleCount,
			model.ScopeTypeTypeComponentTemperature: DataUpdateTemperature,
		} {
			filter := model.MeasurementDescriptionDataType{
				ScopeType: util.Ptr(scope),
			}
			if m.CheckEventPayloadDataForFilter(payload.Data, filter) && e.EventCB != nil {
				e.EventCB(payload.Ski, payload.Device, payload.Entity, event)
			}
		}
	}
}
