package cob

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemCOBSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.inverterEntity
	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeUpdate
	for _, data := range []any{
		util.Ptr(model.SetpointDescriptionListDataType{}),
		util.Ptr(model.SetpointListDataType{}),
		util.Ptr(model.SetpointConstraintsListDataType{}),
		util.Ptr(model.DeviceConfigurationKeyValueDescriptionListDataType{}),
		util.Ptr(model.DeviceConfigurationKeyValueListDataType{}),
		util.Ptr(model.NodeManagementUseCaseDataType{}),
	} {
		payload.Data = data
		s.sut.HandleEvent(payload)
	}
	assert.Empty(s.T(), s.events)

	payload.Data = util.Ptr(model.DeviceDiagnosisHeartbeatDataType{})
	payload.Function = model.FunctionTypeDeviceDiagnosisHeartbeatData
	payload.CmdClassifier = util.Ptr(model.CmdClassifierTypeNotify)
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateHeartbeat}, s.events)
}

func (s *CemCOBSuite) Test_Failures() {
	s.sut.connected(s.mockRemoteEntity)
	s.sut.setpointDescriptionDataUpdate(s.mockRemoteEntity)
	s.sut.configurationDescriptionDataUpdate(s.mockRemoteEntity)
}

func (s *CemCOBSuite) Test_setpointDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.inverterEntity,
		Data: &model.SetpointListDataType{
			SetpointData: []model.SetpointDataType{{SetpointId: util.Ptr(model.SetpointIdType(1))}},
		},
	}
	s.sut.setpointDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	s.addSetpoints(true)

	s.sut.setpointDataUpdate(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdatePowerSetpoint}, s.events)

	// unrelated setpoint
	s.events = nil
	payload.Data = &model.SetpointListDataType{
		SetpointData: []model.SetpointDataType{{SetpointId: util.Ptr(model.SetpointIdType(7))}},
	}
	s.sut.setpointDataUpdate(payload)
	assert.Empty(s.T(), s.events)
}

func (s *CemCOBSuite) Test_setpointConstraintsDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.inverterEntity,
		Data: &model.SetpointConstraintsListDataType{
			SetpointConstraintsData: []model.SetpointConstraintsDataType{{SetpointId: util.Ptr(model.SetpointIdType(1))}},
		},
	}
	s.sut.setpointConstraintsDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	s.addSetpoints(true)

	s.sut.setpointConstraintsDataUpdate(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdatePowerSetpointConstraints}, s.events)
}

func (s *CemCOBSuite) Test_configurationDataUpdate() {
	keyValue := func(id model.DeviceConfigurationKeyIdType) *model.DeviceConfigurationKeyValueListDataType {
		return &model.DeviceConfigurationKeyValueListDataType{
			DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
				{KeyId: util.Ptr(id), Value: &model.DeviceConfigurationKeyValueValueType{}},
			},
		}
	}
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.inverterEntity,
		Data:   keyValue(1),
	}
	s.sut.configurationDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	s.addConfiguration(true)

	for id, event := range map[model.DeviceConfigurationKeyIdType]api.EventType{
		1: DataUpdatePowerConfiguration,
		2: DataUpdatePowerConfiguration,
		3: DataUpdatePowerConfiguration,
		4: DataUpdateActiveControlMode,
		5: DataUpdateFailsafeDurationMinimum,
	} {
		s.events = nil
		payload.Data = keyValue(id)
		s.sut.configurationDataUpdate(payload)
		assert.Equal(s.T(), []api.EventType{event}, s.events)
	}
}
