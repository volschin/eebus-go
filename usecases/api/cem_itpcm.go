package api

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
)

// Actor: Customer Energy Management
// UseCase: Incentive Table based Power Consumption Management
type CemITPCMInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the maximum number of successive simulation cycles of the energy consumer entity,
	// 0 means Scenario 3 is not supported
	SimulationCyclesMax(entity spineapi.EntityRemoteInterface) (uint, error)

	// return true if the energy consumer entity can calculate preliminary and committed power plans in parallel
	SimulationConcurrent(entity spineapi.EntityRemoteInterface) (bool, error)

	// return how long the energy consumer entity waits for a requested committed incentive table
	TimeoutIncentiveRequest(entity spineapi.EntityRemoteInterface) (time.Duration, error)

	// return how long the energy consumer entity blocks Scenario 4 after Scenario 2
	WaitIncentiveWriteable(entity spineapi.EntityRemoteInterface) (time.Duration, error)

	// Scenario 2 & 4

	// return true if the energy consumer entity requests a committed incentive table
	CommittedIncentiveTableRequested(entity spineapi.EntityRemoteInterface) (bool, error)

	// return true if the energy consumer entity permits writing its committed incentive table
	CommittedIncentiveTableWriteable(entity spineapi.EntityRemoteInterface) (bool, error)

	// return the constraints of the committed incentive table of the energy consumer entity
	CommittedIncentiveTableConstraints(entity spineapi.EntityRemoteInterface) (IncentiveTableConstraints, error)

	// send the tiers and slots of a committed incentive table to the energy consumer entity,
	// fails if the table is not writeable or the data violates the use case rules
	WriteCommittedIncentiveTable(entity spineapi.EntityRemoteInterface, description IncentiveTariffDescription, slots []IncentiveTableSlot) error

	// Scenario 2 & 5

	// return the committed power plan of the energy consumer entity
	CommittedPowerPlan(entity spineapi.EntityRemoteInterface) (ChargePlan, error)

	// Scenario 3

	// return true if the energy consumer entity permits writing its preliminary incentive table
	PreliminaryIncentiveTableWriteable(entity spineapi.EntityRemoteInterface) (bool, error)

	// return the constraints of the preliminary incentive table of the energy consumer entity
	PreliminaryIncentiveTableConstraints(entity spineapi.EntityRemoteInterface) (IncentiveTableConstraints, error)

	// send the tiers and slots of a preliminary incentive table to the energy consumer entity,
	// fails if the table is not writeable or the data violates the use case rules
	WritePreliminaryIncentiveTable(entity spineapi.EntityRemoteInterface, description IncentiveTariffDescription, slots []IncentiveTableSlot) error

	// return the preliminary power plan of the energy consumer entity,
	// a plan without slots means the calculation was aborted
	PreliminaryPowerPlan(entity spineapi.EntityRemoteInterface) (ChargePlan, error)
}
