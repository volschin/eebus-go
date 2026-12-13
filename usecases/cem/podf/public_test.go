package podf

import (
	"time"

	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func forecast(now time.Time, durations ...time.Duration) []ucapi.PowerForecastSlot {
	slots := make([]ucapi.PowerForecastSlot, 0, len(durations))
	start := now.Add(-time.Minute)
	for _, duration := range durations {
		slots = append(slots, ucapi.PowerForecastSlot{Start: start, Duration: duration, Value: 1000})
		start = start.Add(duration)
	}
	return slots
}

func (s *CemPODFSuite) Test_PowerForecast() {
	_, err := s.sut.PowerForecast()
	assert.NotNil(s.T(), err)

	now := time.Now().UTC().Truncate(time.Second)
	slots := forecast(now, time.Hour, 11*time.Hour)
	slots[0].Value = -2000
	slots[0].MinValue = util.Ptr(-3000.0)
	slots[0].MaxValue = util.Ptr(-1000.0)

	assert.Nil(s.T(), s.sut.SetPowerForecast(slots))

	result, err := s.sut.PowerForecast()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), len(slots), len(result))
	for index := range slots {
		assert.True(s.T(), slots[index].Start.Equal(result[index].Start))
		assert.Equal(s.T(), slots[index].Duration, result[index].Duration)
		assert.Equal(s.T(), slots[index].Value, result[index].Value)
		assert.Equal(s.T(), slots[index].MinValue, result[index].MinValue)
		assert.Equal(s.T(), slots[index].MaxValue, result[index].MaxValue)
	}

	// a shorter update replaces the previous forecast
	assert.Nil(s.T(), s.sut.SetPowerForecast(forecast(now, 12*time.Hour)))

	result, err = s.sut.PowerForecast()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 1, len(result))
}

// PODF TS 2.2.2, 2.2.3, Table 19: forecast curve rules
func (s *CemPODFSuite) Test_ValidatePowerForecast() {
	now := time.Now()

	assert.Nil(s.T(), validatePowerForecast(forecast(now, time.Hour, 11*time.Hour), now))

	gap := forecast(now, time.Hour, 11*time.Hour)
	gap[1].Start = gap[1].Start.Add(time.Minute)

	overlap := forecast(now, time.Hour, 11*time.Hour)
	overlap[1].Start = overlap[1].Start.Add(-time.Minute)

	future := forecast(now.Add(2*time.Minute), 12*time.Hour)

	past := forecast(now, 30*time.Second, 12*time.Hour)

	minAbove := forecast(now, 12*time.Hour)
	minAbove[0].MinValue = util.Ptr(1001.0)

	maxBelow := forecast(now, 12*time.Hour)
	maxBelow[0].MaxValue = util.Ptr(999.0)

	for name, slots := range map[string][]ucapi.PowerForecastSlot{
		"empty":          nil,
		"zero duration":  forecast(now, 12*time.Hour, 0),
		"gap":            gap,
		"overlap":        overlap,
		"starts later":   future,
		"ends before":    past,
		"shorter than 6": forecast(now, 5*time.Hour),
		"longer than 48": forecast(now, 49*time.Hour),
		"min above":      minAbove,
		"max below":      maxBelow,
	} {
		assert.NotNil(s.T(), validatePowerForecast(slots, now), name)
		assert.NotNil(s.T(), s.sut.SetPowerForecast(slots), name)
	}
}

// PODF TS Table 20 and 2.6.1
func (s *CemPODFSuite) Test_NominalMax() {
	_, err := s.sut.ContractualConsumptionNominalMax()
	assert.NotNil(s.T(), err)

	_, err = s.sut.ContractualProductionNominalMax()
	assert.NotNil(s.T(), err)

	assert.NotNil(s.T(), s.sut.SetContractualConsumptionNominalMax(-1))
	assert.NotNil(s.T(), s.sut.SetContractualProductionNominalMax(-1))

	assert.Nil(s.T(), s.sut.SetContractualConsumptionNominalMax(30000))
	assert.Nil(s.T(), s.sut.SetContractualProductionNominalMax(10000))

	value, err := s.sut.ContractualConsumptionNominalMax()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 30000.0, value)

	value, err = s.sut.ContractualProductionNominalMax()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 10000.0, value)
}
