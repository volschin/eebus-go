package moi

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/measurement"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/temperature"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 1

// return the manufacturer data of the inverter
func (e *MOI) ManufacturerData(entity spineapi.EntityRemoteInterface) (ucapi.ManufacturerData, error) {
	if !e.IsCompatibleEntityType(entity) {
		return ucapi.ManufacturerData{}, api.ErrNoCompatibleEntity
	}

	return internal.ManufacturerData(e.LocalEntity, entity)
}

// return the grid code of the inverter
func (e *MOI) GridCode(entity spineapi.EntityRemoteInterface) (string, error) {
	return e.stringValue(entity, model.DeviceConfigurationKeyNameTypeInverterGridCode)
}

// Scenario 2

// return the operating state and the vendor specific state code of the inverter
func (e *MOI) OperatingState(entity spineapi.EntityRemoteInterface) (model.DeviceDiagnosisOperatingStateType, string, error) {
	if !e.IsCompatibleEntityType(entity) {
		return "", "", api.ErrNoCompatibleEntity
	}

	deviceDiagnosis, err := client.NewDeviceDiagnosis(e.LocalEntity, entity)
	if err != nil {
		return "", "", err
	}

	data, err := deviceDiagnosis.GetState()
	if err != nil {
		return "", "", err
	}
	if data.OperatingState == nil {
		return "", "", api.ErrDataNotAvailable
	}

	return *data.OperatingState, internal.Deref((*string)(data.VendorStateCode)), nil
}

// return the PV string availability status
func (e *MOI) PvStringAvailabilityStatus(entity spineapi.EntityRemoteInterface) (string, error) {
	return e.stringValue(entity, model.DeviceConfigurationKeyNameTypePvStringAvailabilityStatus)
}

// return the battery availability status
func (e *MOI) BatteryAvailabilityStatus(entity spineapi.EntityRemoteInterface) (string, error) {
	return e.stringValue(entity, model.DeviceConfigurationKeyNameTypeBatteryAvailabilityStatus)
}

// return the public grid connection status
func (e *MOI) GridConnectionStatus(entity spineapi.EntityRemoteInterface) (string, error) {
	return e.stringValue(entity, model.DeviceConfigurationKeyNameTypeGridConnectionStatus)
}

// return the detailed inverter states and whether each of them is active
func (e *MOI) StateInformation(entity spineapi.EntityRemoteInterface) (map[model.StateInformationType]bool, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	stateInformation, err := client.NewStateInformation(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	data, err := stateInformation.GetDataForFilter(model.StateInformationDataType{})
	if err != nil {
		return nil, err
	}

	result := make(map[model.StateInformationType]bool, len(data))
	for _, item := range data {
		if item.StateInformation != nil && item.IsActive != nil {
			result[*item.StateInformation] = *item.IsActive
		}
	}
	if len(result) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return result, nil
}

// Scenario 3

// return the total apparent power
func (e *MOI) ApparentPower(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurementValue(entity, model.MeasurementTypeTypePower, model.ScopeTypeTypeACPowerApparentTotal)
}

// return the phase specific apparent power
func (e *MOI) ApparentPowerPerPhase(entity spineapi.EntityRemoteInterface) (map[model.ElectricalConnectionPhaseNameType]float64, error) {
	return e.perPhase(entity, model.ScopeTypeTypeACPowerApparent)
}

// return the total reactive power
func (e *MOI) ReactivePower(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurementValue(entity, model.MeasurementTypeTypePower, model.ScopeTypeTypeACPowerReactiveTotal)
}

// return the phase specific reactive power
func (e *MOI) ReactivePowerPerPhase(entity spineapi.EntityRemoteInterface) (map[model.ElectricalConnectionPhaseNameType]float64, error) {
	return e.perPhase(entity, model.ScopeTypeTypeACPowerReactive)
}

// Scenario 4

// return the cumulated total AC yield
func (e *MOI) YieldTotal(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurementValue(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldTotal)
}

// return the AC yield of the current day
func (e *MOI) YieldDay(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurementValue(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldDay)
}

// return the AC yields of previous days
func (e *MOI) YieldDayHistory(entity spineapi.EntityRemoteInterface) ([]ucapi.PeriodValue, error) {
	return e.history(entity, model.ScopeTypeTypeACYieldDay)
}

// return the AC yield of the current month
func (e *MOI) YieldMonth(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurementValue(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldMonth)
}

// return the AC yields of previous months
func (e *MOI) YieldMonthHistory(entity spineapi.EntityRemoteInterface) ([]ucapi.PeriodValue, error) {
	return e.history(entity, model.ScopeTypeTypeACYieldMonth)
}

// return the AC yield of the current year
func (e *MOI) YieldYear(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurementValue(entity, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldYear)
}

// return the AC yields of previous years
func (e *MOI) YieldYearHistory(entity spineapi.EntityRemoteInterface) ([]ucapi.PeriodValue, error) {
	return e.history(entity, model.ScopeTypeTypeACYieldYear)
}

// Scenario 5

// return the power factor cos phi
func (e *MOI) PowerFactor(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurementValue(entity, model.MeasurementTypeTypePowerFactor, model.ScopeTypeTypeACCosPhi)
}

// Scenario 6

// return the nominal maximum active power production
func (e *MOI) PowerProductionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax)
}

// return the nominal maximum active power consumption
func (e *MOI) PowerConsumptionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax)
}

// return the nominal maximum apparent power production
func (e *MOI) ApparentPowerProductionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypeApparentPowerProductionNominalMax)
}

// return the nominal maximum apparent power consumption
func (e *MOI) ApparentPowerConsumptionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypeApparentPowerConsumptionNominalMax)
}

// return the nominal minimum AC charge power of the attached batteries
func (e *MOI) BatteryChargePowerNominalMin(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMin)
}

// return the nominal maximum AC charge power of the attached batteries
func (e *MOI) BatteryChargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax)
}

// return the currently maximum AC charge power of the attached batteries
func (e *MOI) BatteryChargePowerMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionMax)
}

// return the nominal minimum AC discharge power of the attached batteries
func (e *MOI) BatteryDischargePowerNominalMin(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMin)
}

// return the nominal maximum AC discharge power of the attached batteries
func (e *MOI) BatteryDischargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax)
}

// return the currently maximum AC discharge power of the attached batteries
func (e *MOI) BatteryDischargePowerMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.characteristic(entity, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerProductionMax)
}

// return the time currently required to reach the maximum battery charge power
func (e *MOI) TimeToAcChargePowerMax(entity spineapi.EntityRemoteInterface) (time.Duration, error) {
	return e.secondsValue(entity, model.DeviceConfigurationKeyNameTypeTimeToAcChargePowerMax)
}

// return the time currently required to reach the maximum battery discharge power
func (e *MOI) TimeToAcDischargePowerMax(entity spineapi.EntityRemoteInterface) (time.Duration, error) {
	return e.secondsValue(entity, model.DeviceConfigurationKeyNameTypeTimeToAcDischargePowerMax)
}

// Scenario 7

// return the internal component temperature converted to the requested unit
func (e *MOI) Temperature(entity spineapi.EntityRemoteInterface, unit model.UnitOfMeasurementType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	m, err := client.NewMeasurement(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
		ScopeType:       util.Ptr(model.ScopeTypeTypeComponentTemperature),
	}
	data, err := m.GetDataForFilter(filter)
	if err != nil || len(data) == 0 || data[0].Value == nil || data[0].MeasurementId == nil {
		return 0, api.ErrDataNotAvailable
	}

	// MOI-005: out of range and erroneous values shall be ignored
	if data[0].ValueState != nil && *data[0].ValueState != model.MeasurementValueStateTypeNormal {
		return 0, api.ErrDataInvalid
	}

	description, err := m.GetDescriptionForId(*data[0].MeasurementId)
	if err != nil || description.Unit == nil {
		return 0, api.ErrDataNotAvailable
	}

	return temperature.ConvertTemperature(data[0].Value.GetValue(), *description.Unit, unit)
}

// helper

func (e *MOI) measurementValue(entity spineapi.EntityRemoteInterface, measurementType model.MeasurementTypeType, scope model.ScopeTypeType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	return measurement.Value(e.LocalEntity, entity, measurementType, scope)
}

func (e *MOI) perPhase(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (map[model.ElectricalConnectionPhaseNameType]float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypePower),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(scope),
	}
	return internal.MeasurementPhaseSpecificDataForFilter(e.LocalEntity, entity, filter, model.EnergyDirectionTypeConsume, ucapi.PhaseNameMapping)
}

func (e *MOI) history(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) ([]ucapi.PeriodValue, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	m, err := client.NewMeasurement(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeEnergy),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(scope),
	}
	data, err := m.GetSeriesDataForFilter(filter)
	if err != nil {
		return nil, err
	}

	var result []ucapi.PeriodValue
	for _, item := range data {
		// MOI-005: out of range and erroneous values shall be ignored
		if item.Value == nil || item.Timestamp == nil ||
			(item.ValueState != nil && *item.ValueState != model.MeasurementValueStateTypeNormal) {
			continue
		}

		timestamp, err := item.Timestamp.GetTime()
		if err != nil {
			continue
		}

		value := ucapi.PeriodValue{
			Timestamp: timestamp,
			Value:     item.Value.GetValue(),
		}
		if item.EvaluationPeriod != nil && item.EvaluationPeriod.StartTime != nil {
			value.Start, _ = item.EvaluationPeriod.StartTime.GetTime()
		}
		if item.EvaluationPeriod != nil && item.EvaluationPeriod.EndTime != nil {
			value.End, _ = item.EvaluationPeriod.EndTime.GetTime()
		}

		result = append(result, value)
	}
	if len(result) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return result, nil
}

func (e *MOI) characteristic(
	entity spineapi.EntityRemoteInterface,
	context model.ElectricalConnectionCharacteristicContextType,
	characteristicType model.ElectricalConnectionCharacteristicTypeType,
) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	electricalConnection, err := client.NewElectricalConnection(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	filter := model.ElectricalConnectionCharacteristicDataType{
		CharacteristicContext: util.Ptr(context),
		CharacteristicType:    util.Ptr(characteristicType),
	}
	data, err := electricalConnection.GetCharacteristicsForFilter(filter)
	if err != nil {
		return 0, err
	}
	if len(data) == 0 || data[0].Value == nil {
		return 0, api.ErrDataNotAvailable
	}

	return data[0].Value.GetValue(), nil
}

func (e *MOI) keyValue(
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

func (e *MOI) stringValue(entity spineapi.EntityRemoteInterface, keyName model.DeviceConfigurationKeyNameType) (string, error) {
	value, err := e.keyValue(entity, keyName, model.DeviceConfigurationKeyValueTypeTypeString)
	if err != nil {
		return "", err
	}
	if value.String == nil {
		return "", api.ErrDataNotAvailable
	}

	return string(*value.String), nil
}

func (e *MOI) secondsValue(entity spineapi.EntityRemoteInterface, keyName model.DeviceConfigurationKeyNameType) (time.Duration, error) {
	value, err := e.keyValue(entity, keyName, model.DeviceConfigurationKeyValueTypeTypeScaledNumber)
	if err != nil {
		return 0, err
	}
	if value.ScaledNumber == nil {
		return 0, api.ErrDataNotAvailable
	}

	return time.Duration(value.ScaledNumber.GetValue() * float64(time.Second)), nil
}
