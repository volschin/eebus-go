package poen

import (
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

func TestPOENSuite(t *testing.T) {
	suite.Run(t, new(POENSuite))
}

type POENSuite struct {
	suite.Suite

	sut *POEN

	service           api.ServiceInterface
	timeSeriesFeature spineapi.FeatureLocalInterface

	events []api.EventType
}

func (s *POENSuite) Event(ski string, device spineapi.DeviceRemoteInterface, entity spineapi.EntityRemoteInterface, event api.EventType) {
	s.events = append(s.events, event)
}

func (s *POENSuite) BeforeTest(suiteName, testName string) {
	s.events = nil
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(s.T())
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	s.service = service.NewService(configuration, serviceHandler)
	_ = s.service.Setup()

	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	s.sut = NewPOEN(localEntity, s.Event, true)
	assert.Nil(s.T(), s.sut.AddFeatures())
	s.sut.AddUseCase()

	s.timeSeriesFeature = localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
}

// return slots of the given duration starting at start
func slots(start time.Time, duration time.Duration, values ...[2]float64) []model.TimeSeriesSlotType {
	var result []model.TimeSeriesSlotType

	for i, v := range values {
		result = append(result, model.TimeSeriesSlotType{
			TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(i)),
			TimePeriod: &model.TimePeriodType{
				StartTime: model.NewAbsoluteOrRelativeTimeTypeFromTime(start.Add(time.Duration(i) * duration)),
			},
			Duration: model.NewDurationType(duration),
			MinValue: model.NewScaledNumberType(v[0]),
			MaxValue: model.NewScaledNumberType(v[1]),
		})
	}

	return result
}

// return fallback slots of the given duration starting at 00:00
func fallbackSlots(duration time.Duration, values ...float64) []model.TimeSeriesSlotType {
	var result []model.TimeSeriesSlotType

	for i, v := range values {
		start := time.Time{}.Add(time.Duration(i) * duration)
		result = append(result, model.TimeSeriesSlotType{
			TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(i)),
			TimePeriod: &model.TimePeriodType{
				StartTime: model.NewAbsoluteOrRelativeTimeType(start.Format(fallbackFormat)),
			},
			Duration: model.NewDurationType(duration),
			MaxValue: model.NewScaledNumberType(v),
		})
	}

	return result
}
