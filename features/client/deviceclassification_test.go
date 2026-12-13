package client

import (
	"testing"

	shipapi "github.com/evcc-io/ship-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

func TestDeviceClassificationSuite(t *testing.T) {
	suite.Run(t, new(DeviceClassificationSuite))
}

type DeviceClassificationSuite struct {
	suite.Suite

	localEntity  spineapi.EntityLocalInterface
	remoteEntity spineapi.EntityRemoteInterface

	deviceClassification *DeviceClassification
	sentMessage          []byte
}

var _ shipapi.ShipConnectionDataWriterInterface = (*DeviceClassificationSuite)(nil)

func (s *DeviceClassificationSuite) WriteShipMessageWithPayload(message []byte) {
	s.sentMessage = message
}

func (s *DeviceClassificationSuite) BeforeTest(suiteName, testName string) {
	s.localEntity, s.remoteEntity = setupFeatures(
		s.T(),
		s,
		[]featureFunctions{
			{
				featureType: model.FeatureTypeTypeDeviceClassification,
				functions: []model.FunctionType{
					model.FunctionTypeDeviceClassificationManufacturerData,
					model.FunctionTypeDeviceClassificationUserData,
				},
			},
		},
	)

	var err error
	s.deviceClassification, err = NewDeviceClassification(s.localEntity, nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), s.deviceClassification)

	s.deviceClassification, err = NewDeviceClassification(s.localEntity, s.remoteEntity)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), s.deviceClassification)
}

func (s *DeviceClassificationSuite) Test_RequestManufacturerDetails() {
	counter, err := s.deviceClassification.RequestManufacturerDetails()
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}

func (s *DeviceClassificationSuite) Test_RequestUserData() {
	counter, err := s.deviceClassification.RequestUserData()
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}
