package poen

import (
	"errors"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// return the slots of a curve
func (e *POEN) curveSlots(c curve) ([]ucapi.PowerLimitCurveSlot, error) {
	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return nil, err
	}

	data, err := ts.GetDataForFilter(model.TimeSeriesDescriptionDataType{
		TimeSeriesType: util.Ptr(c.typ),
		ScopeType:      util.Ptr(model.ScopeTypeTypeActivePowerLimit),
	})
	if err != nil || len(data) != 1 || len(data[0].TimeSeriesSlot) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	var result []ucapi.PowerLimitCurveSlot

	for _, slot := range data[0].TimeSeriesSlot {
		start, duration, err := c.slotTime(slot)
		if err != nil || slot.MaxValue == nil {
			return nil, api.ErrDataInvalid
		}

		item := ucapi.PowerLimitCurveSlot{
			Start:    start,
			Duration: duration,
			MaxValue: slot.MaxValue.GetValue(),
		}
		if slot.MinValue != nil {
			item.MinValue = slot.MinValue.GetValue()
		}

		result = append(result, item)
	}

	return result, nil
}

// set the slot value constraint opposite to 0W of the curves of a direction, section 2.6.2
func (e *POEN) setSlotValueBound(value float64, curves ...curve) error {
	if curves[0].production && value > 0 || !curves[0].production && value < 0 {
		return errors.New("slot value bound has the wrong sign")
	}

	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return err
	}

	for _, c := range curves {
		id, _, err := e.curveIdAndConstraints(ts, c)
		if err != nil {
			return err
		}

		constraints := model.TimeSeriesConstraintsDataType{TimeSeriesId: &id}
		if c.production {
			constraints.SlotValueMin = model.NewScaledNumberType(value)
		} else {
			constraints.SlotValueMax = model.NewScaledNumberType(value)
		}

		if err := ts.UpdateConstraints(constraints); err != nil {
			return err
		}
	}

	return nil
}

// set the slots of a fallback curve after validating them
func (e *POEN) setFallbackCurve(c curve, slots []ucapi.PowerLimitCurveSlot) error {
	// an empty curve is only accepted from the Transmission Broker as removal request
	if len(slots) == 0 {
		return api.ErrMissingData
	}

	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return err
	}

	id, constraints, err := e.curveIdAndConstraints(ts, c)
	if err != nil {
		return err
	}

	data := model.TimeSeriesDataType{
		TimeSeriesId:   &id,
		TimeSeriesSlot: []model.TimeSeriesSlotType{},
	}

	for i, slot := range slots {
		data.TimeSeriesSlot = append(data.TimeSeriesSlot, model.TimeSeriesSlotType{
			TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(i)),
			TimePeriod: &model.TimePeriodType{
				StartTime: model.NewAbsoluteOrRelativeTimeType(slot.Start.UTC().Format(fallbackFormat)),
			},
			Duration: model.NewDurationType(slot.Duration),
			MaxValue: model.NewScaledNumberType(slot.MaxValue),
		})
	}

	if err := c.validate(data.TimeSeriesSlot, constraints, time.Now()); err != nil {
		return err
	}

	return ts.UpdateDataForId(data)
}

// Scenario 1

// return the minimum and maximum active power consumption limit curve
func (e *POEN) ConsumptionLimitCurve() ([]ucapi.PowerLimitCurveSlot, error) {
	return e.curveSlots(consumptionCurve)
}

// set Slot Value Max of the consumption limit curve and its fallback curve, [POEN-013/7], [POEN-033/7]
func (e *POEN) SetConsumptionSlotValueMax(value float64) error {
	return e.setSlotValueBound(value, consumptionCurve, fallbackConsumptionCurve)
}

// Scenario 2

// return the minimum and maximum active power production limit curve
func (e *POEN) ProductionLimitCurve() ([]ucapi.PowerLimitCurveSlot, error) {
	if !e.production {
		return nil, api.ErrNotSupported
	}

	return e.curveSlots(productionCurve)
}

// set Slot Value Min of the production limit curve and its fallback curve, [POEN-023/6], [POEN-034/6]
func (e *POEN) SetProductionSlotValueMin(value float64) error {
	if !e.production {
		return api.ErrNotSupported
	}

	return e.setSlotValueBound(value, productionCurve, fallbackProductionCurve)
}

// Scenarios 1 and 2

// delete the values of the consumption and production limit curves, section 2.2.2.3
func (e *POEN) ClearPowerLimitationCurves() error {
	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return err
	}

	for _, c := range e.curves() {
		if c.fallback {
			continue
		}

		id, _, err := e.curveIdAndConstraints(ts, c)
		if err != nil {
			return err
		}

		if err := ts.UpdateDataForId(model.TimeSeriesDataType{
			TimeSeriesId:   &id,
			TimeSeriesSlot: []model.TimeSeriesSlotType{},
		}); err != nil {
			return err
		}
	}

	return nil
}

// Scenario 3

// return the fallback maximum active power consumption limit curve
func (e *POEN) FallbackConsumptionLimitCurve() ([]ucapi.PowerLimitCurveSlot, error) {
	return e.curveSlots(fallbackConsumptionCurve)
}

// set the fallback maximum active power consumption limit curve
func (e *POEN) SetFallbackConsumptionLimitCurve(slots []ucapi.PowerLimitCurveSlot) error {
	return e.setFallbackCurve(fallbackConsumptionCurve, slots)
}

// return the fallback maximum active power production limit curve
func (e *POEN) FallbackProductionLimitCurve() ([]ucapi.PowerLimitCurveSlot, error) {
	if !e.production {
		return nil, api.ErrNotSupported
	}

	return e.curveSlots(fallbackProductionCurve)
}

// set the fallback maximum active power production limit curve
func (e *POEN) SetFallbackProductionLimitCurve(slots []ucapi.PowerLimitCurveSlot) error {
	if !e.production {
		return api.ErrNotSupported
	}

	return e.setFallbackCurve(fallbackProductionCurve, slots)
}
