package client

import (
	"testing"

	shipapi "github.com/evcc-io/ship-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

func TestStateInformationSuite(t *testing.T) {
	suite.Run(t, new(StateInformationSuite))
}

type StateInformationSuite struct {
	suite.Suite

	localEntity  spineapi.EntityLocalInterface
	remoteEntity spineapi.EntityRemoteInterface

	stateInformation *StateInformation
	sentMessage      []byte
}

var _ shipapi.ShipConnectionDataWriterInterface = (*StateInformationSuite)(nil)

func (s *StateInformationSuite) WriteShipMessageWithPayload(message []byte) {
	s.sentMessage = message
}

func (s *StateInformationSuite) BeforeTest(suiteName, testName string) {
	s.localEntity, s.remoteEntity = setupFeatures(
		s.T(),
		s,
		[]featureFunctions{
			{
				featureType: model.FeatureTypeTypeStateInformation,
				functions: []model.FunctionType{
					model.FunctionTypeStateInformationListData,
				},
			},
		},
	)

	var err error
	s.stateInformation, err = NewStateInformation(s.localEntity, nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), s.stateInformation)

	s.stateInformation, err = NewStateInformation(s.localEntity, s.remoteEntity)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), s.stateInformation)
}

func (s *StateInformationSuite) Test_RequestData() {
	counter, err := s.stateInformation.RequestData(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}
