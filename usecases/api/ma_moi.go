package api

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: Monitoring Appliance
// UseCase: Monitoring of Inverter
type MaMOIInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the manufacturer data of the inverter
	ManufacturerData(entity spineapi.EntityRemoteInterface) (ManufacturerData, error)

	// return the grid code of the inverter, format "[country;]technical connection rule[;year][;ancillary]"
	GridCode(entity spineapi.EntityRemoteInterface) (string, error)

	// Scenario 2

	// return the operating state and the vendor specific state code of the inverter
	OperatingState(entity spineapi.EntityRemoteInterface) (model.DeviceDiagnosisOperatingStateType, string, error)

	// return the PV string availability status: unknown, disconnected, connected, available or inOperation
	PvStringAvailabilityStatus(entity spineapi.EntityRemoteInterface) (string, error)

	// return the battery availability status: unknown, disconnected, connected, available or inOperation
	BatteryAvailabilityStatus(entity spineapi.EntityRemoteInterface) (string, error)

	// return the public grid connection status: unknown, disconnected or connected
	GridConnectionStatus(entity spineapi.EntityRemoteInterface) (string, error)

	// return the detailed inverter states and whether each of them is active
	StateInformation(entity spineapi.EntityRemoteInterface) (map[model.StateInformationType]bool, error)

	// Scenario 3

	// return the total apparent power in VA, always non-negative
	ApparentPower(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the phase specific apparent power in VA, always non-negative
	ApparentPowerPerPhase(entity spineapi.EntityRemoteInterface) (map[model.ElectricalConnectionPhaseNameType]float64, error)

	// return the total reactive power in var
	ReactivePower(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the phase specific reactive power in var
	ReactivePowerPerPhase(entity spineapi.EntityRemoteInterface) (map[model.ElectricalConnectionPhaseNameType]float64, error)

	// Scenario 4

	// return the cumulated total AC yield in Wh, negative values are used for production
	YieldTotal(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the AC yield of the current day in Wh, negative values are used for production
	YieldDay(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the AC yields of previous days in Wh, negative values are used for production
	YieldDayHistory(entity spineapi.EntityRemoteInterface) ([]PeriodValue, error)

	// return the AC yield of the current month in Wh, negative values are used for production
	YieldMonth(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the AC yields of previous months in Wh, negative values are used for production
	YieldMonthHistory(entity spineapi.EntityRemoteInterface) ([]PeriodValue, error)

	// return the AC yield of the current year in Wh, negative values are used for production
	YieldYear(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the AC yields of previous years in Wh, negative values are used for production
	YieldYearHistory(entity spineapi.EntityRemoteInterface) ([]PeriodValue, error)

	// Scenario 5

	// return the power factor cos phi, positive values are used for consumption
	PowerFactor(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 6

	// return the nominal maximum active power production in W
	PowerProductionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal maximum active power consumption in W
	PowerConsumptionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal maximum apparent power production in VA
	ApparentPowerProductionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal maximum apparent power consumption in VA
	ApparentPowerConsumptionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal minimum AC charge power of the attached batteries in W
	BatteryChargePowerNominalMin(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal maximum AC charge power of the attached batteries in W
	BatteryChargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the currently maximum AC charge power of the attached batteries in W
	BatteryChargePowerMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal minimum AC discharge power of the attached batteries in W
	BatteryDischargePowerNominalMin(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal maximum AC discharge power of the attached batteries in W
	BatteryDischargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the currently maximum AC discharge power of the attached batteries in W
	BatteryDischargePowerMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the time currently required to reach the maximum battery charge power
	TimeToAcChargePowerMax(entity spineapi.EntityRemoteInterface) (time.Duration, error)

	// return the time currently required to reach the maximum battery discharge power
	TimeToAcDischargePowerMax(entity spineapi.EntityRemoteInterface) (time.Duration, error)

	// Scenario 7

	// return the internal component temperature converted to the requested unit (degC, degF or K)
	Temperature(entity spineapi.EntityRemoteInterface, unit model.UnitOfMeasurementType) (float64, error)
}
