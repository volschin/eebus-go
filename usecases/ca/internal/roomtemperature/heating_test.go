package roomtemperature

import (
	"encoding/json"
	"errors"
	"math"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *RoomTemperatureSuite) Test_StateReturnsCompleteDeduplicatedRoomAirSetpoint() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		s.T().Skip("CRHT only")
	}
	state, err := s.sut.State(s.mockRemoteEntity)
	assert.Error(s.T(), err)
	assert.Zero(s.T(), state)

	s.addCompleteRoomAirSetpointState()

	state, err = s.sut.State(s.hvacRoomEntity)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), ucapi.RoomHeatingSetpointState{
		Id:           1,
		Value:        21,
		MinValue:     5,
		MaxValue:     30,
		StepSize:     0.5,
		IsActive:     true,
		IsChangeable: true,
		IsWritable:   true,
	}, state)
}

func (s *RoomTemperatureSuite) Test_HeatingStateUsesAnnouncedUnit() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		_, err := s.sut.State(s.hvacRoomEntity)
		assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)
		return
	}
	s.addCompleteRoomAirSetpointState()
	s.addSetpointDescriptions(model.UnitOfMeasurementTypedegF)
	s.updateSetpointState(model.NewScaledNumberType(68), model.NewScaledNumberType(41), model.NewScaledNumberType(86), model.NewScaledNumberType(0.9))
	state, err := s.sut.State(s.hvacRoomEntity)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), 20.0, state.Value)
	assert.Equal(s.T(), 0.5, state.StepSize)
	_, err = s.sut.WriteRoomAirTemperatureSetpoint(s.hvacRoomEntity, 21, nil)
	assert.NoError(s.T(), err)
	var datagram model.Datagram
	assert.NoError(s.T(), json.Unmarshal(s.sentMessages[len(s.sentMessages)-1], &datagram))
	assert.InDelta(s.T(), 69.8, datagram.Datagram.Payload.Cmd[0].SetpointListData.SetpointData[0].Value.GetValue(), 1e-6)
}

func (s *RoomTemperatureSuite) Test_StateRejectsMissingOrInvalidNumericFields() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		s.T().Skip("CRHT only")
	}
	tests := map[string]struct {
		value   *model.ScaledNumberType
		minimum *model.ScaledNumberType
		maximum *model.ScaledNumberType
		step    *model.ScaledNumberType
	}{
		"missing value":   {nil, model.NewScaledNumberType(5), model.NewScaledNumberType(30), model.NewScaledNumberType(0.5)},
		"missing minimum": {model.NewScaledNumberType(21), nil, model.NewScaledNumberType(30), model.NewScaledNumberType(0.5)},
		"missing maximum": {model.NewScaledNumberType(21), model.NewScaledNumberType(5), nil, model.NewScaledNumberType(0.5)},
		"missing step":    {model.NewScaledNumberType(21), model.NewScaledNumberType(5), model.NewScaledNumberType(30), nil},
		"zero step":       {model.NewScaledNumberType(21), model.NewScaledNumberType(5), model.NewScaledNumberType(30), model.NewScaledNumberType(0)},
		"reversed range":  {model.NewScaledNumberType(21), model.NewScaledNumberType(30), model.NewScaledNumberType(5), model.NewScaledNumberType(0.5)},
	}

	for name, test := range tests {
		s.Run(name, func() {
			s.addCompleteRoomAirSetpointState()
			s.updateSetpointState(test.value, test.minimum, test.maximum, test.step)

			state, err := s.sut.State(s.hvacRoomEntity)
			assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
			assert.Zero(s.T(), state)
		})
	}
}

func (s *RoomTemperatureSuite) Test_StateRejectsSeveralDistinctRoomAirSetpoints() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		s.T().Skip("CRHT only")
	}
	s.addCompleteRoomAirSetpointState()

	hvacFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeHvac, model.RoleTypeServer)
	relations := &model.HvacSystemFunctionSetpointRelationListDataType{
		HvacSystemFunctionSetpointRelationData: []model.HvacSystemFunctionSetpointRelationDataType{
			{SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)), SetpointId: []model.SetpointIdType{1}},
			{SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)), SetpointId: []model.SetpointIdType{2}},
		},
	}
	_, fErr := hvacFeature.UpdateData(true, model.FunctionTypeHvacSystemFunctionSetPointRelationListData, relations, nil, nil)
	assert.Nil(s.T(), fErr)

	setpointFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	descriptions := &model.SetpointDescriptionListDataType{SetpointDescriptionData: []model.SetpointDescriptionDataType{
		{SetpointId: util.Ptr(model.SetpointIdType(1)), ScopeType: util.Ptr(model.ScopeTypeTypeRoomAirTemperature)},
		{SetpointId: util.Ptr(model.SetpointIdType(2)), ScopeType: util.Ptr(model.ScopeTypeTypeRoomAirTemperature)},
	}}
	_, fErr = setpointFeature.UpdateData(true, model.FunctionTypeSetpointDescriptionListData, descriptions, nil, nil)
	assert.Nil(s.T(), fErr)

	state, stateErr := s.sut.State(s.hvacRoomEntity)
	assert.ErrorIs(s.T(), stateErr, api.ErrDataNotAvailable)
	assert.Zero(s.T(), state)
}

func (s *RoomTemperatureSuite) Test_WriteRoomAirTemperatureSetpoint() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		s.T().Skip("CRHT only")
	}
	_, err := s.sut.WriteRoomAirTemperatureSetpoint(s.mockRemoteEntity, 21.5, nil)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.WriteRoomAirTemperatureSetpoint(s.hvacRoomEntity, 21.5, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addCompleteRoomAirSetpointState()
	setpointFeature := s.remoteDevice.FeatureByEntityTypeAndRole(
		s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer,
	)
	setpoints := &model.SetpointListDataType{SetpointData: []model.SetpointDataType{
		{SetpointId: util.Ptr(model.SetpointIdType(1)), Value: model.NewScaledNumberType(21)},
		{SetpointId: util.Ptr(model.SetpointIdType(99)), Value: model.NewScaledNumberType(7)},
	}}
	_, updateErr := setpointFeature.UpdateData(true, model.FunctionTypeSetpointListData, setpoints, nil, nil)
	assert.Nil(s.T(), updateErr)
	msgCounter, err := s.sut.WriteRoomAirTemperatureSetpoint(s.hvacRoomEntity, 21.5, nil)
	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), msgCounter)

	var datagram model.Datagram
	assert.NoError(s.T(), json.Unmarshal(s.sentMessages[len(s.sentMessages)-1], &datagram))
	written := datagram.Datagram.Payload.Cmd[0].SetpointListData.SetpointData
	assert.Len(s.T(), written, 2)
	assert.Equal(s.T(), 21.5, written[0].Value.GetValue())
	assert.Equal(s.T(), 7.0, written[1].Value.GetValue())

	for _, value := range []float64{4.5, 30.5, 21.25, math.NaN(), math.Inf(1)} {
		_, err = s.sut.WriteRoomAirTemperatureSetpoint(s.hvacRoomEntity, value, nil)
		assert.ErrorIs(s.T(), err, api.ErrDataInvalid, "value %v", value)
	}
}

func (s *RoomTemperatureSuite) Test_WriteRoomAirTemperatureSetpointRejectsReadOnlyOrUnchangeableState() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		s.T().Skip("CRHT only")
	}
	s.addCompleteRoomAirSetpointState()
	setpointFeature := s.remoteDevice.FeatureByEntityTypeAndRole(
		s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer,
	)
	setpointFeature.SetOperations([]model.FunctionPropertyType{{
		Function:           util.Ptr(model.FunctionTypeSetpointListData),
		PossibleOperations: &model.PossibleOperationsType{Read: &model.PossibleOperationsReadType{}},
	}})
	_, err := s.sut.WriteRoomAirTemperatureSetpoint(s.hvacRoomEntity, 21.5, nil)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	setpointFeature.SetOperations([]model.FunctionPropertyType{{
		Function: util.Ptr(model.FunctionTypeSetpointListData),
		PossibleOperations: &model.PossibleOperationsType{
			Read:  &model.PossibleOperationsReadType{},
			Write: &model.PossibleOperationsWriteType{},
		},
	}})
	setpoints := &model.SetpointListDataType{SetpointData: []model.SetpointDataType{{
		SetpointId:           util.Ptr(model.SetpointIdType(1)),
		Value:                model.NewScaledNumberType(21),
		IsSetpointChangeable: util.Ptr(false),
	}}}
	_, updateErr := setpointFeature.UpdateData(true, model.FunctionTypeSetpointListData, setpoints, nil, nil)
	assert.Nil(s.T(), updateErr)
	_, err = s.sut.WriteRoomAirTemperatureSetpoint(s.hvacRoomEntity, 21.5, nil)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)
}

type crhtResultHandlerStub struct {
	callback    func(spineapi.ResponseMessage)
	registerErr error
	requests    int
}

func (s *crhtResultHandlerStub) AddResponseCallback(
	_ model.MsgCounterType,
	callback func(spineapi.ResponseMessage),
) error {
	s.callback = callback
	return s.registerErr
}

func (s *crhtResultHandlerStub) RequestSetpoints(
	*model.SetpointListDataSelectorsType,
	*model.SetpointDataElementsType,
) (*model.MsgCounterType, error) {
	s.requests++
	return nil, nil
}

func (s *RoomTemperatureSuite) Test_RegisterSetpointResultCallbackRefreshesBeforeAcceptedCallback() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		s.T().Skip("CRHT only")
	}
	counter := model.MsgCounterType(23)
	handler := &crhtResultHandlerStub{}
	callbackRequests := -1
	err := registerSetpointResultCallback(handler, &counter, func(model.ResultDataType, model.MsgCounterType) {
		callbackRequests = handler.requests
	})
	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), handler.callback)

	noError := model.ErrorNumberTypeNoError
	handler.callback(spineapi.ResponseMessage{Data: &model.ResultDataType{ErrorNumber: &noError}})
	assert.Equal(s.T(), 1, handler.requests)
	assert.Equal(s.T(), 1, callbackRequests)

	rejected := model.ErrorNumberTypeCommandRejected
	handler.callback(spineapi.ResponseMessage{Data: &model.ResultDataType{ErrorNumber: &rejected}})
	assert.Equal(s.T(), 1, handler.requests)
	assert.Equal(s.T(), 1, callbackRequests)
}

func (s *RoomTemperatureSuite) Test_RegisterSetpointResultCallbackReportsRegistrationFailure() {
	if s.systemFunction != model.HvacSystemFunctionTypeTypeHeating {
		s.T().Skip("CRHT only")
	}
	counter := model.MsgCounterType(24)
	registerErr := errors.New("register failed")
	handler := &crhtResultHandlerStub{registerErr: registerErr}
	err := registerSetpointResultCallback(handler, &counter, nil)
	assert.ErrorIs(s.T(), err, registerErr)
}

// helpers

func (s *RoomTemperatureSuite) addCompleteRoomAirSetpointState() {
	s.addHvacData()

	hvacFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeHvac, model.RoleTypeServer)
	relations := &model.HvacSystemFunctionSetpointRelationListDataType{
		HvacSystemFunctionSetpointRelationData: []model.HvacSystemFunctionSetpointRelationDataType{
			{
				SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)),
				OperationModeId:  util.Ptr(model.HvacOperationModeIdType(1)),
				SetpointId:       []model.SetpointIdType{1},
			},
			{
				SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)),
				OperationModeId:  util.Ptr(model.HvacOperationModeIdType(2)),
				SetpointId:       []model.SetpointIdType{1},
			},
		},
	}
	_, fErr := hvacFeature.UpdateData(true, model.FunctionTypeHvacSystemFunctionSetPointRelationListData, relations, nil, nil)
	assert.Nil(s.T(), fErr)

	setpointFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	descriptions := &model.SetpointDescriptionListDataType{SetpointDescriptionData: []model.SetpointDescriptionDataType{{
		SetpointId: util.Ptr(model.SetpointIdType(1)),
		ScopeType:  util.Ptr(model.ScopeTypeTypeRoomAirTemperature),
	}}}
	_, fErr = setpointFeature.UpdateData(true, model.FunctionTypeSetpointDescriptionListData, descriptions, nil, nil)
	assert.Nil(s.T(), fErr)

	s.updateSetpointState(
		model.NewScaledNumberType(21),
		model.NewScaledNumberType(5),
		model.NewScaledNumberType(30),
		model.NewScaledNumberType(0.5),
	)
}

func (s *RoomTemperatureSuite) updateSetpointState(
	value *model.ScaledNumberType,
	minimum *model.ScaledNumberType,
	maximum *model.ScaledNumberType,
	step *model.ScaledNumberType,
) {
	setpointFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	setpoints := &model.SetpointListDataType{SetpointData: []model.SetpointDataType{{
		SetpointId: util.Ptr(model.SetpointIdType(1)),
		Value:      value,
	}}}
	_, fErr := setpointFeature.UpdateData(true, model.FunctionTypeSetpointListData, setpoints, nil, nil)
	assert.Nil(s.T(), fErr)
	constraints := &model.SetpointConstraintsListDataType{SetpointConstraintsData: []model.SetpointConstraintsDataType{{
		SetpointId:       util.Ptr(model.SetpointIdType(1)),
		SetpointRangeMin: minimum,
		SetpointRangeMax: maximum,
		SetpointStepSize: step,
	}}}
	_, fErr = setpointFeature.UpdateData(true, model.FunctionTypeSetpointConstraintsListData, constraints, nil, nil)
	assert.Nil(s.T(), fErr)
}
