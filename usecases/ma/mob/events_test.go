package mob

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/usecases/ma/internal/measurement"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMOBSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.batteryEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeRemove
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeUpdate
	for _, data := range []any{
		util.Ptr(model.DeviceClassificationManufacturerDataType{}),
		util.Ptr(model.DeviceDiagnosisStateDataType{}),
		util.Ptr(model.DeviceConfigurationKeyValueDescriptionListDataType{}),
		util.Ptr(model.DeviceConfigurationKeyValueListDataType{}),
		util.Ptr(model.ElectricalConnectionCharacteristicListDataType{}),
		util.Ptr(model.MeasurementDescriptionListDataType{}),
		util.Ptr(model.MeasurementListDataType{}),
		util.Ptr(model.NodeManagementUseCaseDataType{}),
	} {
		payload.Data = data
		s.sut.HandleEvent(payload)
	}
	assert.Empty(s.T(), s.events)
}

func (s *MaMOBSuite) Test_Failures() {
	s.sut.batteryConnected(s.mockRemoteEntity)

	s.sut.batteryConfigurationDescriptionDataUpdate(s.mockRemoteEntity)

	measurement.DescriptionDataUpdate(s.sut.LocalEntity, s.mockRemoteEntity)
}

func (s *MaMOBSuite) Test_batteryManufacturerDataUpdate() {
	payload := s.payload(nil)
	s.sut.batteryManufacturerDataUpdate(payload)
	assert.Empty(s.T(), s.events)

	s.updateData(model.FeatureTypeTypeDeviceClassification, model.FunctionTypeDeviceClassificationManufacturerData,
		&model.DeviceClassificationManufacturerDataType{
			VendorName: util.Ptr(model.DeviceClassificationStringType("vendor")),
		})

	s.sut.batteryManufacturerDataUpdate(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateManufacturerData}, s.events)
}

func (s *MaMOBSuite) Test_batteryStateUpdate() {
	payload := s.payload(nil)
	s.sut.batteryStateUpdate(payload)
	assert.Empty(s.T(), s.events)

	s.updateData(model.FeatureTypeTypeDeviceDiagnosis, model.FunctionTypeDeviceDiagnosisStateData,
		&model.DeviceDiagnosisStateDataType{
			OperatingState: util.Ptr(model.DeviceDiagnosisOperatingStateTypeFailure),
		})

	s.sut.batteryStateUpdate(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateOperatingState}, s.events)
}

func (s *MaMOBSuite) Test_batteryConfigurationDataUpdate() {
	keyData := &model.DeviceConfigurationKeyValueListDataType{
		DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
				Value: &model.DeviceConfigurationKeyValueValueType{
					String: util.Ptr(model.DeviceConfigurationKeyValueStringType("leadAcid")),
				},
			},
			{
				KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(1)),
				Value: &model.DeviceConfigurationKeyValueValueType{
					ScaledNumber: model.NewScaledNumberType(1),
				},
			},
		},
	}

	s.sut.batteryConfigurationDataUpdate(s.payload(keyData))
	assert.Empty(s.T(), s.events)

	s.updateData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData,
		&model.DeviceConfigurationKeyValueDescriptionListDataType{
			DeviceConfigurationKeyValueDescriptionData: []model.DeviceConfigurationKeyValueDescriptionDataType{
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(0)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeBatteryType),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeString),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(1)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeMaxCycleCountPerDay),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
				},
			},
		})

	s.sut.batteryConfigurationDataUpdate(s.payload(keyData))
	assert.ElementsMatch(s.T(), []api.EventType{DataUpdateBatteryType, DataUpdateMaxCycleCountPerDay}, s.events)
}

func (s *MaMOBSuite) Test_batteryCharacteristicDataUpdate() {
	charData := &model.ElectricalConnectionCharacteristicListDataType{
		ElectricalConnectionCharacteristicData: []model.ElectricalConnectionCharacteristicDataType{
			{
				ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
				ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(0)),
				CharacteristicId:       util.Ptr(model.ElectricalConnectionCharacteristicIdType(0)),
				CharacteristicContext:  util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
				CharacteristicType:     util.Ptr(model.ElectricalConnectionCharacteristicTypeTypeEnergyCapacityNominalMax),
				Value:                  model.NewScaledNumberType(10000),
			},
		},
	}

	s.sut.batteryCharacteristicDataUpdate(s.payload(charData))
	assert.Empty(s.T(), s.events)

	s.updateData(model.FeatureTypeTypeElectricalConnection, model.FunctionTypeElectricalConnectionCharacteristicListData, charData)

	s.sut.batteryCharacteristicDataUpdate(s.payload(charData))
	assert.Equal(s.T(), []api.EventType{DataUpdateCapacityNominalMax}, s.events)
}

func (s *MaMOBSuite) Test_batteryMeasurementDataUpdate() {
	scopes := map[model.ScopeTypeType]api.EventType{
		model.ScopeTypeTypeStateOfCharge:        DataUpdateStateOfCharge,
		model.ScopeTypeTypeStateOfHealth:        DataUpdateStateOfHealth,
		model.ScopeTypeTypeStateOfEnergy:        DataUpdateStateOfEnergy,
		model.ScopeTypeTypeUseableCapacity:      DataUpdateUsableCapacity,
		model.ScopeTypeTypeDCPower:              DataUpdatePower,
		model.ScopeTypeTypeDCCurrent:            DataUpdateCurrent,
		model.ScopeTypeTypeDCVoltage:            DataUpdateVoltage,
		model.ScopeTypeTypeDCChargeEnergy:       DataUpdateEnergyCharged,
		model.ScopeTypeTypeDCDischargeEnergy:    DataUpdateEnergyDischarged,
		model.ScopeTypeTypeLoadCycleCount:       DataUpdateLoadCycleCount,
		model.ScopeTypeTypeComponentTemperature: DataUpdateTemperature,
	}

	descData := &model.MeasurementDescriptionListDataType{}
	var id model.MeasurementIdType
	for scope := range scopes {
		descData.MeasurementDescriptionData = append(descData.MeasurementDescriptionData, model.MeasurementDescriptionDataType{
			MeasurementId: util.Ptr(id),
			ScopeType:     util.Ptr(scope),
		})
		id++
	}

	s.sut.batteryMeasurementDataUpdate(s.payload(nil))
	assert.Empty(s.T(), s.events)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData, descData)

	for _, desc := range descData.MeasurementDescriptionData {
		s.events = nil
		s.sut.batteryMeasurementDataUpdate(s.payload(&model.MeasurementListDataType{
			MeasurementData: []model.MeasurementDataType{
				{
					MeasurementId: desc.MeasurementId,
					Value:         model.NewScaledNumberType(10),
				},
			},
		}))
		assert.Equal(s.T(), []api.EventType{scopes[*desc.ScopeType]}, s.events)
	}
}

func (s *MaMOBSuite) payload(data any) spineapi.EventPayload {
	return spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.batteryEntity,
		Data:   data,
	}
}
