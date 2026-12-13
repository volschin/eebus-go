package client

import (
	"testing"

	"github.com/evcc-io/eebus-go/api"
	shipapi "github.com/evcc-io/ship-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

func TestTimeSeriesSuite(t *testing.T) {
	suite.Run(t, new(TimeSeriesSuite))
}

type TimeSeriesSuite struct {
	suite.Suite

	localEntity  spineapi.EntityLocalInterface
	remoteEntity spineapi.EntityRemoteInterface

	timeSeries  *TimeSeries
	sentMessage []byte
}

var _ shipapi.ShipConnectionDataWriterInterface = (*TimeSeriesSuite)(nil)

func (s *TimeSeriesSuite) WriteShipMessageWithPayload(message []byte) {
	s.sentMessage = message
}

func (s *TimeSeriesSuite) BeforeTest(suiteName, testName string) {
	s.localEntity, s.remoteEntity = setupFeatures(
		s.T(),
		s,
		[]featureFunctions{
			{
				featureType: model.FeatureTypeTypeTimeSeries,
				functions: []model.FunctionType{
					model.FunctionTypeTimeSeriesConstraintsListData,
					model.FunctionTypeTimeSeriesDescriptionListData,
					model.FunctionTypeTimeSeriesListData,
				},
			},
		},
	)

	var err error
	s.timeSeries, err = NewTimeSeries(s.localEntity, nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), s.timeSeries)

	s.timeSeries, err = NewTimeSeries(s.localEntity, s.remoteEntity)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), s.timeSeries)
}

func (s *TimeSeriesSuite) Test_RequestDescription() {
	msgCounter, err := s.timeSeries.RequestDescriptions(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)

	msgCounter, err = s.timeSeries.RequestDescriptions(
		&model.TimeSeriesDescriptionListDataSelectorsType{},
		&model.TimeSeriesDescriptionDataElementsType{},
	)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)
}

func (s *TimeSeriesSuite) Test_RequestConstraints() {
	msgCounter, err := s.timeSeries.RequestConstraints(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)

	msgCounter, err = s.timeSeries.RequestConstraints(
		&model.TimeSeriesConstraintsListDataSelectorsType{},
		&model.TimeSeriesConstraintsDataElementsType{},
	)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)
}

func (s *TimeSeriesSuite) Test_RequestData() {
	counter, err := s.timeSeries.RequestData(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)

	counter, err = s.timeSeries.RequestData(
		&model.TimeSeriesListDataSelectorsType{},
		&model.TimeSeriesDataElementsType{},
	)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}

func (s *TimeSeriesSuite) Test_WriteData() {
	counter, err := s.timeSeries.WriteData(nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), counter)

	data := []model.TimeSeriesDataType{}
	counter, err = s.timeSeries.WriteData(data)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), counter)

	data = []model.TimeSeriesDataType{
		{
			TimeSeriesId: util.Ptr(model.TimeSeriesIdType(1)),
		},
	}
	// without partial writes the other series of the remote have to be known
	counter, err = s.timeSeries.WriteData(data)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Nil(s.T(), counter)

	rFeature := s.remoteEntity.Device().FeatureByEntityTypeAndRole(s.remoteEntity, model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeTimeSeriesListData, &model.TimeSeriesListDataType{
		TimeSeriesData: []model.TimeSeriesDataType{
			{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(1)), TimeSeriesSlot: []model.TimeSeriesSlotType{{TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(9))}}},
			{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(2))},
		},
	}, nil, nil)
	assert.Nil(s.T(), fErr)

	// the full list keeps the other series and replaces the written one
	counter, err = s.timeSeries.WriteData(data)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"timeSeriesId":2`)
	assert.NotContains(s.T(), string(s.sentMessage), `"timeSeriesSlotId":9`)
	assert.NotContains(s.T(), string(s.sentMessage), `"filter"`)

	// with partial writes only the written series is deleted and added
	localP, remoteP := setupFeatures(s.T(), s, []featureFunctions{
		{
			featureType: model.FeatureTypeTypeTimeSeries,
			functions:   []model.FunctionType{model.FunctionTypeTimeSeriesListData},
			partial:     true,
		},
	})
	pTimeSeries, err := NewTimeSeries(localP, remoteP)
	assert.Nil(s.T(), err)
	counter, err = pTimeSeries.WriteData(data)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"delete"`)
	assert.Contains(s.T(), string(s.sentMessage), `"partial"`)
	assert.Contains(s.T(), string(s.sentMessage), `"timeSeriesListDataSelectors"`)

	// remote does not advertise write support -> ErrOperationOnFunctionNotSupported
	localRO, remoteRO := setupFeatures(s.T(), s, []featureFunctions{
		{
			featureType: model.FeatureTypeTypeTimeSeries,
			functions:   []model.FunctionType{model.FunctionTypeTimeSeriesListData},
			readOnly:    true,
		},
	})
	roTimeSeries, err := NewTimeSeries(localRO, remoteRO)
	assert.Nil(s.T(), err)
	counter, err = roTimeSeries.WriteData(data)
	assert.ErrorIs(s.T(), err, api.ErrOperationOnFunctionNotSupported)
	assert.Nil(s.T(), counter)
}
