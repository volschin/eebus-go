package itpcm

import (
	"time"

	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemITPCMSuite) setNegotiationOptions(cycles int64) {
	descData := &model.DeviceConfigurationKeyValueDescriptionListDataType{
		DeviceConfigurationKeyValueDescriptionData: []model.DeviceConfigurationKeyValueDescriptionDataType{
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(1)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeIncentivesSimulationCyclesMax),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeInteger),
			},
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(2)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeIncentivesSimulationConcurrent),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeBoolean),
			},
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(3)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeIncentivesTimeoutIncentiveRequest),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeDuration),
			},
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(4)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeIncentivesWaitIncentiveWriteable),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeDuration),
			},
		},
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.heatPumpEntity, model.FeatureTypeTypeDeviceConfiguration, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	data := &model.DeviceConfigurationKeyValueListDataType{
		DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(1)),
				Value: &model.DeviceConfigurationKeyValueValueType{Integer: util.Ptr(cycles)},
			},
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(2)),
				Value: &model.DeviceConfigurationKeyValueValueType{Boolean: util.Ptr(true)},
			},
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(3)),
				Value: &model.DeviceConfigurationKeyValueValueType{Duration: model.NewDurationType(30 * time.Second)},
			},
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(4)),
				Value: &model.DeviceConfigurationKeyValueValueType{Duration: model.NewDurationType(2 * time.Hour)},
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeDeviceConfigurationKeyValueListData, data, nil, nil)
	assert.Nil(s.T(), fErr)
}

func (s *CemITPCMSuite) Test_NegotiationOptions() {
	_, err := s.sut.SimulationCyclesMax(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.SimulationCyclesMax(s.heatPumpEntity)
	assert.NotNil(s.T(), err)
	_, err = s.sut.SimulationConcurrent(s.heatPumpEntity)
	assert.NotNil(s.T(), err)
	_, err = s.sut.TimeoutIncentiveRequest(s.heatPumpEntity)
	assert.NotNil(s.T(), err)
	_, err = s.sut.WaitIncentiveWriteable(s.heatPumpEntity)
	assert.NotNil(s.T(), err)

	s.setNegotiationOptions(5)

	cycles, err := s.sut.SimulationCyclesMax(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), uint(5), cycles)

	concurrent, err := s.sut.SimulationConcurrent(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.True(s.T(), concurrent)

	timeout, err := s.sut.TimeoutIncentiveRequest(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 30*time.Second, timeout)

	wait, err := s.sut.WaitIncentiveWriteable(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 2*time.Hour, wait)

	// [ITPCM-031MAX_SIMUL_CYCLES] the value has to be non-negative
	s.setNegotiationOptions(-1)

	_, err = s.sut.SimulationCyclesMax(s.heatPumpEntity)
	assert.NotNil(s.T(), err)
}
