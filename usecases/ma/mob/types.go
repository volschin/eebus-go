package mob

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case, use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "ma-mob-UseCaseSupportUpdate"

	// Use `ManufacturerData` to get the current data, Scenario 1
	DataUpdateManufacturerData api.EventType = "ma-mob-DataUpdateManufacturerData"

	// Use `OperatingState` to get the current data, Scenario 2
	DataUpdateOperatingState api.EventType = "ma-mob-DataUpdateOperatingState"

	// Use `StateOfCharge` to get the current data, Scenario 2
	DataUpdateStateOfCharge api.EventType = "ma-mob-DataUpdateStateOfCharge"

	// Use `StateOfHealth` to get the current data, Scenario 2
	DataUpdateStateOfHealth api.EventType = "ma-mob-DataUpdateStateOfHealth"

	// Use `StateOfEnergy` to get the current data, Scenario 2
	DataUpdateStateOfEnergy api.EventType = "ma-mob-DataUpdateStateOfEnergy"

	// Use `UsableCapacity` to get the current data, Scenario 2
	DataUpdateUsableCapacity api.EventType = "ma-mob-DataUpdateUsableCapacity"

	// Use `Power` to get the current data, Scenario 3
	DataUpdatePower api.EventType = "ma-mob-DataUpdatePower"

	// Use `Current` to get the current data, Scenario 4
	DataUpdateCurrent api.EventType = "ma-mob-DataUpdateCurrent"

	// Use `Voltage` to get the current data, Scenario 5
	DataUpdateVoltage api.EventType = "ma-mob-DataUpdateVoltage"

	// Use `EnergyCharged` to get the current data, Scenario 6
	DataUpdateEnergyCharged api.EventType = "ma-mob-DataUpdateEnergyCharged"

	// Use `EnergyDischarged` to get the current data, Scenario 6
	DataUpdateEnergyDischarged api.EventType = "ma-mob-DataUpdateEnergyDischarged"

	// Use `LoadCycleCount` to get the current data, Scenario 7
	DataUpdateLoadCycleCount api.EventType = "ma-mob-DataUpdateLoadCycleCount"

	// Use `BatteryType` to get the current data, Scenario 7
	DataUpdateBatteryType api.EventType = "ma-mob-DataUpdateBatteryType"

	// Use `CapacityNominalMax` to get the current data, Scenario 8
	DataUpdateCapacityNominalMax api.EventType = "ma-mob-DataUpdateCapacityNominalMax"

	// Use `ChargePowerNominalMax` to get the current data, Scenario 8
	DataUpdateChargePowerNominalMax api.EventType = "ma-mob-DataUpdateChargePowerNominalMax"

	// Use `DischargePowerNominalMax` to get the current data, Scenario 8
	DataUpdateDischargePowerNominalMax api.EventType = "ma-mob-DataUpdateDischargePowerNominalMax"

	// Use `MaxCycleCountPerDay` to get the current data, Scenario 8
	DataUpdateMaxCycleCountPerDay api.EventType = "ma-mob-DataUpdateMaxCycleCountPerDay"

	// Use `Temperature` to get the current data, Scenario 9
	DataUpdateTemperature api.EventType = "ma-mob-DataUpdateTemperature"
)
