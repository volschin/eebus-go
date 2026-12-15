package evsoc

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case
	//
	// Use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "ma-evsoc-UseCaseSupportUpdate"

	// EV state of charge data was updated
	//
	// Use `StateOfCharge` to get the current data
	//
	// Use Case EVSOC, Scenario 1
	DataUpdateStateOfCharge api.EventType = "ma-evsoc-DataUpdateStateOfCharge"

	// EV nominal capacity data was updated
	//
	// Use `NominalCapacity` to get the current data
	//
	// Use Case EVSOC, Scenario 2
	DataUpdateNominalCapacity api.EventType = "ma-evsoc-DataUpdateNominalCapacity"

	// EV state of health data was updated
	//
	// Use `StateOfHealth` to get the current data
	//
	// Use Case EVSOC, Scenario 3
	DataUpdateStateOfHealth api.EventType = "ma-evsoc-DataUpdateStateOfHealth"

	// EV travel range data was updated
	//
	// Use `TravelRange` to get the current data
	//
	// Use Case EVSOC, Scenario 4
	DataUpdateTravelRange api.EventType = "ma-evsoc-DataUpdateTravelRange"
)
