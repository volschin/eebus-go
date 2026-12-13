package evcs

import (
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemEVCSSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.evseEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeUpdate
	payload.Data = util.Ptr(model.BillDescriptionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.NodeManagementUseCaseDataType{})
	s.sut.HandleEvent(payload)

	assert.False(s.T(), s.eventCalled)
}

func (s *CemEVCSSuite) Test_Failures() {
	s.sut.evseConnected(s.mockRemoteEntity)

	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.evseBillDescriptionDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)
}

func (s *CemEVCSSuite) Test_evseConnected() {
	s.sut.evseConnected(s.evseEntity)

	// subscription, binding and the description read
	assert.Len(s.T(), s.sentMessages, 3)
	assert.Contains(s.T(), string(s.sentMessages[2]), `"billDescriptionListData"`)
}

func (s *CemEVCSSuite) Test_evseBillDescriptionDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.evseEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       util.Ptr(model.BillDescriptionListDataType{}),
	}

	// no charging summary bill
	s.sut.HandleEvent(payload)
	assert.False(s.T(), s.eventCalled)
	assert.Len(s.T(), s.sentMessages, 0)

	descData := &model.BillDescriptionListDataType{
		BillDescriptionData: []model.BillDescriptionDataType{
			{
				BillId:            util.Ptr(model.BillIdType(1)),
				BillWriteable:     util.Ptr(true),
				UpdateRequired:    util.Ptr(false),
				SupportedBillType: []model.BillTypeType{model.BillTypeTypeChargingSummary},
			},
		},
	}
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.evseEntity, model.FeatureTypeTypeBill, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeBillDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	// constraints and data are requested for the bill id, no update required yet
	s.sut.HandleEvent(payload)
	assert.False(s.T(), s.eventCalled)
	assert.Len(s.T(), s.sentMessages, 2)
	assert.Contains(s.T(), string(s.sentMessages[0]), `"billConstraintsListDataSelectors":{"billId":1}`)
	assert.Contains(s.T(), string(s.sentMessages[1]), `"billListDataSelectors":{"billId":1}`)

	descData.BillDescriptionData[0].UpdateRequired = util.Ptr(true)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeBillDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	s.sut.HandleEvent(payload)
	assert.True(s.T(), s.eventCalled)
}
