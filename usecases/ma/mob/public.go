package mob

import (
	"math"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/measurement"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 1

// return the manufacturer data of the battery
func (e *MOB) ManufacturerData(entity spineapi.EntityRemoteInterface) (ucapi.ManufacturerData, error) {
	if !e.IsCompatibleEntityType(entity) {
		return ucapi.ManufacturerData{}, api.ErrNoCompatibleEntity
	}

	return internal.ManufacturerData(e.LocalEntity, entity)
}

// Scenario 2

// return the operating state of the battery
func (e *MOB) OperatingState(entity spineapi.EntityRemoteInterface) (model.DeviceDiagnosisOperatingStateType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return "", api.ErrNoCompatibleEntity
	}

	deviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, entity)
	if err != nil {
		return "", err
	}

	data, err := deviceDiagnosis.GetState()
	if err != nil {
		return "", err
	}
	if data.OperatingState == nil {
		return "", api.ErrDataNotAvailable
	}

	return *data.OperatingState, nil
}

// return the state of charge in % of the usable capacity
func (e *MOB) StateOfCharge(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypePercentage, model.ScopeTypeTypeStateOfCharge)
}

// return the state of health in % of the nominal capacity
func (e *MOB) StateOfHealth(entity spineapi.EntityRemoteInterface) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	// the specialization does not require a commodity type
	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypePercentage),
		ScopeType:       util.Ptr(model.ScopeTypeTypeStateOfHealth),
	}
	return measurement.ValueForFilter(e.LocalEntity, entity, filter)
}

// return the remaining energy in Wh
func (e *MOB) StateOfEnergy(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeStateOfEnergy)
}

// return the usable capacity in Wh
func (e *MOB) UsableCapacity(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypeCapacity, model.ScopeTypeTypeUseableCapacity)
}

// Scenario 3

// return the momentary DC power in W, positive for charging, negative for discharging
func (e *MOB) Power(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypePower, model.ScopeTypeTypeDCPower)
}

// Scenario 4

// return the momentary DC current in A, positive for charging, negative for discharging
func (e *MOB) Current(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypeCurrent, model.ScopeTypeTypeDCCurrent)
}

// Scenario 5

// return the DC voltage in V
func (e *MOB) Voltage(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypeVoltage, model.ScopeTypeTypeDCVoltage)
}

// Scenario 6

// return the total DC charge energy in Wh
func (e *MOB) EnergyCharged(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeDCChargeEnergy)
}

// return the total DC discharge energy in Wh
func (e *MOB) EnergyDischarged(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.value(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeDCDischargeEnergy)
}

// Scenario 7

// return the cumulated number of full charge/discharge cycles
func (e *MOB) LoadCycleCount(entity spineapi.EntityRemoteInterface) (uint, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeCount),
		ScopeType:       util.Ptr(model.ScopeTypeTypeLoadCycleCount),
	}
	value, err := measurement.ValueForFilter(e.LocalEntity, entity, filter)
	if err != nil {
		return 0, err
	}

	// MOB 3.4.8.1: the count is a non-negative integer
	if value < 0 || value != math.Trunc(value) {
		return 0, api.ErrDataInvalid
	}

	return uint(value), nil
}

// return the battery type: "liIon", "leadAcid", "redoxFlow" or "sodiumIon"
func (e *MOB) BatteryType(entity spineapi.EntityRemoteInterface) (string, error) {
	value, err := e.keyValue(entity, model.DeviceConfigurationKeyNameTypeBatteryType, model.DeviceConfigurationKeyValueTypeTypeString)
	if err != nil {
		return "", err
	}
	if value.String == nil {
		return "", api.ErrDataNotAvailable
	}

	return string(*value.String), nil
}

// Scenario 8

// return the nominal capacity in Wh
func (e *MOB) CapacityNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicTypeTypeEnergyCapacityNominalMax)
}

// return the nominal maximum DC charge power in W
func (e *MOB) ChargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax)
}

// return the nominal maximum DC discharge power in W
func (e *MOB) DischargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax)
}

// return the maximum number of charge/discharge cycles per day
func (e *MOB) MaxCycleCountPerDay(entity spineapi.EntityRemoteInterface) (uint, error) {
	value, err := e.keyValue(entity, model.DeviceConfigurationKeyNameTypeMaxCycleCountPerDay, model.DeviceConfigurationKeyValueTypeTypeScaledNumber)
	if err != nil {
		return 0, err
	}
	if value.ScaledNumber == nil || value.ScaledNumber.Number == nil {
		return 0, api.ErrDataNotAvailable
	}

	// MOB 3.4.9.1: number and scale must not be negative
	if *value.ScaledNumber.Number < 0 || (value.ScaledNumber.Scale != nil && *value.ScaledNumber.Scale < 0) {
		return 0, api.ErrDataInvalid
	}

	return uint(value.ScaledNumber.GetValue()), nil
}

// Scenario 9

// return the internal component temperature and its unit (degC, degF or K)
func (e *MOB) Temperature(entity spineapi.EntityRemoteInterface) (float64, model.UnitOfMeasurementType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, "", api.ErrNoCompatibleEntity
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
		ScopeType:       util.Ptr(model.ScopeTypeTypeComponentTemperature),
	}
	value, err := measurement.ValueForFilter(e.LocalEntity, entity, filter)
	if err != nil {
		return 0, "", err
	}

	m, err := client.NewMeasurement(e.LocalEntity, entity)
	if err != nil {
		return 0, "", err
	}

	desc, err := m.GetDescriptionsForFilter(filter)
	if err != nil || len(desc) == 0 || desc[0].Unit == nil {
		return 0, "", api.ErrDataNotAvailable
	}

	return value, *desc[0].Unit, nil
}

// return the electricity measurement value of the type and scope
func (e *MOB) value(entity spineapi.EntityRemoteInterface, measurementType model.MeasurementTypeType, scope model.ScopeTypeType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	return measurement.Value(e.LocalEntity, entity, measurementType, scope)
}

// return the device configuration value of the key name and value type
func (e *MOB) keyValue(
	entity spineapi.EntityRemoteInterface,
	keyName model.DeviceConfigurationKeyNameType,
	valueType model.DeviceConfigurationKeyValueTypeType,
) (*model.DeviceConfigurationKeyValueValueType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	filter := model.DeviceConfigurationKeyValueDescriptionDataType{
		KeyName:   util.Ptr(keyName),
		ValueType: util.Ptr(valueType),
	}
	data, err := deviceConfiguration.GetKeyValueDataForFilter(filter)
	if err != nil || data == nil || data.Value == nil {
		return nil, api.ErrDataNotAvailable
	}

	return data.Value, nil
}

// return the entity electrical connection characteristic value of the type
func (e *MOB) characteristic(entity spineapi.EntityRemoteInterface, characteristicType model.ElectricalConnectionCharacteristicTypeType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	electricalConnection, err := client.NewElectricalConnection(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	filter := model.ElectricalConnectionCharacteristicDataType{
		CharacteristicContext: util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
		CharacteristicType:    util.Ptr(characteristicType),
	}
	data, err := electricalConnection.GetCharacteristicsForFilter(filter)
	if err != nil || len(data) == 0 || data[0].Value == nil {
		return 0, api.ErrDataNotAvailable
	}

	return data[0].Value.GetValue(), nil
}
