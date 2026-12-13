package mps

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/temperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 1

// return the DC power, negative for production
func (e *MPS) Power(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.dcValue(entity, model.MeasurementTypeTypePower, model.ScopeTypeTypeDCPower, model.EnergyDirectionTypeConsume)
}

// Scenario 2

// return the DC current, negative for production
func (e *MPS) Current(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.dcValue(entity, model.MeasurementTypeTypeCurrent, model.ScopeTypeTypeDCCurrent, model.EnergyDirectionTypeConsume)
}

// Scenario 3

// return the DC voltage
func (e *MPS) Voltage(entity spineapi.EntityRemoteInterface) (float64, error) {
	// MPS-002: the voltage does not depend on the energy direction
	return e.dcValue(entity, model.MeasurementTypeTypeVoltage, model.ScopeTypeTypeDCVoltage, "")
}

// Scenario 4

// return the total DC energy, negative for production
func (e *MPS) Energy(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.dcValue(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeDCEnergy, model.EnergyDirectionTypeConsume)
}

// Scenario 5

// return the insulation resistance in Ohm
func (e *MPS) InsulationResistance(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.dcValue(entity, model.MeasurementTypeTypeResistance, model.ScopeTypeTypeInsulationResistance, "")
}

// return the panel tilt in degrees
func (e *MPS) Tilt(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.keyValue(entity, model.DeviceConfigurationKeyNameTypeTilt)
}

// return the panel azimuth in degrees
func (e *MPS) Azimuth(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.keyValue(entity, model.DeviceConfigurationKeyNameTypeAzimuth)
}

// Scenario 6

// return the internal component temperature converted to the requested unit
func (e *MPS) Temperature(entity spineapi.EntityRemoteInterface, unit model.UnitOfMeasurementType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	measurement, err := client.NewMeasurement(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
		ScopeType:       util.Ptr(model.ScopeTypeTypeComponentTemperature),
	}
	data, err := measurement.GetDataForFilter(filter)
	if err != nil || len(data) == 0 || data[0].Value == nil || data[0].MeasurementId == nil {
		return 0, api.ErrDataNotAvailable
	}

	// MPS-005: outOfRange and error values are to be ignored
	if data[0].ValueState != nil && *data[0].ValueState != model.MeasurementValueStateTypeNormal {
		return 0, api.ErrDataInvalid
	}

	description, err := measurement.GetDescriptionForId(*data[0].MeasurementId)
	if err != nil || description.Unit == nil {
		return 0, api.ErrDataNotAvailable
	}

	return temperature.ConvertTemperature(data[0].Value.GetValue(), *description.Unit, unit)
}

// return the single electricity measurement of the scope, checking the positive energy direction if set
func (e *MPS) dcValue(
	entity spineapi.EntityRemoteInterface,
	measurementType model.MeasurementTypeType,
	scope model.ScopeTypeType,
	energyDirection model.EnergyDirectionType,
) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(measurementType),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(scope),
	}
	// DC measurements have no phases, therefore we pass nil for validPhaseNameTypes
	data, err := internal.MeasurementPhaseSpecificDataForFilter(e.LocalEntity, entity, filter, energyDirection, nil)
	if err != nil {
		return 0, err
	}

	if len(data) != 1 {
		return 0, api.ErrDataNotAvailable
	}

	for _, value := range data {
		return value, nil
	}
	// unreachable
	return 0, api.ErrDataNotAvailable
}

// return the scaled number value of the device configuration key
func (e *MPS) keyValue(entity spineapi.EntityRemoteInterface, keyName model.DeviceConfigurationKeyNameType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity)
	if err != nil {
		return 0, api.ErrFunctionNotSupported
	}

	filter := model.DeviceConfigurationKeyValueDescriptionDataType{
		KeyName:   util.Ptr(keyName),
		ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
	}
	data, err := deviceConfiguration.GetKeyValueDataForFilter(filter)
	if err != nil || data == nil || data.Value == nil || data.Value.ScaledNumber == nil {
		return 0, api.ErrDataNotAvailable
	}

	return data.Value.ScaledNumber.GetValue(), nil
}
