package poen

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

const (
	minSlotDuration = 5 * time.Minute // [POEN-005/2]
	timeTolerance   = 5 * time.Minute // section 2.2.4
	maxCurveHorizon = 48 * time.Hour  // section 2.2.4
	fallbackDay     = 24 * time.Hour  // [POEN-001/2]
	fallbackFormat  = "15:04:05Z"     // xs:time in UTC
)

// curve describes one of the time series of the use case
type curve struct {
	typ          model.TimeSeriesTypeType
	production   bool // values are negative, the logical maximum is the mathematical minimum
	fallback     bool // times of day without date, maxValue only
	slotCountMax model.TimeSeriesSlotCountType
	dataUpdate   api.EventType
	removed      api.EventType
}

var (
	consumptionCurve = curve{
		typ:          model.TimeSeriesTypeTypeConsumptionLimitCurve,
		slotCountMax: 192,
		dataUpdate:   DataUpdateConsumptionLimitCurve,
	}
	productionCurve = curve{
		typ:          model.TimeSeriesTypeTypeProductionLimitCurve,
		production:   true,
		slotCountMax: 192,
		dataUpdate:   DataUpdateProductionLimitCurve,
	}
	fallbackConsumptionCurve = curve{
		typ:          model.TimeSeriesTypeTypeFallbackConsumptionLimitCurve,
		fallback:     true,
		slotCountMax: 96,
		dataUpdate:   DataUpdateFallbackConsumptionLimitCurve,
		removed:      FallbackConsumptionLimitCurveRemoved,
	}
	fallbackProductionCurve = curve{
		typ:          model.TimeSeriesTypeTypeFallbackProductionLimitCurve,
		production:   true,
		fallback:     true,
		slotCountMax: 96,
		dataUpdate:   DataUpdateFallbackProductionLimitCurve,
		removed:      FallbackProductionLimitCurveRemoved,
	}
)

type POEN struct {
	*usecase.UseCaseBase

	production bool
}

var _ ucapi.CemPOENInterface = (*POEN)(nil)

// Add support for the Power Envelope (POEN) use case as a CEM actor, eventCB is optional;
// production enables scenario 2, only when appliances capable of producing energy are connected
func NewPOEN(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback, production bool) *POEN {
	validActorTypes := []model.UseCaseActorType{model.UseCaseActorTypeTransmissionBroker}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:  model.UseCaseScenarioSupportType(1),
			Mandatory: true,
		},
	}
	if production {
		useCaseScenarios = append(useCaseScenarios, api.UseCaseScenario{
			Scenario:  model.UseCaseScenarioSupportType(2),
			Mandatory: true,
		})
	}
	useCaseScenarios = append(useCaseScenarios, api.UseCaseScenario{
		Scenario:  model.UseCaseScenarioSupportType(3),
		Mandatory: true,
	})

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeCEM,
		model.UseCaseNameTypePowerEnvelope,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		nil,
		true,
	)

	uc := &POEN{
		UseCaseBase: usecase,
		production:  production,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

// return the curves supported by this instance
func (e *POEN) curves() []curve {
	if e.production {
		return []curve{consumptionCurve, productionCurve, fallbackConsumptionCurve, fallbackProductionCurve}
	}

	return []curve{consumptionCurve, fallbackConsumptionCurve}
}

func (e *POEN) AddFeatures() error {
	f := e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	if f == nil {
		return errors.New("could not add feature: " + string(model.FeatureTypeTypeTimeSeries))
	}

	f.AddFunctionType(model.FunctionTypeTimeSeriesDescriptionListData, true, false)
	f.AddFunctionType(model.FunctionTypeTimeSeriesConstraintsListData, true, false)
	f.AddFunctionType(model.FunctionTypeTimeSeriesListData, true, true)
	if err := f.AddWriteApprovalCallback(e.timeSeriesWriteCB); err != nil {
		return err
	}

	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return err
	}

	for _, c := range e.curves() {
		id := ts.AddDescription(model.TimeSeriesDescriptionDataType{
			TimeSeriesType:      util.Ptr(c.typ),
			TimeSeriesWriteable: util.Ptr(true),
			Unit:                util.Ptr(model.UnitOfMeasurementTypeW),
			ScopeType:           util.Ptr(model.ScopeTypeTypeActivePowerLimit),
		})
		if id == nil {
			return errors.New("could not add time series description: " + string(c.typ))
		}

		// the slot value bound towards 0W is fixed, the other one is set with the nominal max
		constraints := model.TimeSeriesConstraintsDataType{
			TimeSeriesId: id,
			SlotCountMax: util.Ptr(c.slotCountMax),
		}
		if c.production {
			constraints.SlotValueMax = model.NewScaledNumberType(0)
		} else {
			constraints.SlotValueMin = model.NewScaledNumberType(0)
		}
		if err := ts.UpdateConstraints(constraints); err != nil {
			return err
		}

		// curves are offered without values after a (re)start, section 2.2.2.1
		if err := ts.UpdateDataForId(model.TimeSeriesDataType{
			TimeSeriesId:   id,
			TimeSeriesSlot: []model.TimeSeriesSlotType{},
		}); err != nil {
			return err
		}
	}

	return nil
}

// return the time series id and constraints of a curve
func (e *POEN) curveIdAndConstraints(ts *server.TimeSeries, c curve) (model.TimeSeriesIdType, model.TimeSeriesConstraintsDataType, error) {
	descriptions, err := ts.GetDescriptionsForFilter(model.TimeSeriesDescriptionDataType{
		TimeSeriesType: util.Ptr(c.typ),
		ScopeType:      util.Ptr(model.ScopeTypeTypeActivePowerLimit),
	})
	if err != nil || len(descriptions) != 1 || descriptions[0].TimeSeriesId == nil {
		return 0, model.TimeSeriesConstraintsDataType{}, api.ErrDataNotAvailable
	}
	id := *descriptions[0].TimeSeriesId

	constraints, _ := ts.GetConstraints()
	for _, item := range constraints {
		if item.TimeSeriesId != nil && *item.TimeSeriesId == id {
			return id, item, nil
		}
	}

	return id, model.TimeSeriesConstraintsDataType{TimeSeriesId: &id}, nil
}

func (e *POEN) approveOrDenyWrite(msg *spineapi.Message, err error) {
	f := e.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)

	result := model.ErrorType{
		ErrorNumber: model.ErrorNumberType(0),
	}

	// NACK with "command rejected", sections 3.4.1.4, 3.4.2.4 and 3.4.3.4
	if err != nil {
		result.ErrorNumber = model.ErrorNumberType(7)
		result.Description = util.Ptr(model.DescriptionType(err.Error()))
	}

	f.ApproveOrDenyWrite(msg, result)
}

// callback invoked on incoming write messages to the TimeSeries server feature
func (e *POEN) timeSeriesWriteCB(msg *spineapi.Message) {
	// without a msg counter spine has no pending approval to answer
	if msg.RequestHeader == nil || msg.RequestHeader.MsgCounter == nil {
		return
	}

	err := e.checkWrite(msg, time.Now())
	if err != nil {
		logging.Log().Debugf("POEN timeSeriesWriteCB: %s", err)
	}

	go e.approveOrDenyWrite(msg, err)
}

// check an incoming write against the rules of the use case, a rejected write leaves the curves unchanged
func (e *POEN) checkWrite(msg *spineapi.Message, now time.Time) error {
	data := msg.Cmd.TimeSeriesListData
	if data == nil {
		return errors.New("invalid message")
	}

	// only complete curves replace the existing data, [POEN-006]
	if msg.FilterDelete != nil || (msg.FilterPartial != nil && msg.FilterPartial.TimeSeriesListDataSelectors != nil) {
		return errors.New("only complete curves can be written")
	}

	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return err
	}

	written := make(map[model.TimeSeriesIdType]bool)

	for _, c := range e.curves() {
		id, constraints, err := e.curveIdAndConstraints(ts, c)
		if err != nil {
			return err
		}

		for _, item := range data.TimeSeriesData {
			if item.TimeSeriesId == nil || *item.TimeSeriesId != id {
				continue
			}

			if err := c.validate(item.TimeSeriesSlot, constraints, now); err != nil {
				return fmt.Errorf("%s: %w", c.typ, err)
			}

			written[id] = true
		}

		// a full write replaces the whole list and would drop the curves it does not contain
		if msg.FilterPartial == nil && !written[id] {
			return fmt.Errorf("%s: missing in full write", c.typ)
		}
	}

	return nil
}

// validate the slots of a curve, sections 2.2.4, 2.2.6 and 2.6.2
func (c curve) validate(slots []model.TimeSeriesSlotType, constraints model.TimeSeriesConstraintsDataType, now time.Time) error {
	if len(slots) == 0 {
		// removing all slots of a fallback curve is permitted, section 2.2.7
		if c.fallback {
			return nil
		}
		return errors.New("no slots")
	}

	if constraints.SlotCountMax != nil && len(slots) > int(*constraints.SlotCountMax) {
		return errors.New("too many slots")
	}

	lower, upper := math.Inf(-1), math.Inf(1)
	if constraints.SlotValueMin != nil {
		lower = constraints.SlotValueMin.GetValue()
	}
	if constraints.SlotValueMax != nil {
		upper = constraints.SlotValueMax.GetValue()
	}

	var start, firstEnd, end time.Time

	for i, slot := range slots {
		slotStart, duration, err := c.slotTime(slot)
		if err != nil {
			return err
		}

		if duration < minSlotDuration {
			return errors.New("slot duration below 5 minutes")
		}

		// [POEN-005/1]
		if i == 0 {
			start, firstEnd = slotStart, slotStart.Add(duration)
		} else if !slotStart.Equal(end) {
			return errors.New("time gap between slots")
		}
		end = slotStart.Add(duration)

		values, err := c.values(slot)
		if err != nil {
			return err
		}

		// values in mathematical order between the constraints, section 2.6.2
		prev := lower
		for _, value := range append(values, upper) {
			if value < prev {
				return errors.New("slot value out of permitted range")
			}
			prev = value
		}
	}

	if c.fallback {
		day := time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC) // the date of a parsed xs:time
		if !start.Equal(day) || !end.Equal(day.Add(fallbackDay)) {
			return errors.New("curve does not cover 00:00 to 24:00")
		}
		return nil
	}

	if start.After(now.Add(timeTolerance)) || !firstEnd.After(now.Add(-timeTolerance)) {
		return errors.New("first slot does not contain the current time")
	}

	if end.After(now.Add(maxCurveHorizon + timeTolerance)) {
		return errors.New("curve ends later than 48 hours")
	}

	return nil
}

// return start and duration of a slot, [POEN-001/1], [POEN-001/2], [POEN-001/3]
func (c curve) slotTime(slot model.TimeSeriesSlotType) (time.Time, time.Duration, error) {
	if slot.TimePeriod == nil || slot.TimePeriod.StartTime == nil || slot.Duration == nil {
		return time.Time{}, 0, errors.New("slot start time or duration missing")
	}

	duration, err := slot.Duration.GetTimeDuration()
	if err != nil {
		return time.Time{}, 0, errors.New("invalid slot duration")
	}

	var start time.Time
	if c.fallback {
		start, err = model.NewTimeType(string(*slot.TimePeriod.StartTime)).GetTime()
	} else {
		start, err = slot.TimePeriod.StartTime.GetDateTimeType().GetTime()
	}
	if err != nil {
		return time.Time{}, 0, errors.New("invalid slot start time")
	}

	return start, duration, nil
}

// return the slot values in ascending mathematical order
func (c curve) values(slot model.TimeSeriesSlotType) ([]float64, error) {
	if slot.MaxValue == nil {
		return nil, errors.New("slot maxValue missing")
	}

	if c.fallback {
		return []float64{slot.MaxValue.GetValue()}, nil
	}

	if slot.MinValue == nil {
		return nil, errors.New("slot minValue missing")
	}

	if c.production {
		return []float64{slot.MaxValue.GetValue(), slot.MinValue.GetValue()}, nil
	}

	return []float64{slot.MinValue.GetValue(), slot.MaxValue.GetValue()}, nil
}
