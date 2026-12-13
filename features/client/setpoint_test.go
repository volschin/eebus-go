package client

import (
	"testing"

	"github.com/evcc-io/eebus-go/api"
	shipapi "github.com/evcc-io/ship-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	spinemocks "github.com/evcc-io/spine-go/mocks"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/spine"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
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
	s.sentMessage = append(s.sentMessage[:0], message...)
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
	counter, err := setpoint.WriteSetpointListData(
		data,
		&model.SetpointListDataSelectorsType{SetpointId: util.Ptr(model.SetpointIdType(1))},
		&model.SetpointDataElementsType{TimePeriod: &model.TimePeriodElementsType{}},
	)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"delete"`)
	assert.Contains(s.T(), string(s.sentMessage), `"partial"`)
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

func (s *SetpointSuite) Test_WriteSetpointListData_PreservesCachedEntries() {
	remote := s.remoteEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	cached := &model.SetpointListDataType{SetpointData: []model.SetpointDataType{
		{SetpointId: util.Ptr(model.SetpointIdType(1)), Value: model.NewScaledNumberType(20)},
		{SetpointId: util.Ptr(model.SetpointIdType(2)), Value: model.NewScaledNumberType(23)},
	}}
	_, updateErr := remote.UpdateData(true, model.FunctionTypeSetpointListData, cached, nil, nil)
	assert.Nil(s.T(), updateErr)

	_, err := s.setpoint.WriteSetpointListData([]model.SetpointDataType{{
		SetpointId: util.Ptr(model.SetpointIdType(1)), Value: model.NewScaledNumberType(21),
	}}, nil, nil)
	assert.NoError(s.T(), err)

	cmd := commandFromMessage(s.T(), s.sentMessage)
	assert.Empty(s.T(), cmd.Filter)
	assert.NotNil(s.T(), cmd.SetpointListData)
	assert.Len(s.T(), cmd.SetpointListData.SetpointData, 2)
	assert.Equal(s.T(), 21.0, cmd.SetpointListData.SetpointData[0].Value.GetValue())
	assert.Equal(s.T(), 23.0, cmd.SetpointListData.SetpointData[1].Value.GetValue())
}

func (s *SetpointSuite) Test_WriteSetpointListData_PartialPayload() {
	localEntity, remoteEntity := setupFeatures(
		s.T(),
		s,
		[]featureFunctions{{
			featureType: model.FeatureTypeTypeSetpoint,
			functions:   []model.FunctionType{model.FunctionTypeSetpointListData},
			partial:     true,
		}},
	)
	setpoint, err := NewSetpoint(localEntity, remoteEntity)
	assert.NoError(s.T(), err)

	_, err = setpoint.WriteSetpointListData([]model.SetpointDataType{{
		SetpointId: util.Ptr(model.SetpointIdType(1)), Value: model.NewScaledNumberType(21),
	}}, nil, nil)
	assert.NoError(s.T(), err)

	cmd := commandFromMessage(s.T(), s.sentMessage)
	assert.Len(s.T(), cmd.Filter, 1)
	assert.NotNil(s.T(), cmd.Filter[0].CmdControl.Partial)
	assert.Equal(s.T(), model.FunctionTypeSetpointListData, *cmd.Function)
	assert.Len(s.T(), cmd.SetpointListData.SetpointData, 1)
}
