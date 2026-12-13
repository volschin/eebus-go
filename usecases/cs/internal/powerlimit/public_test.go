package powerlimit

import (
	"time"

	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *PowerLimitSuite) Test_Limit() {
	limit, err := s.sut.Limit()
	assert.Equal(s.T(), 0.0, limit.Value)
	assert.Nil(s.T(), err)

	newLimit := ucapi.LoadLimit{
		Duration:     time.Duration(time.Hour * 2),
		IsActive:     true,
		IsChangeable: true,
		Value:        16,
	}
	err = s.sut.SetLimit(newLimit)
	assert.Nil(s.T(), err)

	limit, err = s.sut.Limit()
	assert.Equal(s.T(), 16.0, limit.Value)
	assert.Nil(s.T(), err)
}

func (s *PowerLimitSuite) Test_LimitWithoutValue() {
	_, limitId, err := s.sut.loadControlServerAndLimitId()
	assert.Nil(s.T(), err)

	f := s.sut.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)

	// an inactive limit is not required to carry a value
	limitData := &model.LoadControlLimitListDataType{
		LoadControlLimitData: []model.LoadControlLimitDataType{
			{
				LimitId:           util.Ptr(limitId),
				IsLimitChangeable: util.Ptr(true),
				IsLimitActive:     util.Ptr(false),
			},
		},
	}

	fErr := f.UpdateData(model.FunctionTypeLoadControlLimitListData, limitData, nil, nil)
	assert.Nil(s.T(), fErr)

	limit, err := s.sut.Limit()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 0.0, limit.Value)
	assert.Equal(s.T(), true, limit.IsChangeable)
	assert.Equal(s.T(), false, limit.IsActive)

	// an active limit without value is not usable
	limitData.LoadControlLimitData[0].IsLimitActive = util.Ptr(true)

	fErr = f.UpdateData(model.FunctionTypeLoadControlLimitListData, limitData, nil, nil)
	assert.Nil(s.T(), fErr)

	limit, err = s.sut.Limit()
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, limit.Value)
	assert.Equal(s.T(), false, limit.IsChangeable)
	assert.Equal(s.T(), false, limit.IsActive)
}

func (s *PowerLimitSuite) Test_PendingLimits() {
	data := s.sut.PendingLimits()
	assert.Equal(s.T(), 0, len(data))

	msgCounter := model.MsgCounterType(500)

	msg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(msgCounter),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(s.sign() * 1000),
						TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Minute * 2),
					},
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(1)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(s.sign() * 1000),
						TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Minute * 2),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg)

	data = s.sut.PendingLimits()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyLimit(model.MsgCounterType(499), true, "")

	data = s.sut.PendingLimits()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyLimit(msgCounter, false, "leave me alone")

	data = s.sut.PendingLimits()
	assert.Equal(s.T(), 0, len(data))
}

func (s *PowerLimitSuite) Test_Failsafe() {
	limit, changeable, err := s.sut.FailsafeActivePowerLimit()
	assert.Equal(s.T(), 0.0, limit)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)

	err = s.sut.SetFailsafeActivePowerLimit(-10, false)
	assert.NotNil(s.T(), err)

	err = s.sut.SetFailsafeActivePowerLimit(10, false)
	assert.Nil(s.T(), err)

	limit, changeable, err = s.sut.FailsafeActivePowerLimit()
	assert.Equal(s.T(), 10.0, limit)
	assert.Equal(s.T(), false, changeable)
	assert.Nil(s.T(), err)

	// The actual tests of the functionality is located in the util package
	duration, changeable, err := s.sut.FailsafeDurationMinimum()
	assert.Equal(s.T(), 2*time.Hour, duration)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)

	err = s.sut.SetFailsafeDurationMinimum(time.Duration(time.Hour*1), true)
	assert.NotNil(s.T(), err)

	err = s.sut.SetFailsafeDurationMinimum(time.Duration(time.Hour*2), true)
	assert.Nil(s.T(), err)

	err = s.sut.SetFailsafeActivePowerLimit(10, true)
	assert.Nil(s.T(), err)

	limit, changeable, err = s.sut.FailsafeActivePowerLimit()
	assert.Equal(s.T(), 10.0, limit)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)

	duration, changeable, err = s.sut.FailsafeDurationMinimum()
	assert.Equal(s.T(), time.Duration(time.Hour*2), duration)
	assert.Equal(s.T(), true, changeable)
	assert.Nil(s.T(), err)

	// adding the other use case must not reset the shared failsafe duration minimum
	assert.Nil(s.T(), s.sut.SetFailsafeDurationMinimum(3*time.Hour, true))
	assert.Nil(s.T(), New(s.sut.LocalEntity, nil, s.otherCfg).AddFeatures())
	duration, _, err = s.sut.FailsafeDurationMinimum()
	assert.Equal(s.T(), 3*time.Hour, duration)
	assert.Nil(s.T(), err)
}

func (s *PowerLimitSuite) Test_Heartbeat() {
	assert.Nil(s.T(), s.sut.heartbeatEntity)

	value := s.sut.IsHeartbeatWithinDuration()
	assert.False(s.T(), value)

	s.sut.heartbeatEntity = s.monitoredEntity

	// the remote clock is behind, only the local receipt time counts
	data := &model.DeviceDiagnosisHeartbeatDataType{
		Timestamp:        model.NewAbsoluteOrRelativeTimeTypeFromTime(time.Now().Add(-3 * time.Minute)),
		HeartbeatCounter: util.Ptr(uint64(1)),
		HeartbeatTimeout: model.NewDurationType(time.Second * 120),
	}
	remoteDiagServer := s.monitoredEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	assert.NotNil(s.T(), remoteDiagServer)
	_, err := remoteDiagServer.UpdateData(true, model.FunctionTypeDeviceDiagnosisHeartbeatData, data, nil, nil)
	assert.Nil(s.T(), err)

	s.sut.HandleEvent(spineapi.EventPayload{
		Device:        s.monitoredEntity.Device(),
		Entity:        s.monitoredEntity,
		EventType:     spineapi.EventTypeDataChange,
		ChangeType:    spineapi.ElementChangeUpdate,
		Function:      model.FunctionTypeDeviceDiagnosisHeartbeatData,
		CmdClassifier: util.Ptr(model.CmdClassifierTypeNotify),
		Data:          data,
	})

	value = s.sut.IsHeartbeatWithinDuration()
	assert.True(s.T(), value)

	s.sut.heartbeatReceived = time.Now().Add(-121 * time.Second)
	value = s.sut.IsHeartbeatWithinDuration()
	assert.False(s.T(), value)

	s.sut.StopHeartbeat()
	s.sut.StartHeartbeat()
}

func (s *PowerLimitSuite) Test_NominalMax() {
	value, err := s.sut.NominalMax()
	assert.Equal(s.T(), 0.0, value)
	assert.NotNil(s.T(), err)

	err = s.sut.SetNominalMax(10)
	assert.Nil(s.T(), err)

	value, err = s.sut.NominalMax()
	assert.Equal(s.T(), 10.0, value)
	assert.Nil(s.T(), err)
}

// the characteristic links to the MPC ids, which need not be 0
func (s *PowerLimitSuite) Test_NominalMax_NonZeroIds() {
	ecFeature := s.sut.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	ecFeature.SetData(model.FunctionTypeElectricalConnectionCharacteristicListData, &model.ElectricalConnectionCharacteristicListDataType{
		ElectricalConnectionCharacteristicData: []model.ElectricalConnectionCharacteristicDataType{
			{
				ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(1)),
				ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(2)),
				CharacteristicId:       util.Ptr(model.ElectricalConnectionCharacteristicIdType(0)),
				CharacteristicContext:  util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
				CharacteristicType:     util.Ptr(s.sut.characteristicType()),
			},
		},
	})

	err := s.sut.SetNominalMax(10)
	assert.Nil(s.T(), err)

	value, err := s.sut.NominalMax()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 10.0, value)
}

func (s *PowerLimitSuite) Test_PendingDeviceConfigurations() {
	data := s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 0, len(data))

	msgCounter := model.MsgCounterType(500)

	msg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(msgCounter),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
						Value: &model.DeviceConfigurationKeyValueValueType{
							ScaledNumber: model.NewScaledNumberType(1000),
						},
						IsValueChangeable: util.Ptr(true),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.deviceConfigurationWriteCB(msg)

	data = s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyDeviceConfiguration(model.MsgCounterType(499), true, "")

	data = s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 1, len(data))

	s.sut.ApproveOrDenyDeviceConfiguration(msgCounter, false, "leave me alone")

	data = s.sut.PendingDeviceConfigurations()
	assert.Equal(s.T(), 0, len(data))
}
