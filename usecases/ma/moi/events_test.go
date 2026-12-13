package moi

import (
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMOISuite) updateData(featureType model.FeatureTypeType, function model.FunctionType, data any) {
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.inverterEntity, featureType, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, function, data, nil, nil)
	assert.Nil(s.T(), fErr)
}

func (s *MaMOISuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.inverterEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeUpdate
	for _, data := range []any{
		util.Ptr(model.DeviceConfigurationKeyValueDescriptionListDataType{}),
		util.Ptr(model.DeviceConfigurationKeyValueListDataType{}),
		util.Ptr(model.MeasurementDescriptionListDataType{}),
		util.Ptr(model.MeasurementListDataType{}),
		util.Ptr(model.MeasurementSeriesListDataType{}),
		util.Ptr(model.NodeManagementUseCaseDataType{}),
	} {
		payload.Data = data
		s.sut.HandleEvent(payload)
	}
	assert.False(s.T(), s.eventCalled)

	for _, data := range []any{
		util.Ptr(model.DeviceClassificationManufacturerDataType{}),
		util.Ptr(model.DeviceDiagnosisStateDataType{}),
		util.Ptr(model.StateInformationListDataType{}),
		util.Ptr(model.ElectricalConnectionCharacteristicListDataType{}),
	} {
		s.eventCalled = false
		payload.Data = data
		s.sut.HandleEvent(payload)
		assert.True(s.T(), s.eventCalled)
	}
}

func (s *MaMOISuite) Test_Failures() {
	s.sut.inverterConnected(s.mockRemoteEntity)

	s.sut.configurationDescriptionDataUpdate(s.mockRemoteEntity)

	s.sut.measurementDescriptionDataUpdate(s.mockRemoteEntity)
}

func (s *MaMOISuite) Test_configurationDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.inverterEntity,
	}
	s.sut.configurationDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	s.updateData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData,
		&model.DeviceConfigurationKeyValueDescriptionListDataType{
			DeviceConfigurationKeyValueDescriptionData: []model.DeviceConfigurationKeyValueDescriptionDataType{
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(0)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeGridConnectionStatus),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeString),
				},
			},
		})

	s.sut.configurationDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = &model.DeviceConfigurationKeyValueListDataType{
		DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
				Value: &model.DeviceConfigurationKeyValueValueType{
					String: util.Ptr(model.DeviceConfigurationKeyValueStringType("connected")),
				},
			},
		},
	}

	s.sut.configurationDataUpdate(payload)
	assert.True(s.T(), s.eventCalled)
}

func (s *MaMOISuite) Test_measurementDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.inverterEntity,
	}
	s.sut.measurementDataUpdate(payload, measurementEvents)
	assert.False(s.T(), s.eventCalled)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData,
		&model.MeasurementDescriptionListDataType{
			MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
				{
					MeasurementId: util.Ptr(model.MeasurementIdType(0)),
					ScopeType:     util.Ptr(model.ScopeTypeTypeACYieldDay),
				},
			},
		})

	s.sut.measurementDataUpdate(payload, measurementEvents)
	assert.False(s.T(), s.eventCalled)

	payload.Data = &model.MeasurementSeriesListDataType{
		MeasurementSeriesData: []model.MeasurementSeriesDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(10),
			},
		},
	}

	s.sut.measurementDataUpdate(payload, measurementSeriesEvents)
	assert.True(s.T(), s.eventCalled)

	s.eventCalled = false
	payload.Data = &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(10),
			},
		},
	}

	s.sut.measurementDataUpdate(payload, measurementEvents)
	assert.True(s.T(), s.eventCalled)
}
