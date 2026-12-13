package itpcm

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case
	// Use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "cem-itpcm-UseCaseSupportUpdate"

	// Scenario 1

	// Energy consumer provided updated negotiation options
	// Use `SimulationCyclesMax`, `SimulationConcurrent`, `TimeoutIncentiveRequest` and `WaitIncentiveWriteable`
	DataUpdateNegotiationOptions api.EventType = "cem-itpcm-DataUpdateNegotiationOptions"

	// Scenario 2, 3 & 4

	// Energy consumer updated incentive table descriptions, constraints or data
	// Use the `...IncentiveTableWriteable` and `...IncentiveTableConstraints` getters
	DataUpdateIncentiveTable api.EventType = "cem-itpcm-DataUpdateIncentiveTable"

	// Scenario 2

	// Energy consumer requested a committed incentive table,
	// call `WriteCommittedIncentiveTable` within `TimeoutIncentiveRequest`
	DataRequestedCommittedIncentiveTable api.EventType = "cem-itpcm-DataRequestedCommittedIncentiveTable"

	// Energy consumer provided a committed power plan
	// Use `CommittedPowerPlan` to get the current data
	DataUpdateCommittedPowerPlan api.EventType = "cem-itpcm-DataUpdateCommittedPowerPlan"

	// Scenario 3

	// Energy consumer permits a simulation phase, call `WritePreliminaryIncentiveTable`
	DataRequestedPreliminaryIncentiveTable api.EventType = "cem-itpcm-DataRequestedPreliminaryIncentiveTable"

	// Energy consumer provided a preliminary power plan
	// Use `PreliminaryPowerPlan` to get the current data
	DataUpdatePreliminaryPowerPlan api.EventType = "cem-itpcm-DataUpdatePreliminaryPowerPlan"
)
