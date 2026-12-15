package itpcm

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemITPCMSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.heatPumpEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeUpdate
	for _, data := range []any{
		util.Ptr(model.DeviceConfigurationKeyValueDescriptionListDataType{}),
		util.Ptr(model.DeviceConfigurationKeyValueListDataType{}),
		util.Ptr(model.IncentiveTableDescriptionDataType{}),
		util.Ptr(model.IncentiveTableConstraintsDataType{}),
		util.Ptr(model.IncentiveTableDataType{}),
		util.Ptr(model.TimeSeriesDescriptionListDataType{}),
		util.Ptr(model.TimeSeriesListDataType{}),
		util.Ptr(model.NodeManagementUseCaseDataType{}),
	} {
		payload.Data = data
		s.sut.HandleEvent(payload)
	}
}

func (s *CemITPCMSuite) Test_Events_NegotiationOptions() {
	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.heatPumpEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       util.Ptr(model.DeviceConfigurationKeyValueListDataType{}),
	}
	s.sut.HandleEvent(payload)
	assert.Empty(s.T(), s.events)

	s.setNegotiationOptions(3)
	payload.Data = &model.DeviceConfigurationKeyValueListDataType{
		DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(3)),
				Value: &model.DeviceConfigurationKeyValueValueType{Duration: model.NewDurationType(time.Minute)},
			},
		},
	}
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateNegotiationOptions}, s.events)
}

func (s *CemITPCMSuite) Test_Events_IncentiveTableRequested() {
	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.heatPumpEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       util.Ptr(model.IncentiveTableDescriptionDataType{}),
	}

	// Scenario 4: writeable without request
	s.setTariffDescriptions(true, false, false)
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateIncentiveTable}, s.events)

	// Scenario 2 & 3
	s.events = nil
	s.setTariffDescriptions(true, true, true)
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateIncentiveTable, DataRequestedCommittedIncentiveTable, DataRequestedPreliminaryIncentiveTable}, s.events)

	// a pending write suppresses the request until its result arrived
	s.events = nil
	s.sut.pending.Store(pendingKey{entity: s.heatPumpEntity, scope: model.ScopeTypeTypeSimpleCommittedIncentiveTable}, time.Now().Add(time.Minute))
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateIncentiveTable, DataRequestedPreliminaryIncentiveTable}, s.events)
}

func (s *CemITPCMSuite) Test_Events_PowerPlan() {
	descData := &model.TimeSeriesDescriptionListDataType{
		TimeSeriesDescriptionData: []model.TimeSeriesDescriptionDataType{
			{
				TimeSeriesId: util.Ptr(model.TimeSeriesIdType(1)),
				ScopeType:    util.Ptr(model.ScopeTypeTypeCommittedPowerPlan),
			},
			{
				TimeSeriesId: util.Ptr(model.TimeSeriesIdType(2)),
				ScopeType:    util.Ptr(model.ScopeTypeTypePreliminaryPowerPlan),
			},
		},
	}
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.heatPumpEntity, model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeTimeSeriesDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.heatPumpEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data: &model.TimeSeriesListDataType{
			TimeSeriesData: []model.TimeSeriesDataType{{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(2))}},
		},
	}
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdatePreliminaryPowerPlan}, s.events)

	s.events = nil
	payload.Data = &model.TimeSeriesListDataType{
		TimeSeriesData: []model.TimeSeriesDataType{{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(1))}},
	}
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateCommittedPowerPlan}, s.events)
}

func (s *CemITPCMSuite) Test_Failures() {
	s.sut.connected(s.mockRemoteEntity)
	s.sut.configurationDescriptionDataUpdate(s.mockRemoteEntity)
	s.sut.timeSeriesDescriptionDataUpdate(s.mockRemoteEntity)

	payload := spineapi.EventPayload{Entity: s.mockRemoteEntity}
	s.sut.configurationDataUpdate(payload)
	s.sut.incentiveTableDescriptionDataUpdate(payload)
	assert.False(s.T(), s.sut.timeSeriesInPayload(payload, model.ScopeTypeTypeCommittedPowerPlan))
}

// A device disconnect arrives with no entity, which is the main case: the keys
// of every entity of that device are dropped before the entity type check.
func (s *CemITPCMSuite) Test_Events_PendingClearedOnDeviceDisconnect() {
	key := pendingKey{entity: s.heatPumpEntity, scope: model.ScopeTypeTypeSimplePreliminaryIncentiveTable}
	s.sut.pending.Store(key, time.Now().Add(time.Minute))

	s.sut.HandleEvent(spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		EventType:  spineapi.EventTypeDeviceChange,
		ChangeType: spineapi.ElementChangeRemove,
	})

	_, still := s.sut.pending.Load(key)
	assert.False(s.T(), still, "a disconnect must drop the keys of the device")
}

// A removed entity never answers its pending write, so its key is dropped when
// the removal arrives; otherwise the key stays for the life of the use case and
// hides the requests of the entity that connects in its place.
func (s *CemITPCMSuite) Test_Events_PendingClearedOnEntityRemoval() {
	key := pendingKey{entity: s.heatPumpEntity, scope: model.ScopeTypeTypeSimplePreliminaryIncentiveTable}
	s.sut.pending.Store(key, time.Now().Add(time.Minute))

	s.sut.HandleEvent(spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.heatPumpEntity,
		EventType:  spineapi.EventTypeEntityChange,
		ChangeType: spineapi.ElementChangeRemove,
	})

	assert.False(s.T(), s.sut.isPending(s.heatPumpEntity, model.ScopeTypeTypeSimplePreliminaryIncentiveTable))
}
