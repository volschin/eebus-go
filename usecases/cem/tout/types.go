package tout

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case, use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "cem-tout-UseCaseSupportUpdate"

	// Scenario 1, 2 & 3: a broker wrote the tiers of a tariff, use `IncentiveTableDescription` to get the current data
	DataUpdateIncentiveTableDescription api.EventType = "cem-tout-DataUpdateIncentiveTableDescription"

	// Scenario 1, 2 & 3: a broker wrote the slots of a tariff, use `IncentiveTable` to get the current data
	DataUpdateIncentiveTable api.EventType = "cem-tout-DataUpdateIncentiveTable"
)
