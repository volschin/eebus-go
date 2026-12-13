package mps

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMPSSuite) Test_DCValues() {
	tests := []struct {
		name            string
		fn              func(*MPS, spineapi.EntityRemoteInterface) (float64, error)
		measurementType model.MeasurementTypeType
		scope           model.ScopeTypeType
		checksDirection bool
	}{
		{"Power", (*MPS).Power, model.MeasurementTypeTypePower, model.ScopeTypeTypeDCPower, true},
		{"Current", (*MPS).Current, model.MeasurementTypeTypeCurrent, model.ScopeTypeTypeDCCurrent, true},
		{"Voltage", (*MPS).Voltage, model.MeasurementTypeTypeVoltage, model.ScopeTypeTypeDCVoltage, false},
		{"Energy", (*MPS).Energy, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeDCEnergy, true},
		{"InsulationResistance", (*MPS).InsulationResistance, model.MeasurementTypeTypeResistance, model.ScopeTypeTypeInsulationResistance, false},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			s.BeforeTest("", "")

			_, err := tc.fn(s.sut, s.mockRemoteEntity)
			assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

			_, err = tc.fn(s.sut, s.monitoredEntity)
			assert.NotNil(s.T(), err)

			descData := &model.MeasurementDescriptionListDataType{
				MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
					{
						MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
						MeasurementType: util.Ptr(tc.measurementType),
						CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
						ScopeType:       util.Ptr(tc.scope),
					},
				},
			}
			rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
			_, fErr := rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
			assert.Nil(s.T(), fErr)

			measData := &model.MeasurementListDataType{
				MeasurementData: []model.MeasurementDataType{
					{
						MeasurementId: util.Ptr(model.MeasurementIdType(0)),
						ValueType:     util.Ptr(model.MeasurementValueTypeTypeValue),
						Value:         model.NewScaledNumberType(-10),
					},
				},
			}
			_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
			assert.Nil(s.T(), fErr)

			// no electrical connection parameter description yet
			_, err = tc.fn(s.sut, s.monitoredEntity)
			assert.NotNil(s.T(), err)

			elDescData := &model.ElectricalConnectionDescriptionListDataType{
				ElectricalConnectionDescriptionData: []model.ElectricalConnectionDescriptionDataType{
					{
						ElectricalConnectionId:  util.Ptr(model.ElectricalConnectionIdType(0)),
						PowerSupplyType:         util.Ptr(model.ElectricalConnectionVoltageTypeTypeDc),
						PositiveEnergyDirection: util.Ptr(model.EnergyDirectionTypeProduce),
					},
				},
			}
			rElFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
			_, fErr = rElFeature.UpdateData(true, model.FunctionTypeElectricalConnectionDescriptionListData, elDescData, nil, nil)
			assert.Nil(s.T(), fErr)

			elParamData := &model.ElectricalConnectionParameterDescriptionListDataType{
				ElectricalConnectionParameterDescriptionData: []model.ElectricalConnectionParameterDescriptionDataType{
					{
						ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
						ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(0)),
						MeasurementId:          util.Ptr(model.MeasurementIdType(0)),
						VoltageType:            util.Ptr(model.ElectricalConnectionVoltageTypeTypeDc),
					},
				},
			}
			_, fErr = rElFeature.UpdateData(true, model.FunctionTypeElectricalConnectionParameterDescriptionListData, elParamData, nil, nil)
			assert.Nil(s.T(), fErr)

			// MPS-001: values with the generator sign convention are rejected
			data, err := tc.fn(s.sut, s.monitoredEntity)
			if tc.checksDirection {
				assert.Equal(s.T(), api.ErrDataNotAvailable, err)
			} else {
				assert.Nil(s.T(), err)
				assert.Equal(s.T(), -10.0, data)
			}

			elDescData.ElectricalConnectionDescriptionData[0].PositiveEnergyDirection = util.Ptr(model.EnergyDirectionTypeConsume)
			_, fErr = rElFeature.UpdateData(true, model.FunctionTypeElectricalConnectionDescriptionListData, elDescData, nil, nil)
			assert.Nil(s.T(), fErr)

			data, err = tc.fn(s.sut, s.monitoredEntity)
			assert.Nil(s.T(), err)
			assert.Equal(s.T(), -10.0, data)

			// MPS-005: outOfRange and error values are ignored
			for _, state := range []model.MeasurementValueStateType{model.MeasurementValueStateTypeOutofrange, model.MeasurementValueStateTypeError} {
				measData.MeasurementData[0].ValueState = util.Ptr(state)
				_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
				assert.Nil(s.T(), fErr)

				_, err = tc.fn(s.sut, s.monitoredEntity)
				assert.Equal(s.T(), api.ErrDataInvalid, err)
			}
		})
	}
}

func (s *MaMPSSuite) Test_TiltAzimuth() {
	_, err := s.sut.Tilt(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.Azimuth(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.Tilt(s.monitoredEntity)
	assert.NotNil(s.T(), err)

	descData := &model.DeviceConfigurationKeyValueDescriptionListDataType{
		DeviceConfigurationKeyValueDescriptionData: []model.DeviceConfigurationKeyValueDescriptionDataType{
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(0)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeTilt),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
				Unit:      util.Ptr(model.UnitOfMeasurementTypedeg),
			},
			{
				KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(1)),
				KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeAzimuth),
				ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
				Unit:      util.Ptr(model.UnitOfMeasurementTypedeg),
			},
		},
	}
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeDeviceConfiguration, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err = s.sut.Tilt(s.monitoredEntity)
	assert.NotNil(s.T(), err)

	keyData := &model.DeviceConfigurationKeyValueListDataType{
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
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeDeviceConfigurationKeyValueListData, keyData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.Tilt(s.monitoredEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 30.0, data)

	data, err = s.sut.Azimuth(s.monitoredEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 180.0, data)
}

func (s *MaMPSSuite) Test_Temperature() {
	_, err := s.sut.Temperature(s.mockRemoteEntity, model.UnitOfMeasurementTypedegC)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)

	descData := &model.MeasurementDescriptionListDataType{
		MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
			{
				MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
				MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
				ScopeType:       util.Ptr(model.ScopeTypeTypeComponentTemperature),
				Unit:            util.Ptr(model.UnitOfMeasurementTypedegC),
			},
		},
	}
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)

	measData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(50),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 50.0, data)

	data, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegF)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 122.0, data)

	_, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypeW)
	assert.Equal(s.T(), api.ErrNotSupported, err)

	// MPS-005: outOfRange values are ignored
	measData.MeasurementData[0].ValueState = util.Ptr(model.MeasurementValueStateTypeOutofrange)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.Equal(s.T(), api.ErrDataInvalid, err)
}
