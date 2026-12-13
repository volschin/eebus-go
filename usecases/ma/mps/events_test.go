package mps

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/measurement"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMPSSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.monitoredEntity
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
	payload.Data = util.Ptr(model.DeviceConfigurationKeyValueDescriptionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.DeviceConfigurationKeyValueListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.MeasurementDescriptionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.MeasurementListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.NodeManagementUseCaseDataType{})
	s.sut.HandleEvent(payload)
}

func (s *MaMPSSuite) Test_Failures() {
	s.sut.deviceConnected(s.mockRemoteEntity)

	s.sut.deviceConfigurationDescriptionDataUpdate(s.mockRemoteEntity)

	measurement.DescriptionDataUpdate(s.sut.LocalEntity, s.mockRemoteEntity)
}

func (s *MaMPSSuite) Test_deviceConfigurationDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.monitoredEntity,
	}
	s.sut.deviceConfigurationDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	descData := &model.DeviceConfigurationKeyValueDescriptionListDataType{
		DeviceConfigurationKeyValueDescriptionData: []model.DeviceConfigurationKeyValueDescriptionDataType{
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(0)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeTilt),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
			},
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(1)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeAzimuth),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
			},
		},
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeDeviceConfiguration, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	s.sut.deviceConfigurationDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	payload.Data = &model.DeviceConfigurationKeyValueListDataType{
		DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
				Value: &model.DeviceConfigurationKeyValueValueType{
					ScaledNumber: model.NewScaledNumberType(30),
				},
			},
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(1)),
				Value: &model.DeviceConfigurationKeyValueValueType{
					ScaledNumber: model.NewScaledNumberType(180),
				},
			},
		},
	}

	s.sut.deviceConfigurationDataUpdate(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateTilt, DataUpdateAzimuth}, s.events)
}

func (s *MaMPSSuite) Test_deviceMeasurementDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.monitoredEntity,
	}
	s.sut.deviceMeasurementDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	scopes := []model.ScopeTypeType{
		model.ScopeTypeTypeDCPower,
		model.ScopeTypeTypeDCCurrent,
		model.ScopeTypeTypeDCVoltage,
		model.ScopeTypeTypeDCEnergy,
		model.ScopeTypeTypeInsulationResistance,
		model.ScopeTypeTypeComponentTemperature,
	}

	descData := &model.MeasurementDescriptionListDataType{}
	data := &model.MeasurementListDataType{}
	for i, scope := range scopes {
		descData.MeasurementDescriptionData = append(descData.MeasurementDescriptionData, model.MeasurementDescriptionDataType{
			MeasurementId: util.Ptr(model.MeasurementIdType(i)),
			ScopeType:     util.Ptr(scope),
		})
		data.MeasurementData = append(data.MeasurementData, model.MeasurementDataType{
			MeasurementId: util.Ptr(model.MeasurementIdType(i)),
			Value:         model.NewScaledNumberType(10),
		})
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	s.sut.deviceMeasurementDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	payload.Data = data

	s.sut.deviceMeasurementDataUpdate(payload)
	assert.Equal(s.T(), []api.EventType{
		DataUpdatePower,
		DataUpdateCurrent,
		DataUpdateVoltage,
		DataUpdateEnergy,
		DataUpdateInsulationResistance,
		DataUpdateTemperature,
	}, s.events)
}
