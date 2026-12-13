package api

import "github.com/evcc-io/eebus-go/api"

// Actor: CEM
// UseCase: Power Envelope
type CemPOENInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the minimum and maximum active power consumption limit curve,
	// ErrDataNotAvailable if no curve is (yet) available
	ConsumptionLimitCurve() ([]PowerLimitCurveSlot, error)

	// set Slot Value Max (>= 0) of the consumption limit curve and its fallback curve, curve values above are rejected;
	// recommended is the contractual consumption nominal max
	SetConsumptionSlotValueMax(value float64) error

	// Scenario 2

	// return the minimum and maximum active power production limit curve with negative values,
	// ErrNotSupported without production support, ErrDataNotAvailable if no curve is (yet) available
	ProductionLimitCurve() ([]PowerLimitCurveSlot, error)

	// set Slot Value Min (<= 0) of the production limit curve and its fallback curve, curve values below are rejected;
	// recommended is the negative contractual production nominal max
	SetProductionSlotValueMin(value float64) error

	// Scenarios 1 and 2

	// delete the values of the consumption and production limit curves,
	// e.g. when switching to the unlimited behaviour
	ClearPowerLimitationCurves() error

	// Scenario 3

	// return the fallback maximum active power consumption limit curve
	FallbackConsumptionLimitCurve() ([]PowerLimitCurveSlot, error)

	// set the fallback maximum active power consumption limit curve covering 00:00 to 24:00 UTC,
	// e.g. the pre-configured default curve
	SetFallbackConsumptionLimitCurve(slots []PowerLimitCurveSlot) error

	// return the fallback maximum active power production limit curve with negative values
	FallbackProductionLimitCurve() ([]PowerLimitCurveSlot, error)

	// set the fallback maximum active power production limit curve covering 00:00 to 24:00 UTC,
	// e.g. the pre-configured default curve
	SetFallbackProductionLimitCurve(slots []PowerLimitCurveSlot) error
}
