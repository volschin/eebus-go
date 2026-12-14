package roomtemperature

import (
	"encoding/json"
	"math"
	"time"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (s *RoomTemperatureSuite) Test_Setpoints() {
	data, err := s.sut.Setpoints(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), data)

	data, err = s.sut.Setpoints(s.hvacRoomEntity)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), data)

	s.addHvacData()

	data, err = s.sut.Setpoints(s.hvacRoomEntity)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), data)

	s.addSetpointData()

	data, err = s.sut.Setpoints(s.hvacRoomEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 2, len(data))
	assert.Equal(s.T(), uint(1), data[0].Id)
	assert.Equal(s.T(), 21.0, data[0].Value)
	assert.True(s.T(), data[0].IsChangeable)
	assert.True(s.T(), data[1].IsActive)
}

func (s *RoomTemperatureSuite) Test_SetpointConstraints() {
	data, err := s.sut.SetpointConstraints(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), data)

	data, err = s.sut.SetpointConstraints(s.hvacRoomEntity)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), data)

	s.addHvacData()
	s.addSetpointData()

	data, err = s.sut.SetpointConstraints(s.hvacRoomEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 1, len(data))
	assert.Equal(s.T(), uint(1), data[0].Id)
	assert.Equal(s.T(), 16.0, data[0].MinValue)
	assert.Equal(s.T(), 25.0, data[0].MaxValue)
	assert.Equal(s.T(), 0.5, data[0].StepSize)
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint() {
	_, err := s.sut.WriteSetpoint(s.mockRemoteEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.NotNil(s.T(), err)

	// the setpoints of the auto mode cannot be written
	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeAuto, 19, nil)
	assert.NotNil(s.T(), err)

	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.NotNil(s.T(), err)

	s.addHvacData()

	// A mode relation alone does not tell us whether the setpoint is changeable.
	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Empty(s.T(), s.sentMessages)
	s.addSetpointData()

	// the off mode has no setpoint in the test data
	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeOff, 19, nil)
	assert.NotNil(s.T(), err)

	// a setpoint marked not changeable cannot be written
	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeOn, 22, nil)
	assert.NotNil(s.T(), err)

	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.Nil(s.T(), err)
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint_OutOfRange() {
	s.addHvacData()
	s.addSetpointData()

	// the eco setpoint is constrained to 16..25 degC
	_, err := s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 26, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 15, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 25, nil)
	assert.Nil(s.T(), err)
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint_AmbiguousSystemFunction() {
	s.addHvacData()
	s.addSetpointData()

	// two system functions make the id ambiguous, so the write must fail
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeHvac, model.RoleTypeServer)
	descData := &model.HvacSystemFunctionDescriptionListDataType{
		HvacSystemFunctionDescriptionData: []model.HvacSystemFunctionDescriptionDataType{
			{
				SystemFunctionId:   util.Ptr(model.HvacSystemFunctionIdType(1)),
				SystemFunctionType: util.Ptr(s.systemFunction),
			},
			{
				SystemFunctionId:   util.Ptr(model.HvacSystemFunctionIdType(2)),
				SystemFunctionType: util.Ptr(s.systemFunction),
			},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeHvacSystemFunctionDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err := s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.NotNil(s.T(), err)
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint_WriteNotAdvertised() {
	s.addHvacData()
	s.addSetpointData()

	// re-advertise the setpoint list as read-only
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	rFeature.SetOperations([]model.FunctionPropertyType{
		{
			Function:           util.Ptr(model.FunctionTypeSetpointListData),
			PossibleOperations: &model.PossibleOperationsType{Read: &model.PossibleOperationsReadType{}},
		},
	})

	// the write must be rejected when the remote does not advertise Write()
	_, err := s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.ErrorIs(s.T(), err, api.ErrOperationOnFunctionNotSupported)
}

func (s *RoomTemperatureSuite) Test_Fahrenheit() {
	s.addHvacData()
	s.addSetpointDescriptions(model.UnitOfMeasurementTypedegF)

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	spData := &model.SetpointListDataType{
		SetpointData: []model.SetpointDataType{
			{SetpointId: util.Ptr(model.SetpointIdType(1)), Value: model.NewScaledNumberType(68)},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeSetpointListData, spData, nil, nil)
	assert.Nil(s.T(), fErr)
	constraintsData := &model.SetpointConstraintsListDataType{
		SetpointConstraintsData: []model.SetpointConstraintsDataType{
			{
				SetpointId:       util.Ptr(model.SetpointIdType(1)),
				SetpointRangeMin: model.NewScaledNumberType(50),
				SetpointRangeMax: model.NewScaledNumberType(86),
				SetpointStepSize: model.NewScaledNumberType(9),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeSetpointConstraintsListData, constraintsData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.Setpoints(s.hvacRoomEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 20.0, data[0].Value)

	constraints, err := s.sut.SetpointConstraints(s.hvacRoomEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 10.0, constraints[0].MinValue)
	assert.Equal(s.T(), 30.0, constraints[0].MaxValue)
	assert.Equal(s.T(), 5.0, constraints[0].StepSize)

	// the full-list write updates the cache, so the written value can be checked there
	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 25, nil)
	assert.Nil(s.T(), err)
	written := rFeature.DataCopy(model.FunctionTypeSetpointListData).(*model.SetpointListDataType)
	assert.Equal(s.T(), 77.0, written.SetpointData[0].Value.GetValue())
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint_SharedModeType() {
	s.addHvacData()
	s.addSetpointData()

	// a second eco mode not related to this system function must not hide its own
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeHvac, model.RoleTypeServer)
	modeData := &model.HvacOperationModeDescriptionListDataType{
		HvacOperationModeDescriptionData: []model.HvacOperationModeDescriptionDataType{
			{
				OperationModeId:   util.Ptr(model.HvacOperationModeIdType(9)),
				OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeEco),
			},
			{
				OperationModeId:   util.Ptr(model.HvacOperationModeIdType(1)),
				OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeEco),
			},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeHvacOperationModeDescriptionListData, modeData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err := s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.Nil(s.T(), err)
}

func (s *RoomTemperatureSuite) Test_Setpoints_SharedSetpoint() {
	s.addHvacData()
	s.addSetpointData()

	// a setpoint used by two operation modes is listed once
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeHvac, model.RoleTypeServer)
	relationData := &model.HvacSystemFunctionSetpointRelationListDataType{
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
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeHvacSystemFunctionSetPointRelationListData, relationData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.Setpoints(s.hvacRoomEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 1, len(data))
	assert.Equal(s.T(), []ucapi.HvacOperationModeType{ucapi.HvacOperationModeTypeEco, ucapi.HvacOperationModeTypeOn}, data[0].OperationModes)
}

func (s *RoomTemperatureSuite) Test_WriteSetpointForId_AutoOnly() {
	_, err := s.sut.WriteSetpointForId(s.mockRemoteEntity, 1, 19, nil)
	assert.NotNil(s.T(), err)

	s.addHvacData()
	s.addSetpointData()

	// a room with auto and off, where setpoint 1 is only used by auto
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeHvac, model.RoleTypeServer)
	modeData := &model.HvacOperationModeDescriptionListDataType{
		HvacOperationModeDescriptionData: []model.HvacOperationModeDescriptionDataType{
			{
				OperationModeId:   util.Ptr(model.HvacOperationModeIdType(3)),
				OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeOff),
			},
			{
				OperationModeId:   util.Ptr(model.HvacOperationModeIdType(4)),
				OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeAuto),
			},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeHvacOperationModeDescriptionListData, modeData, nil, nil)
	assert.Nil(s.T(), fErr)

	relationData := &model.HvacSystemFunctionSetpointRelationListDataType{
		HvacSystemFunctionSetpointRelationData: []model.HvacSystemFunctionSetpointRelationDataType{
			{
				SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)),
				OperationModeId:  util.Ptr(model.HvacOperationModeIdType(4)),
				SetpointId:       []model.SetpointIdType{1},
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeHvacSystemFunctionSetPointRelationListData, relationData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err = s.sut.WriteSetpointForId(s.hvacRoomEntity, 1, 19, nil)
	assert.Nil(s.T(), err)

	// setpoint 2 is not related to the system function
	_, err = s.sut.WriteSetpointForId(s.hvacRoomEntity, 2, 19, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint_MultipleRelatedModes() {
	s.addHvacData()
	s.addSetpointData()
	hvac := s.hvacRoomEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeHvac, model.RoleTypeServer)
	modes := &model.HvacOperationModeDescriptionListDataType{
		HvacOperationModeDescriptionData: []model.HvacOperationModeDescriptionDataType{
			{OperationModeId: util.Ptr(model.HvacOperationModeIdType(1)), OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeEco)},
			{OperationModeId: util.Ptr(model.HvacOperationModeIdType(2)), OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeEco)},
		},
	}
	_, fErr := hvac.UpdateData(true, model.FunctionTypeHvacOperationModeDescriptionListData, modes, nil, nil)
	require.Nil(s.T(), fErr)
	_, err := s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Empty(s.T(), s.sentMessages)

	// Several modes may still identify the same setpoint.
	relations := &model.HvacSystemFunctionSetpointRelationListDataType{
		HvacSystemFunctionSetpointRelationData: []model.HvacSystemFunctionSetpointRelationDataType{
			{SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)), OperationModeId: util.Ptr(model.HvacOperationModeIdType(1)), SetpointId: []model.SetpointIdType{1}},
			{SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)), OperationModeId: util.Ptr(model.HvacOperationModeIdType(2)), SetpointId: []model.SetpointIdType{1}},
		},
	}
	_, fErr = hvac.UpdateData(true, model.FunctionTypeHvacSystemFunctionSetPointRelationListData, relations, nil, nil)
	require.Nil(s.T(), fErr)
	_, err = s.sut.WriteSetpoint(s.hvacRoomEntity, ucapi.HvacOperationModeTypeEco, 19, nil)
	assert.NoError(s.T(), err)
}

func (s *RoomTemperatureSuite) Test_WriteSetpointForId_InvalidData() {
	s.addHvacData()
	s.addSetpointData()
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := s.sut.WriteSetpointForId(s.hvacRoomEntity, 1, value, nil)
		assert.ErrorIs(s.T(), err, api.ErrDataInvalid)
	}

	remote := s.hvacRoomEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	entry := model.SetpointDataType{SetpointId: util.Ptr(model.SetpointIdType(1)), Value: model.NewScaledNumberType(20)}
	_, fErr := remote.UpdateData(true, model.FunctionTypeSetpointListData, &model.SetpointListDataType{SetpointData: []model.SetpointDataType{entry, entry}}, nil, nil)
	require.Nil(s.T(), fErr)
	_, err := s.sut.WriteSetpointForId(s.hvacRoomEntity, 1, 19, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Empty(s.T(), s.sentMessages)
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint_IncompleteRange() {
	s.addHvacData()
	s.addSetpointData()
	remote := s.hvacRoomEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	constraints := &model.SetpointConstraintsListDataType{
		SetpointConstraintsData: []model.SetpointConstraintsDataType{{
			SetpointId: util.Ptr(model.SetpointIdType(1)), SetpointRangeMin: model.NewScaledNumberType(5),
		}},
	}
	_, fErr := remote.UpdateData(true, model.FunctionTypeSetpointConstraintsListData, constraints, nil, nil)
	require.Nil(s.T(), fErr)
	_, err := s.sut.WriteSetpointForId(s.hvacRoomEntity, 1, 19, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Empty(s.T(), s.sentMessages)
}

func (s *RoomTemperatureSuite) Test_WriteSetpoint_Result() {
	s.addHvacData()
	s.addSetpointData()
	local := s.sut.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient)
	remote := s.hvacRoomEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeSetpoint, model.RoleTypeServer)
	for _, code := range []model.ErrorNumberType{model.ErrorNumberTypeCommandRejected, model.ErrorNumberTypeNoError} {
		s.sentMessages = nil
		done := make(chan model.MsgCounterType, 1)
		counter, err := s.sut.WriteSetpointForId(s.hvacRoomEntity, 1, 19, func(result model.ResultDataType, ref model.MsgCounterType) {
			assert.Equal(s.T(), code, *result.ErrorNumber)
			if code == model.ErrorNumberTypeCommandRejected {
				setpoints, err := s.sut.Setpoints(s.hvacRoomEntity)
				if assert.NoError(s.T(), err) && assert.Len(s.T(), setpoints, 2) {
					assert.Equal(s.T(), 21.0, setpoints[0].Value)
				}
			}
			done <- ref
		})
		require.NoError(s.T(), err)
		require.Len(s.T(), s.sentMessages, 1)
		var write model.Datagram
		require.NoError(s.T(), json.Unmarshal(s.sentMessages[0], &write))
		list := write.Datagram.Payload.Cmd[0].SetpointListData.SetpointData
		require.Len(s.T(), list, 2)
		assert.Equal(s.T(), 19.0, list[0].Value.GetValue())
		assert.Equal(s.T(), 23.0, list[1].Value.GetValue())

		require.Nil(s.T(), local.HandleMessage(&spineapi.Message{
			RequestHeader: &model.HeaderType{MsgCounter: util.Ptr(model.MsgCounterType(100)), MsgCounterReference: counter},
			CmdClassifier: model.CmdClassifierTypeResult,
			Cmd:           model.CmdType{ResultData: &model.ResultDataType{ErrorNumber: &code}},
			FeatureRemote: remote, EntityRemote: s.hvacRoomEntity, DeviceRemote: s.remoteDevice,
		}))
		select {
		case ref := <-done:
			assert.Equal(s.T(), *counter, ref)
		case <-time.After(time.Second):
			s.T().Fatal("missing result callback")
		}
		if code == model.ErrorNumberTypeNoError {
			require.Len(s.T(), s.sentMessages, 2)
			var read model.Datagram
			require.NoError(s.T(), json.Unmarshal(s.sentMessages[1], &read))
			assert.NotNil(s.T(), read.Datagram.Payload.Cmd[0].SetpointListData)
			assert.Equal(s.T(), model.CmdClassifierTypeRead, *read.Datagram.Header.CmdClassifier)
		} else {
			assert.Len(s.T(), s.sentMessages, 1)
		}
	}
}

// helpers

func (s *RoomTemperatureSuite) addHvacData() {
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeHvac, model.RoleTypeServer)

	descData := &model.HvacSystemFunctionDescriptionListDataType{
		HvacSystemFunctionDescriptionData: []model.HvacSystemFunctionDescriptionDataType{
			{
				SystemFunctionId:   util.Ptr(model.HvacSystemFunctionIdType(1)),
				SystemFunctionType: util.Ptr(s.systemFunction),
			},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeHvacSystemFunctionDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	modeData := &model.HvacOperationModeDescriptionListDataType{
		HvacOperationModeDescriptionData: []model.HvacOperationModeDescriptionDataType{
			{
				OperationModeId:   util.Ptr(model.HvacOperationModeIdType(1)),
				OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeEco),
			},
			{
				OperationModeId:   util.Ptr(model.HvacOperationModeIdType(2)),
				OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeOn),
			},
			{
				OperationModeId:   util.Ptr(model.HvacOperationModeIdType(3)),
				OperationModeType: util.Ptr(model.HvacOperationModeTypeTypeOff),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeHvacOperationModeDescriptionListData, modeData, nil, nil)
	assert.Nil(s.T(), fErr)

	relationData := &model.HvacSystemFunctionSetpointRelationListDataType{
		HvacSystemFunctionSetpointRelationData: []model.HvacSystemFunctionSetpointRelationDataType{
			{
				SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)),
				OperationModeId:  util.Ptr(model.HvacOperationModeIdType(1)),
				SetpointId:       []model.SetpointIdType{1},
			},
			{
				SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(1)),
				OperationModeId:  util.Ptr(model.HvacOperationModeIdType(2)),
				SetpointId:       []model.SetpointIdType{2},
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeHvacSystemFunctionSetPointRelationListData, relationData, nil, nil)
	assert.Nil(s.T(), fErr)

	s.addSetpointDescriptions(model.UnitOfMeasurementTypedegC)
}

func (s *RoomTemperatureSuite) addSetpointDescriptions(unit model.UnitOfMeasurementType) {
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)

	descData := &model.SetpointDescriptionListDataType{
		SetpointDescriptionData: []model.SetpointDescriptionDataType{
			{
				SetpointId:    util.Ptr(model.SetpointIdType(1)),
				MeasurementId: util.Ptr(model.MeasurementIdType(1)),
				SetpointType:  util.Ptr(model.SetpointTypeTypeValueAbsolute),
				Unit:          util.Ptr(unit),
				ScopeType:     util.Ptr(s.scopeType),
			},
			{
				SetpointId:    util.Ptr(model.SetpointIdType(2)),
				MeasurementId: util.Ptr(model.MeasurementIdType(1)),
				SetpointType:  util.Ptr(model.SetpointTypeTypeValueAbsolute),
				Unit:          util.Ptr(unit),
				ScopeType:     util.Ptr(s.scopeType),
			},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeSetpointDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)
}

func (s *RoomTemperatureSuite) addSetpointData() {
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.hvacRoomEntity, model.FeatureTypeTypeSetpoint, model.RoleTypeServer)

	spData := &model.SetpointListDataType{
		SetpointData: []model.SetpointDataType{
			{
				SetpointId:           util.Ptr(model.SetpointIdType(1)),
				Value:                model.NewScaledNumberType(21),
				ValueMin:             model.NewScaledNumberType(16),
				ValueMax:             model.NewScaledNumberType(25),
				IsSetpointChangeable: util.Ptr(true),
			},
			{
				SetpointId:           util.Ptr(model.SetpointIdType(2)),
				Value:                model.NewScaledNumberType(23),
				IsSetpointActive:     util.Ptr(true),
				IsSetpointChangeable: util.Ptr(false),
			},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeSetpointListData, spData, nil, nil)
	assert.Nil(s.T(), fErr)

	constraintsData := &model.SetpointConstraintsListDataType{
		SetpointConstraintsData: []model.SetpointConstraintsDataType{
			{
				SetpointId:       util.Ptr(model.SetpointIdType(1)),
				SetpointRangeMin: model.NewScaledNumberType(16),
				SetpointRangeMax: model.NewScaledNumberType(25),
				SetpointStepSize: model.NewScaledNumberType(0.5),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeSetpointConstraintsListData, constraintsData, nil, nil)
	assert.Nil(s.T(), fErr)
}
