package moi

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entites supporting the Use Case, use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "ma-moi-UseCaseSupportUpdate"

	// Scenario 1: use `ManufacturerData` to get the current data
	DataUpdateManufacturerData api.EventType = "ma-moi-DataUpdateManufacturerData"

	// Scenario 1: use `GridCode` to get the current data
	DataUpdateGridCode api.EventType = "ma-moi-DataUpdateGridCode"

	// Scenario 2: use `OperatingState` to get the current data
	DataUpdateOperatingState api.EventType = "ma-moi-DataUpdateOperatingState"

	// Scenario 2: use `PvStringAvailabilityStatus` to get the current data
	DataUpdatePvStringAvailabilityStatus api.EventType = "ma-moi-DataUpdatePvStringAvailabilityStatus"

	// Scenario 2: use `BatteryAvailabilityStatus` to get the current data
	DataUpdateBatteryAvailabilityStatus api.EventType = "ma-moi-DataUpdateBatteryAvailabilityStatus"

	// Scenario 2: use `GridConnectionStatus` to get the current data
	DataUpdateGridConnectionStatus api.EventType = "ma-moi-DataUpdateGridConnectionStatus"

	// Scenario 2: use `StateInformation` to get the current data
	DataUpdateStateInformation api.EventType = "ma-moi-DataUpdateStateInformation"

	// Scenario 3: use `ApparentPower` to get the current data
	DataUpdateApparentPower api.EventType = "ma-moi-DataUpdateApparentPower"

	// Scenario 3: use `ApparentPowerPerPhase` to get the current data
	DataUpdateApparentPowerPerPhase api.EventType = "ma-moi-DataUpdateApparentPowerPerPhase"

	// Scenario 3: use `ReactivePower` to get the current data
	DataUpdateReactivePower api.EventType = "ma-moi-DataUpdateReactivePower"

	// Scenario 3: use `ReactivePowerPerPhase` to get the current data
	DataUpdateReactivePowerPerPhase api.EventType = "ma-moi-DataUpdateReactivePowerPerPhase"

	// Scenario 4: use `YieldTotal` to get the current data
	DataUpdateYieldTotal api.EventType = "ma-moi-DataUpdateYieldTotal"

	// Scenario 4: use `YieldDay` to get the current data
	DataUpdateYieldDay api.EventType = "ma-moi-DataUpdateYieldDay"

	// Scenario 4: use `YieldDayHistory` to get the current data
	DataUpdateYieldDayHistory api.EventType = "ma-moi-DataUpdateYieldDayHistory"

	// Scenario 4: use `YieldMonth` to get the current data
	DataUpdateYieldMonth api.EventType = "ma-moi-DataUpdateYieldMonth"

	// Scenario 4: use `YieldMonthHistory` to get the current data
	DataUpdateYieldMonthHistory api.EventType = "ma-moi-DataUpdateYieldMonthHistory"

	// Scenario 4: use `YieldYear` to get the current data
	DataUpdateYieldYear api.EventType = "ma-moi-DataUpdateYieldYear"

	// Scenario 4: use `YieldYearHistory` to get the current data
	DataUpdateYieldYearHistory api.EventType = "ma-moi-DataUpdateYieldYearHistory"

	// Scenario 5: use `PowerFactor` to get the current data
	DataUpdatePowerFactor api.EventType = "ma-moi-DataUpdatePowerFactor"

	// Scenario 6: the electrical characteristics were updated, use the nominal and maximum power getters
	DataUpdateCharacteristics api.EventType = "ma-moi-DataUpdateCharacteristics"

	// Scenario 6: use `TimeToAcChargePowerMax` to get the current data
	DataUpdateTimeToAcChargePowerMax api.EventType = "ma-moi-DataUpdateTimeToAcChargePowerMax"

	// Scenario 6: use `TimeToAcDischargePowerMax` to get the current data
	DataUpdateTimeToAcDischargePowerMax api.EventType = "ma-moi-DataUpdateTimeToAcDischargePowerMax"

	// Scenario 7: use `Temperature` to get the current data
	DataUpdateTemperature api.EventType = "ma-moi-DataUpdateTemperature"
)
