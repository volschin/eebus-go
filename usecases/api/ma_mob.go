package api

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: Monitoring Appliance
// UseCase: Monitoring of Battery
type MaMOBInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the manufacturer data of the battery entity
	ManufacturerData(entity spineapi.EntityRemoteInterface) (ManufacturerData, error)

	// Scenario 2

	// return the operating state of the battery entity
	OperatingState(entity spineapi.EntityRemoteInterface) (model.DeviceDiagnosisOperatingStateType, error)

	// return the state of charge in % of the usable capacity
	StateOfCharge(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the state of health in % of the nominal capacity
	StateOfHealth(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the remaining energy in Wh
	StateOfEnergy(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the usable capacity in Wh
	UsableCapacity(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 3

	// return the momentary DC power in W, positive for charging, negative for discharging
	Power(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 4

	// return the momentary DC current in A, positive for charging, negative for discharging
	Current(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 5

	// return the DC voltage in V
	Voltage(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 6

	// return the total DC charge energy in Wh
	EnergyCharged(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the total DC discharge energy in Wh
	EnergyDischarged(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 7

	// return the cumulated number of full charge/discharge cycles
	LoadCycleCount(entity spineapi.EntityRemoteInterface) (uint, error)

	// return the battery type: "liIon", "leadAcid", "redoxFlow" or "sodiumIon"
	BatteryType(entity spineapi.EntityRemoteInterface) (string, error)

	// Scenario 8

	// return the nominal capacity in Wh
	CapacityNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal maximum DC charge power in W
	ChargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the nominal maximum DC discharge power in W
	DischargePowerNominalMax(entity spineapi.EntityRemoteInterface) (float64, error)

	// return the maximum number of charge/discharge cycles per day
	MaxCycleCountPerDay(entity spineapi.EntityRemoteInterface) (uint, error)

	// Scenario 9

	// return the internal component temperature and its unit (degC, degF or K)
	Temperature(entity spineapi.EntityRemoteInterface) (float64, model.UnitOfMeasurementType, error)
}
