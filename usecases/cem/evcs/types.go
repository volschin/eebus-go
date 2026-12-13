package evcs

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case, use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "cem-evcs-UseCaseSupportUpdate"

	// Scenario 1

	// EVSE requested a charging summary, call to WriteChargingSummary required
	DataRequestedChargingSummary api.EventType = "cem-evcs-DataRequestedChargingSummary"
)
