package mps

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case, use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "ma-mps-UseCaseSupportUpdate"

	// Scenario 1: PV string DC power, use `Power` to get the current data
	DataUpdatePower api.EventType = "ma-mps-DataUpdatePower"

	// Scenario 2: PV string DC current, use `Current` to get the current data
	DataUpdateCurrent api.EventType = "ma-mps-DataUpdateCurrent"

	// Scenario 3: PV string DC voltage, use `Voltage` to get the current data
	DataUpdateVoltage api.EventType = "ma-mps-DataUpdateVoltage"

	// Scenario 4: PV string DC energy, use `Energy` to get the current data
	DataUpdateEnergy api.EventType = "ma-mps-DataUpdateEnergy"

	// Scenario 5: PV string insulation resistance, use `InsulationResistance` to get the current data
	DataUpdateInsulationResistance api.EventType = "ma-mps-DataUpdateInsulationResistance"

	// Scenario 5: PV string panel tilt, use `Tilt` to get the current data
	DataUpdateTilt api.EventType = "ma-mps-DataUpdateTilt"

	// Scenario 5: PV string panel azimuth, use `Azimuth` to get the current data
	DataUpdateAzimuth api.EventType = "ma-mps-DataUpdateAzimuth"

	// Scenario 6: PV string internal component temperature, use `Temperature` to get the current data
	DataUpdateTemperature api.EventType = "ma-mps-DataUpdateTemperature"
)
