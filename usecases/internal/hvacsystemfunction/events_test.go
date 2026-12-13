package hvacsystemfunction

import (
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *SystemFunctionSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.remoteEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeRemove
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeUpdate
	payload.Data = util.Ptr(model.HvacSystemFunctionDescriptionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.HvacSystemFunctionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.NodeManagementUseCaseDataType{})
	s.sut.HandleEvent(payload)
}

func (s *SystemFunctionSuite) Test_operationModeRelationDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.remoteEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       util.Ptr(model.HvacSystemFunctionOperationModeRelationListDataType{}),
	}

	// the relations may complete the operation modes after the system function data
	s.sut.HandleEvent(payload)
	assert.True(s.T(), s.eventCalled)
}

func (s *SystemFunctionSuite) Test_Failures() {
	s.sut.entityConnected(s.mockRemoteEntity)

	s.sut.hvacSystemFunctionDescriptionDataUpdate(s.mockRemoteEntity)
}

func (s *SystemFunctionSuite) Test_hvacSystemFunctionDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Entity: s.remoteEntity,
	}
	s.sut.hvacSystemFunctionDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = util.Ptr(model.HvacSystemFunctionListDataType{})
	s.sut.hvacSystemFunctionDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	s.addHvacData()

	// data of another system function on the same entity is ignored
	payload.Data = util.Ptr(model.HvacSystemFunctionListDataType{
		HvacSystemFunctionData: []model.HvacSystemFunctionDataType{
			{SystemFunctionId: util.Ptr(model.HvacSystemFunctionIdType(2))},
		},
	})
	s.sut.hvacSystemFunctionDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = util.Ptr(model.HvacSystemFunctionListDataType{
		HvacSystemFunctionData: []model.HvacSystemFunctionDataType{
			{
				SystemFunctionId:       util.Ptr(model.HvacSystemFunctionIdType(1)),
				CurrentOperationModeId: util.Ptr(model.HvacOperationModeIdType(1)),
			},
		},
	})
	s.sut.hvacSystemFunctionDataUpdate(payload)
	assert.True(s.T(), s.eventCalled)
}
