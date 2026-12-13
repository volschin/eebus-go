package server_test

import (
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

func TestTimeSeriesSuite(t *testing.T) {
	suite.Run(t, new(TimeSeriesSuite))
}

type TimeSeriesSuite struct {
	suite.Suite

	sut *server.TimeSeries
}

func (s *TimeSeriesSuite) BeforeTest(suiteName, testName string) {
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(s.T())
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	eebusService := service.NewService(configuration, serviceHandler)
	_ = eebusService.Setup()
	localEntity := eebusService.LocalDevice().EntityForType(model.EntityTypeTypeCEM)

	var err error
	s.sut, err = server.NewTimeSeries(localEntity)
	assert.NotNil(s.T(), err)

	f := localEntity.GetOrAddFeature(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeTimeSeriesDescriptionListData, true, false)
	f.AddFunctionType(model.FunctionTypeTimeSeriesConstraintsListData, true, false)
	f.AddFunctionType(model.FunctionTypeTimeSeriesListData, true, false)

	s.sut, err = server.NewTimeSeries(localEntity)
	assert.Nil(s.T(), err)
}

func (s *TimeSeriesSuite) Test_UpdateConstraints() {
	err := s.sut.UpdateConstraints(model.TimeSeriesConstraintsDataType{})
	assert.NotNil(s.T(), err)

	id := s.sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypeConsumptionLimitCurve)})

	err = s.sut.UpdateConstraints(model.TimeSeriesConstraintsDataType{
		TimeSeriesId: id,
		SlotCountMax: util.Ptr(model.TimeSeriesSlotCountType(192)),
	})
	assert.Nil(s.T(), err)

	// a partial update keeps the other fields
	err = s.sut.UpdateConstraints(model.TimeSeriesConstraintsDataType{
		TimeSeriesId: id,
		SlotValueMin: model.NewScaledNumberType(0),
	})
	assert.Nil(s.T(), err)

	constraints, err := s.sut.GetConstraints()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 1, len(constraints))
	assert.Equal(s.T(), util.Ptr(model.TimeSeriesSlotCountType(192)), constraints[0].SlotCountMax)
	assert.Equal(s.T(), 0.0, constraints[0].SlotValueMin.GetValue())
}

func (s *TimeSeriesSuite) Test_UpdateDataForId_Empty() {
	id := s.sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypeConsumptionLimitCurve)})

	slot := model.TimeSeriesSlotType{TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(0)), MaxValue: model.NewScaledNumberType(1000)}
	err := s.sut.UpdateDataForId(model.TimeSeriesDataType{TimeSeriesId: id, TimeSeriesSlot: []model.TimeSeriesSlotType{slot}})
	assert.Nil(s.T(), err)

	// an empty slot list removes the slots
	err = s.sut.UpdateDataForId(model.TimeSeriesDataType{TimeSeriesId: id, TimeSeriesSlot: []model.TimeSeriesSlotType{}})
	assert.Nil(s.T(), err)

	data, err := s.sut.GetDataForFilter(model.TimeSeriesDescriptionDataType{TimeSeriesId: id})
	if err == nil {
		for _, item := range data {
			assert.Empty(s.T(), item.TimeSeriesSlot)
		}
	}
}

func (s *TimeSeriesSuite) Test_AddDescription() {
	id := s.sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(5))})
	assert.Nil(s.T(), id)

	id = s.sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypePlan)})
	assert.Equal(s.T(), util.Ptr(model.TimeSeriesIdType(0)), id)

	id = s.sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypeConstraints)})
	assert.Equal(s.T(), util.Ptr(model.TimeSeriesIdType(1)), id)
}

func (s *TimeSeriesSuite) Test_UpdateDataForId() {
	err := s.sut.UpdateDataForId(model.TimeSeriesDataType{})
	assert.NotNil(s.T(), err)

	err = s.sut.UpdateDataForId(model.TimeSeriesDataType{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(0))})
	assert.NotNil(s.T(), err)

	plan := s.sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypePlan)})
	other := s.sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypeConstraints)})

	err = s.sut.UpdateDataForId(model.TimeSeriesDataType{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(5))})
	assert.NotNil(s.T(), err)

	slot := func(id uint, value float64) model.TimeSeriesSlotType {
		return model.TimeSeriesSlotType{
			TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(id)),
			Value:            model.NewScaledNumberType(value),
		}
	}

	err = s.sut.UpdateDataForId(model.TimeSeriesDataType{TimeSeriesId: other, TimeSeriesSlot: []model.TimeSeriesSlotType{slot(0, 7)}})
	assert.Nil(s.T(), err)

	err = s.sut.UpdateDataForId(model.TimeSeriesDataType{TimeSeriesId: plan, TimeSeriesSlot: []model.TimeSeriesSlotType{slot(0, 1), slot(1, 2)}})
	assert.Nil(s.T(), err)

	// a shorter update has to drop the slots it no longer contains
	err = s.sut.UpdateDataForId(model.TimeSeriesDataType{TimeSeriesId: plan, TimeSeriesSlot: []model.TimeSeriesSlotType{slot(0, 3)}})
	assert.Nil(s.T(), err)

	data, err := s.sut.GetDataForFilter(model.TimeSeriesDescriptionDataType{TimeSeriesId: plan})
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 1, len(data))
	assert.Equal(s.T(), []model.TimeSeriesSlotType{slot(0, 3)}, data[0].TimeSeriesSlot)

	data, err = s.sut.GetDataForFilter(model.TimeSeriesDescriptionDataType{TimeSeriesId: other})
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), []model.TimeSeriesSlotType{slot(0, 7)}, data[0].TimeSeriesSlot)
}
