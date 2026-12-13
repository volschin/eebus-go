package api

import (
	"time"

	"github.com/evcc-io/spine-go/model"
)

type EVChargeStateType string

const (
	EVChargeStateTypeUnknown   EVChargeStateType = "Unknown"
	EVChargeStateTypeUnplugged EVChargeStateType = "unplugged"
	EVChargeStateTypeError     EVChargeStateType = "error"
	EVChargeStateTypePaused    EVChargeStateType = "paused"
	EVChargeStateTypeActive    EVChargeStateType = "active"
	EVChargeStateTypeFinished  EVChargeStateType = "finished"
)

type OptionalPowerConsumptionInfo struct {
	PowerSequenceId model.PowerSequenceIdType
	Power           *float64
	MaxPower        *float64
	State           model.PowerSequenceStateType
	IsPausable      bool
	IsStoppable     bool
	StartTime       *time.Time
}

// manufacturer data type
type ManufacturerData struct {
	DeviceName                     string
	DeviceCode                     string
	SerialNumber                   string
	SoftwareRevision               string
	HardwareRevision               string
	VendorName                     string
	VendorCode                     string
	BrandName                      string
	PowerSource                    string
	ManufacturerNodeIdentification string
	ManufacturerLabel              string
	ManufacturerDescription        string
}

// Defines a phase specific limit data set
type LoadLimitsPhase struct {
	Phase        model.ElectricalConnectionPhaseNameType // the phase
	IsChangeable bool                                    // if the value can be changed via write, ignored when writing data
	IsActive     bool                                    // if the limit is active
	Value        float64                                 // the limit
}

// Defines a limit data set
type LoadLimit struct {
	Duration       time.Duration // the duration of the limit,
	IsChangeable   bool          // if the value can be changed via write, ignored when writing data
	IsActive       bool          // if the limit is active
	Value          float64       // the limit
	DeleteDuration bool          // if the Duration (TimePeriod in SPINE) should be deleted (only used for write commands. Relevant for LPC & LPP only)
}

// identification
type IdentificationItem struct {
	// the identification value
	Value string

	// the type of the identification value, e.g.
	ValueType model.IdentificationTypeType
}

type EVChargeStrategyType string

const (
	EVChargeStrategyTypeUnknown        EVChargeStrategyType = "unknown"
	EVChargeStrategyTypeNoDemand       EVChargeStrategyType = "nodemand"
	EVChargeStrategyTypeDirectCharging EVChargeStrategyType = "directcharging"
	EVChargeStrategyTypeMinSoC         EVChargeStrategyType = "minsoc"
	EVChargeStrategyTypeTimedCharging  EVChargeStrategyType = "timedcharging"
)

// Contains details about the actual demands from the EV
//
// General:
//   - If duration and energy is 0, charge mode is EVChargeStrategyTypeNoDemand
//   - If duration is 0, charge mode is EVChargeStrategyTypeDirectCharging and the slots should cover at least 48h
//   - If both are != 0, charge mode is EVChargeStrategyTypeTimedCharging and the slots should cover at least the duration, but at max 168h (7d)
type Demand struct {
	MinDemand          float64 // minimum demand in Wh to reach the minSoC setting, 0 if not set
	OptDemand          float64 // demand in Wh to reach the timer SoC setting
	MaxDemand          float64 // the maximum possible demand until the battery is full
	DurationUntilStart float64 // the duration in s from now until charging will start, this could be in the future but usualy is now
	DurationUntilEnd   float64 // the duration in s from now until minDemand or optDemand has to be reached, 0 if direct charge strategy is active
}

// Contains details about an EV generated charging plan
type ChargePlan struct {
	Slots []ChargePlanSlotValue // Individual charging slot details
}

// Contains details about a charging plan slot
type ChargePlanSlotValue struct {
	Start    time.Time // The start time of the slot
	End      time.Time // The duration of the slot
	Value    float64   // planned power value
	MinValue float64   // minimum power value
	MaxValue float64   // maximum power value
}

// Contains details about a power forecast slot, positive values are consumption, negative production
type PowerForecastSlot struct {
	Start    time.Time     // the start time of the slot
	Duration time.Duration // the duration of the slot
	Value    float64       // expected power in W
	MinValue *float64      // minimum power in W, optional
	MaxValue *float64      // maximum power in W, optional
}

// Details about the time slot constraints
type TimeSlotConstraints struct {
	MinSlots             uint          // the minimum number of slots, no minimum if 0
	MaxSlots             uint          // the maximum number of slots, unlimited if 0
	MinSlotDuration      time.Duration // the minimum duration of a slot, no minimum if 0
	MaxSlotDuration      time.Duration // the maximum duration of a slot, unlimited if 0
	SlotDurationStepSize time.Duration // the duration has to be a multiple of this value if != 0
}

// Details about the incentive slot constraints
type IncentiveSlotConstraints struct {
	MinSlots uint // the minimum number of slots, no minimum if 0
	MaxSlots uint // the maximum number of slots, unlimited if 0
}

// Contains the charging summary of a charging session
type ChargingSummary struct {
	Start     time.Time                 // start of the charging session, the time period is omitted if zero
	End       time.Time                 // end of the charging session, now if zero
	Energy    float64                   // charged energy in Wh
	Cost      float64                   // total cost of the charged energy
	Currency  model.CurrencyType        // currency of the cost, e.g. EUR
	Positions []ChargingSummaryPosition // optional shares of grid and self-produced energy
}

// Contains the share of an energy source in a charging summary
type ChargingSummaryPosition struct {
	Type             model.BillPositionTypeType // gridElectricEnergy or selfProducedElectricEnergy
	EnergyPercentage float64                    // share of the charged energy in percent
	CostPercentage   float64                    // share of the total cost in percent
}

// details about the boundary
type TierBoundaryDescription struct {
	// the id of the boundary
	Id uint

	// the type of the boundary
	Type model.TierBoundaryTypeType

	// the unit of the boundary
	Unit model.UnitOfMeasurementType
}

// details about incentive
type IncentiveDescription struct {
	// the id of the incentive
	Id uint

	// the type of the incentive
	Type model.IncentiveTypeType

	// the currency of the incentive, if it is price based
	Currency model.CurrencyType
}

// Contains about one tier in a tariff
type IncentiveTableDescriptionTier struct {
	// the id of the tier
	Id uint

	// the tiers type
	Type model.TierTypeType

	// optional human readable description of the tier, e.g. "Photovoltaic power"
	Label string

	// each tear has 1 to 3 boundaries
	// used for different power limits, e.g. 0-1kW x€, 1-3kW y€, ...
	Boundaries []TierBoundaryDescription

	// each tier has 1 to 3 incentives
	//   - price/costs (absolute or relative)
	//   - renewable energy percentage
	//   - CO2 emissions
	Incentives []IncentiveDescription
}

// Contains details about a tariff
type IncentiveTariffDescription struct {
	// each tariff can have 1 to 3 tiers
	Tiers []IncentiveTableDescriptionTier
}

// Details about the incentive table constraints, 0 means unlimited
type IncentiveTableConstraints struct {
	MaxTiers             uint // the maximum number of tiers
	MaxBoundariesPerTier uint // the maximum number of boundaries per tier
	MaxIncentivesPerTier uint // the maximum number of incentives per tier
	MaxSlots             uint // the maximum number of slots
}

// Contains the tiers of an incentive table slot, a slot ends where the next one starts
type IncentiveTableSlot struct {
	Start time.Time // The start time of the slot
	End   time.Time // The end time of the slot, required for the last slot only
	Tiers []IncentiveTableTier
}

// Contains the power boundary and incentives of a tier within a slot
type IncentiveTableTier struct {
	Id            uint             // the id of the tier description
	LowerBoundary float64          // the power in W from which the tier applies
	Incentives    []IncentiveValue // one value per incentive description of the tier
}

// Contains the value of an incentive
type IncentiveValue struct {
	Id    uint    // the id of the incentive description
	Value float64 // e.g. price per Wh, renewable energy percentage or CO2 emission in kg/Wh
}

// Contains a measured value and its evaluation period
type PeriodValue struct {
	Timestamp time.Time // timestamp of the value
	Start     time.Time // start of the evaluation period, zero if not provided
	End       time.Time // end of the evaluation period, zero if not provided
	Value     float64
}

// Contains details about power limits or incentives for a defined timeframe
type DurationSlotValue struct {
	Duration time.Duration // Duration of this slot
	Value    float64       // Energy Cost or Power Limit
}

// Contains a slot of a Power Envelope limit curve, values in W with the passive sign convention
type PowerLimitCurveSlot struct {
	Start    time.Time     // UTC start of the slot, fallback curves only use the time of day
	Duration time.Duration // duration of the slot
	MinValue float64       // logical minimum, not used by fallback curves
	MaxValue float64       // logical maximum
}

type CompressorPowerConsumptionStateType string

const (
	CompressorPowerConsumptionStateAvailable CompressorPowerConsumptionStateType = "available"
	CompressorPowerConsumptionStateScheduled CompressorPowerConsumptionStateType = "scheduled"
	CompressorPowerConsumptionStateRunning   CompressorPowerConsumptionStateType = "running"
	CompressorPowerConsumptionStatePaused    CompressorPowerConsumptionStateType = "paused"
	CompressorPowerConsumptionStateCompleted CompressorPowerConsumptionStateType = "completed"
	CompressorPowerConsumptionStateStopped   CompressorPowerConsumptionStateType = "stopped" // (aborted)
)

type PendingDeviceConfiguration struct {
	Description       model.DeviceConfigurationKeyValueDescriptionDataType `json:"description"`
	KeyName           model.DeviceConfigurationKeyNameType                 `json:"keyName"`
	Value             *model.DeviceConfigurationKeyValueValueType          `json:"value,omitempty"`
	IsValueChangeable *bool                                                `json:"isValueChangeable,omitempty"`
}

// operation mode of an HVAC system function
type HvacOperationModeType string

const (
	HvacOperationModeTypeAuto HvacOperationModeType = "auto"
	HvacOperationModeTypeOn   HvacOperationModeType = "on"
	HvacOperationModeTypeOff  HvacOperationModeType = "off"
	HvacOperationModeTypeEco  HvacOperationModeType = "eco"
)

// HVAC temperature setpoint, e.g. for a room or domestic hot water
type Setpoint struct {
	// the setpoint identifier
	Id uint

	// the setpoint temperature value
	Value float64

	// the minimum allowed temperature value
	MinValue float64

	// the maximum allowed temperature value
	MaxValue float64

	// whether the setpoint is currently active
	IsActive bool

	// whether the setpoint may be changed by a client
	IsChangeable bool

	// the operation modes using this setpoint, none or several
	OperationModes []HvacOperationModeType
}

// constraints for a setpoint, e.g. an HVAC temperature or a battery power setpoint
type SetpointConstraints struct {
	// the setpoint identifier
	Id uint

	// the minimum allowed setpoint value
	MinValue float64

	// the maximum allowed setpoint value
	MaxValue float64

	// the step size for setpoint value changes
	StepSize float64
}

// DHWSystemFunctionWriteCapabilities describes the currently usable CDSF
// writes for a DHW circuit. A capability is true only when the corresponding
// use-case scenario, remote write operation and changeability metadata permit
// the write.
type DHWSystemFunctionWriteCapabilities struct {
	OperationMode   bool
	StartOneTimeDhw bool
	StopOneTimeDhw  bool
}

// RoomHeatingSetpointState is the complete state of the single room-air
// temperature setpoint selected by CRHT. State() only returns this value when
// every numeric field is present and valid, so an omitted remote field is
// never collapsed into a protocol-significant zero.
type RoomHeatingSetpointState struct {
	// the setpoint identifier
	Id uint

	// the current setpoint temperature value
	Value float64

	// the minimum allowed temperature value
	MinValue float64

	// the maximum allowed temperature value
	MaxValue float64

	// the allowed temperature step size
	StepSize float64

	// whether the setpoint is currently active; an omitted flag means active
	IsActive bool

	// whether the setpoint may be changed; an omitted flag means changeable
	IsChangeable bool

	// whether the remote feature advertises SetpointListData writes
	IsWritable bool
}

// active control mode of a battery inverter
type BatteryControlModeType string

const (
	BatteryControlModeTypePower BatteryControlModeType = "power"
	BatteryControlModeTypePcc   BatteryControlModeType = "pcc"
	BatteryControlModeTypeAuto  BatteryControlModeType = "auto"
)
