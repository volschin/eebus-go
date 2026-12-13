package poen

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *POENSuite) Test_LimitCurves() {
	_, err := s.sut.ConsumptionLimitCurve()
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	_, err = s.sut.ProductionLimitCurve()
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	// a curve written by the Transmission Broker
	ts, err := server.NewTimeSeries(s.sut.LocalEntity)
	assert.Nil(s.T(), err)
	start := time.Now().UTC().Truncate(time.Second)
	assert.Nil(s.T(), ts.UpdateDataForId(model.TimeSeriesDataType{
		TimeSeriesId:   util.Ptr(model.TimeSeriesIdType(0)),
		TimeSeriesSlot: slots(start, time.Hour, [2]float64{100, 5000}),
	}))

	curve, err := s.sut.ConsumptionLimitCurve()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), []ucapi.PowerLimitCurveSlot{{Start: start, Duration: time.Hour, MinValue: 100, MaxValue: 5000}}, curve)

	assert.Nil(s.T(), s.sut.ClearPowerLimitationCurves())
	_, err = s.sut.ConsumptionLimitCurve()
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
}

func (s *POENSuite) Test_SlotValueBounds() {
	assert.NotNil(s.T(), s.sut.SetConsumptionSlotValueMax(-1))
	assert.Nil(s.T(), s.sut.SetConsumptionSlotValueMax(10000))
	assert.NotNil(s.T(), s.sut.SetProductionSlotValueMin(8000))
	assert.Nil(s.T(), s.sut.SetProductionSlotValueMin(-8000))

	ts, err := server.NewTimeSeries(s.sut.LocalEntity)
	assert.Nil(s.T(), err)

	for _, c := range s.sut.curves() {
		_, constraints, err := s.sut.curveIdAndConstraints(ts, c)
		assert.Nil(s.T(), err)
		if c.production {
			assert.Equal(s.T(), -8000.0, constraints.SlotValueMin.GetValue())
			assert.Equal(s.T(), 0.0, constraints.SlotValueMax.GetValue())
		} else {
			assert.Equal(s.T(), 0.0, constraints.SlotValueMin.GetValue())
			assert.Equal(s.T(), 10000.0, constraints.SlotValueMax.GetValue())
		}
	}

	// the constraints bound the fallback curve
	day := []ucapi.PowerLimitCurveSlot{{Duration: 24 * time.Hour, MaxValue: 12000}}
	assert.NotNil(s.T(), s.sut.SetFallbackConsumptionLimitCurve(day))
}

func (s *POENSuite) Test_FallbackCurves() {
	_, err := s.sut.FallbackConsumptionLimitCurve()
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	assert.NotNil(s.T(), s.sut.SetFallbackConsumptionLimitCurve(nil))
	assert.NotNil(s.T(), s.sut.SetFallbackConsumptionLimitCurve([]ucapi.PowerLimitCurveSlot{{Duration: 12 * time.Hour, MaxValue: 5000}}))

	day := time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC)
	curve := []ucapi.PowerLimitCurveSlot{
		{Start: day, Duration: 6 * time.Hour, MaxValue: 5000},
		{Start: day.Add(6 * time.Hour), Duration: 18 * time.Hour, MaxValue: 3000},
	}
	assert.Nil(s.T(), s.sut.SetFallbackConsumptionLimitCurve(curve))
	value, err := s.sut.FallbackConsumptionLimitCurve()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), curve, value)

	production := []ucapi.PowerLimitCurveSlot{{Start: day, Duration: 24 * time.Hour, MaxValue: -4000}}
	assert.NotNil(s.T(), s.sut.SetFallbackProductionLimitCurve([]ucapi.PowerLimitCurveSlot{{Start: day, Duration: 24 * time.Hour, MaxValue: 4000}}))
	assert.Nil(s.T(), s.sut.SetFallbackProductionLimitCurve(production))
	value, err = s.sut.FallbackProductionLimitCurve()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), production, value)
}

func (s *POENSuite) Test_WithoutProduction() {
	sut := NewPOEN(s.sut.LocalEntity, nil, false)

	_, err := sut.ProductionLimitCurve()
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)
	_, err = sut.FallbackProductionLimitCurve()
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)
	assert.ErrorIs(s.T(), sut.SetProductionSlotValueMin(-1000), api.ErrNotSupported)
	assert.ErrorIs(s.T(), sut.SetFallbackProductionLimitCurve(nil), api.ErrNotSupported)
}
