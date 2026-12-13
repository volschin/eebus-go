package poen

import (
	"time"

	"github.com/evcc-io/eebus-go/features/server"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *POENSuite) Test_AddFeatures() {
	ts, err := server.NewTimeSeries(s.sut.LocalEntity)
	assert.Nil(s.T(), err)

	descriptions, err := ts.GetDescriptionsForFilter(model.TimeSeriesDescriptionDataType{})
	assert.Nil(s.T(), err)
	assert.Len(s.T(), descriptions, 4)

	for i, c := range s.sut.curves() {
		id, constraints, err := s.sut.curveIdAndConstraints(ts, c)
		assert.Nil(s.T(), err)
		assert.Equal(s.T(), model.TimeSeriesIdType(i), id)
		assert.Equal(s.T(), c.slotCountMax, *constraints.SlotCountMax)
		assert.True(s.T(), *descriptions[i].TimeSeriesWriteable)
		assert.Equal(s.T(), model.UnitOfMeasurementTypeW, *descriptions[i].Unit)
	}

	// curves are offered without values after a (re)start
	data, _ := ts.GetDataForFilter(model.TimeSeriesDescriptionDataType{})
	for _, item := range data {
		assert.Empty(s.T(), item.TimeSeriesSlot)
	}

	// without production only the consumption curves
	sut := NewPOEN(s.sut.LocalEntity, nil, false)
	assert.Equal(s.T(), []curve{consumptionCurve, fallbackConsumptionCurve}, sut.curves())
}

func (s *POENSuite) Test_validate() {
	now := time.Now().UTC().Truncate(time.Second)
	upper := model.TimeSeriesConstraintsDataType{
		SlotCountMax: util.Ptr(model.TimeSeriesSlotCountType(3)),
		SlotValueMin: model.NewScaledNumberType(0),
		SlotValueMax: model.NewScaledNumberType(10000),
	}
	lower := model.TimeSeriesConstraintsDataType{
		SlotValueMin: model.NewScaledNumberType(-10000),
		SlotValueMax: model.NewScaledNumberType(0),
	}

	tests := []struct {
		name        string
		c           curve
		constraints model.TimeSeriesConstraintsDataType
		slots       []model.TimeSeriesSlotType
		valid       bool
	}{
		{"consumption", consumptionCurve, upper, slots(now, time.Hour, [2]float64{0, 5000}, [2]float64{1000, 1000}), true},
		{"started before now", consumptionCurve, upper, slots(now.Add(-30*time.Minute), time.Hour, [2]float64{0, 5000}), true},
		{"start within tolerance", consumptionCurve, upper, slots(now.Add(4*time.Minute), time.Hour, [2]float64{0, 5000}), true},
		{"starts in the future", consumptionCurve, upper, slots(now.Add(10*time.Minute), time.Hour, [2]float64{0, 5000}), false},
		{"first slot ended", consumptionCurve, upper, slots(now.Add(-2*time.Hour), time.Hour, [2]float64{0, 5000}), false},
		{"longer than 48h", consumptionCurve, upper, slots(now, 25*time.Hour, [2]float64{0, 5000}, [2]float64{0, 5000}), false},
		{"too many slots", consumptionCurve, upper, slots(now, time.Hour, [2]float64{}, [2]float64{}, [2]float64{}, [2]float64{}), false},
		{"slot shorter than 5 minutes", consumptionCurve, upper, slots(now, 4*time.Minute, [2]float64{0, 5000}), false},
		{"min above max", consumptionCurve, upper, slots(now, time.Hour, [2]float64{2000, 1000}), false},
		{"above slot value max", consumptionCurve, upper, slots(now, time.Hour, [2]float64{0, 20000}), false},
		{"below 0W", consumptionCurve, upper, slots(now, time.Hour, [2]float64{-1, 1000}), false},
		{"no slots", consumptionCurve, upper, nil, false},
		{"production", productionCurve, lower, slots(now, time.Hour, [2]float64{-1000, -5000}), true},
		{"production min below max", productionCurve, lower, slots(now, time.Hour, [2]float64{-5000, -1000}), false},
		{"production positive", productionCurve, lower, slots(now, time.Hour, [2]float64{1000, 0}), false},
		{"fallback consumption", fallbackConsumptionCurve, upper, fallbackSlots(8*time.Hour, 5000, 3000, 5000), true},
		{"fallback single slot", fallbackConsumptionCurve, upper, fallbackSlots(24*time.Hour, 5000), true},
		{"fallback not covering the day", fallbackConsumptionCurve, upper, fallbackSlots(8*time.Hour, 5000, 3000), false},
		{"fallback production", fallbackProductionCurve, lower, fallbackSlots(24*time.Hour, -5000), true},
		{"fallback production positive", fallbackProductionCurve, lower, fallbackSlots(24*time.Hour, 5000), false},
		{"fallback removal", fallbackConsumptionCurve, upper, nil, true},
		{"fallback with date", fallbackConsumptionCurve, upper, slots(now, 24*time.Hour, [2]float64{0, 5000}), false},
	}

	for _, tc := range tests {
		err := tc.c.validate(tc.slots, tc.constraints, now)
		assert.Equal(s.T(), tc.valid, err == nil, "%s: %v", tc.name, err)
	}

	// gaps and missing elements
	gap := slots(now, time.Hour, [2]float64{0, 5000}, [2]float64{0, 5000})
	gap[1].TimePeriod.StartTime = model.NewAbsoluteOrRelativeTimeTypeFromTime(now.Add(2 * time.Hour))
	assert.NotNil(s.T(), consumptionCurve.validate(gap, upper, now))

	relative := slots(now, time.Hour, [2]float64{0, 5000})
	relative[0].TimePeriod.StartTime = model.NewAbsoluteOrRelativeTimeTypeFromDuration(0)
	assert.NotNil(s.T(), consumptionCurve.validate(relative, upper, now))

	missing := slots(now, time.Hour, [2]float64{0, 5000})
	missing[0].MinValue = nil
	assert.NotNil(s.T(), consumptionCurve.validate(missing, upper, now))
	missing[0].MaxValue = nil
	assert.NotNil(s.T(), consumptionCurve.validate(missing, upper, now))
	missing[0].Duration = nil
	assert.NotNil(s.T(), consumptionCurve.validate(missing, upper, now))
}

func (s *POENSuite) Test_checkWrite() {
	now := time.Now().UTC().Truncate(time.Second)
	consumption := model.TimeSeriesDataType{
		TimeSeriesId:   util.Ptr(model.TimeSeriesIdType(0)),
		TimeSeriesSlot: slots(now, time.Hour, [2]float64{0, 5000}),
	}
	fallback := model.TimeSeriesDataType{
		TimeSeriesId:   util.Ptr(model.TimeSeriesIdType(2)),
		TimeSeriesSlot: fallbackSlots(24*time.Hour, 5000),
	}
	partial := model.NewFilterTypePartial()

	write := func(filterPartial, filterDelete *model.FilterType, data ...model.TimeSeriesDataType) error {
		return s.sut.checkWrite(&spineapi.Message{
			Cmd:           model.CmdType{TimeSeriesListData: &model.TimeSeriesListDataType{TimeSeriesData: data}},
			FilterPartial: filterPartial,
			FilterDelete:  filterDelete,
		}, now)
	}

	assert.NotNil(s.T(), s.sut.checkWrite(&spineapi.Message{}, now))
	assert.Nil(s.T(), write(partial, nil, consumption))
	assert.Nil(s.T(), write(partial, nil, consumption, fallback))
	// other time series are not checked by this use case
	assert.Nil(s.T(), write(partial, nil, model.TimeSeriesDataType{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(9))}))

	invalid := consumption
	invalid.TimeSeriesSlot = slots(now, time.Hour, [2]float64{0, -1})
	assert.NotNil(s.T(), write(partial, nil, invalid))

	assert.NotNil(s.T(), write(&model.FilterType{
		CmdControl:                  &model.CmdControlType{Partial: &model.ElementTagType{}},
		TimeSeriesListDataSelectors: &model.TimeSeriesListDataSelectorsType{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(0))},
	}, nil, consumption))
	assert.NotNil(s.T(), write(partial, &model.FilterType{CmdControl: &model.CmdControlType{Delete: &model.ElementTagType{}}}))

	// a full write has to contain all curves
	assert.NotNil(s.T(), write(nil, nil, consumption))
	production := model.TimeSeriesDataType{
		TimeSeriesId:   util.Ptr(model.TimeSeriesIdType(1)),
		TimeSeriesSlot: slots(now, time.Hour, [2]float64{0, -5000}),
	}
	fallbackProduction := model.TimeSeriesDataType{
		TimeSeriesId:   util.Ptr(model.TimeSeriesIdType(3)),
		TimeSeriesSlot: fallbackSlots(24*time.Hour, -5000),
	}
	assert.Nil(s.T(), write(nil, nil, consumption, production, fallback, fallbackProduction))

	// no panic without msg counter, approval of a write spine does not wait for is ignored
	s.sut.timeSeriesWriteCB(&spineapi.Message{})
	s.sut.timeSeriesWriteCB(&spineapi.Message{RequestHeader: &model.HeaderType{MsgCounter: util.Ptr(model.MsgCounterType(1))}})
}
