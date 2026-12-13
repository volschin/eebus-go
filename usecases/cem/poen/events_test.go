package poen

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *POENSuite) Test_HandleEvent() {
	payload := spineapi.EventPayload{
		EventType:     spineapi.EventTypeDataChange,
		ChangeType:    spineapi.ElementChangeUpdate,
		CmdClassifier: util.Ptr(model.CmdClassifierTypeWrite),
		Function:      model.FunctionTypeTimeSeriesListData,
		LocalFeature:  s.timeSeriesFeature,
	}

	// no data
	s.sut.HandleEvent(payload)
	assert.Empty(s.T(), s.events)

	payload.Data = &model.TimeSeriesListDataType{
		TimeSeriesData: []model.TimeSeriesDataType{
			{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(0)), TimeSeriesSlot: slots(time.Now(), time.Hour, [2]float64{0, 1000})},
			{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(1)), TimeSeriesSlot: slots(time.Now(), time.Hour, [2]float64{0, -1000})},
			{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(2)), TimeSeriesSlot: fallbackSlots(24*time.Hour, 1000)},
			{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(3)), TimeSeriesSlot: []model.TimeSeriesSlotType{}},
		},
	}
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{
		DataUpdateConsumptionLimitCurve,
		DataUpdateProductionLimitCurve,
		DataUpdateFallbackConsumptionLimitCurve,
		FallbackProductionLimitCurveRemoved,
	}, s.events)

	// local updates and other functions are ignored
	s.events = nil
	payload.CmdClassifier = util.Ptr(model.CmdClassifierTypeNotify)
	s.sut.HandleEvent(payload)
	payload.CmdClassifier = util.Ptr(model.CmdClassifierTypeWrite)
	payload.Function = model.FunctionTypeTimeSeriesDescriptionListData
	s.sut.HandleEvent(payload)
	assert.Empty(s.T(), s.events)
}
