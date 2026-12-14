package client

import (
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	shipapi "github.com/evcc-io/ship-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	spinemocks "github.com/evcc-io/spine-go/mocks"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/spine"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestSetpointSuite(t *testing.T) {
	suite.Run(t, new(SetpointSuite))
}

type SetpointSuite struct {
	suite.Suite

	localEntity  spineapi.EntityLocalInterface
	remoteEntity spineapi.EntityRemoteInterface

	setpoint    *Setpoint
	sentMessage []byte
}

var _ shipapi.ShipConnectionDataWriterInterface = (*SetpointSuite)(nil)

func (s *SetpointSuite) WriteShipMessageWithPayload(message []byte) {
	s.sentMessage = message
}

func (s *SetpointSuite) BeforeTest(suiteName, testName string) {
	s.localEntity, s.remoteEntity = setupFeatures(
		s.T(),
		s,
		[]featureFunctions{
			{
				featureType: model.FeatureTypeTypeSetpoint,
				functions: []model.FunctionType{
					model.FunctionTypeSetpointDescriptionListData,
					model.FunctionTypeSetpointConstraintsListData,
					model.FunctionTypeSetpointListData,
				},
			},
		},
	)

	var err error
	s.setpoint, err = NewSetpoint(s.localEntity, nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), s.setpoint)

	s.setpoint, err = NewSetpoint(s.localEntity, s.remoteEntity)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), s.setpoint)
}

func (s *SetpointSuite) Test_RequestSetpointDescriptions() {
	counter, err := s.setpoint.RequestSetpointDescriptions(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}

func (s *SetpointSuite) Test_RequestSetpointConstraints() {
	counter, err := s.setpoint.RequestSetpointConstraints(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}

func (s *SetpointSuite) Test_RequestSetpoints() {
	counter, err := s.setpoint.RequestSetpoints(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}

func (s *SetpointSuite) Test_WriteSetpointListData() {
	counter, err := s.setpoint.WriteSetpointListData(nil, nil, nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), counter)

	data := []model.SetpointDataType{}
	counter, err = s.setpoint.WriteSetpointListData(data, nil, nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), counter)

	data = []model.SetpointDataType{
		{
			SetpointId: util.Ptr(model.SetpointIdType(1)),
			Value:      model.NewScaledNumberType(21),
		},
	}
	counter, err = s.setpoint.WriteSetpointListData(data, nil, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Nil(s.T(), counter)

	remote := s.remoteEntity.Device().FeatureByEntityTypeAndRole(s.remoteEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	_, updateErr := remote.UpdateData(true, model.FunctionTypeSetpointListData, &model.SetpointListDataType{
		SetpointData: []model.SetpointDataType{
			{SetpointId: util.Ptr(model.SetpointIdType(7)), Value: model.NewScaledNumberType(19)},
		},
	}, nil, nil)
	assert.Nil(s.T(), updateErr)

	counter, err = s.setpoint.WriteSetpointListData(data, nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"setpointId":7`)
}

func (s *SetpointSuite) Test_WriteSetpointListData_PartialDelete() {
	localEntity, remoteEntity := setupFeatures(
		s.T(),
		s,
		[]featureFunctions{
			{
				featureType: model.FeatureTypeTypeSetpoint,
				functions:   []model.FunctionType{model.FunctionTypeSetpointListData},
				partial:     true,
			},
		},
	)
	setpoint, err := NewSetpoint(localEntity, remoteEntity)
	assert.Nil(s.T(), err)

	data := []model.SetpointDataType{
		{
			SetpointId: util.Ptr(model.SetpointIdType(1)),
			Value:      model.NewScaledNumberType(21),
		},
	}
	results := make(chan model.MsgCounterType, 1)
	counter, err := setpoint.WriteSetpointListDataWithResult(
		data,
		&model.SetpointListDataSelectorsType{SetpointId: util.Ptr(model.SetpointIdType(1))},
		&model.SetpointDataElementsType{TimePeriod: &model.TimePeriodElementsType{}},
		func(result model.ResultDataType, counter model.MsgCounterType) {
			assert.Equal(s.T(), util.Ptr(model.ErrorNumberTypeNoError), result.ErrorNumber)
			results <- counter
		},
	)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"delete"`)
	assert.Contains(s.T(), string(s.sentMessage), `"partial"`)

	require.Nil(s.T(), setpoint.featureLocal.HandleMessage(&spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(100)), MsgCounterReference: counter,
		},
		CmdClassifier: model.CmdClassifierTypeResult,
		Cmd: model.CmdType{ResultData: &model.ResultDataType{
			ErrorNumber: util.Ptr(model.ErrorNumberTypeNoError),
		}},
		FeatureRemote: setpoint.featureRemote,
		EntityRemote:  remoteEntity,
		DeviceRemote:  remoteEntity.Device(),
	}))
	select {
	case ref := <-results:
		assert.Equal(s.T(), *counter, ref)
	case <-time.After(time.Second):
		s.T().Fatal("missing result callback")
	}
}

func TestSetpointFullWriteAbortsOnMergeError(t *testing.T) {
	remote := spinemocks.NewFeatureRemoteInterface(t)
	function := model.FunctionTypeSetpointListData
	remote.EXPECT().Operations().Return(map[model.FunctionType]spineapi.OperationsInterface{
		function: spine.NewOperations(true, false, true, false),
	})
	remote.EXPECT().DataCopy(function).Return([]model.SetpointDataType{{SetpointId: util.Ptr(model.SetpointIdType(1))}})
	remote.EXPECT().UpdateData(false, function, mock.Anything, (*model.FilterType)(nil), (*model.FilterType)(nil)).Return(
		nil, model.NewErrorType(model.ErrorNumberTypeCommandRejected, "merge failed"),
	)
	sp := &Setpoint{Feature: &Feature{featureRemote: remote}}
	counter, err := sp.WriteSetpointListData([]model.SetpointDataType{{
		SetpointId: util.Ptr(model.SetpointIdType(1)), Value: model.NewScaledNumberType(20),
	}}, nil, nil)
	assert.ErrorContains(t, err, "merge failed")
	assert.Nil(t, counter)
}
