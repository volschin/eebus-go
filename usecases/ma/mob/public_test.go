package mob

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMOBSuite) Test_ManufacturerData() {
	_, err := s.sut.ManufacturerData(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.ManufacturerData(s.batteryEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeDeviceClassification, model.FunctionTypeDeviceClassificationManufacturerData,
		&model.DeviceClassificationManufacturerDataType{
			VendorName:   util.Ptr(model.DeviceClassificationStringType("vendor")),
			SerialNumber: util.Ptr(model.DeviceClassificationStringType("1234")),
		})

	data, err := s.sut.ManufacturerData(s.batteryEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "vendor", data.VendorName)
	assert.Equal(s.T(), "1234", data.SerialNumber)
}

func (s *MaMOBSuite) Test_OperatingState() {
	_, err := s.sut.OperatingState(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.OperatingState(s.batteryEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeDeviceDiagnosis, model.FunctionTypeDeviceDiagnosisStateData,
		&model.DeviceDiagnosisStateDataType{})

	_, err = s.sut.OperatingState(s.batteryEntity)
	assert.Equal(s.T(), api.ErrDataNotAvailable, err)

	s.updateData(model.FeatureTypeTypeDeviceDiagnosis, model.FunctionTypeDeviceDiagnosisStateData,
		&model.DeviceDiagnosisStateDataType{
			OperatingState: util.Ptr(model.DeviceDiagnosisOperatingStateTypeStandby),
		})

	state, err := s.sut.OperatingState(s.batteryEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), model.DeviceDiagnosisOperatingStateTypeStandby, state)
}

func (s *MaMOBSuite) Test_Measurements() {
	electricity := util.Ptr(model.CommodityTypeTypeElectricity)
	tests := []struct {
		fn              func(spineapi.EntityRemoteInterface) (float64, error)
		measurementType model.MeasurementTypeType
		commodity       *model.CommodityTypeType
		scope           model.ScopeTypeType
	}{
		{s.sut.StateOfCharge, model.MeasurementTypeTypePercentage, electricity, model.ScopeTypeTypeStateOfCharge},
		{s.sut.StateOfHealth, model.MeasurementTypeTypePercentage, nil, model.ScopeTypeTypeStateOfHealth},
		{s.sut.StateOfEnergy, model.MeasurementTypeTypeEnergy, electricity, model.ScopeTypeTypeStateOfEnergy},
		{s.sut.UsableCapacity, model.MeasurementTypeTypeCapacity, electricity, model.ScopeTypeTypeUseableCapacity},
		{s.sut.Power, model.MeasurementTypeTypePower, electricity, model.ScopeTypeTypeDCPower},
		{s.sut.Current, model.MeasurementTypeTypeCurrent, electricity, model.ScopeTypeTypeDCCurrent},
		{s.sut.Voltage, model.MeasurementTypeTypeVoltage, electricity, model.ScopeTypeTypeDCVoltage},
		{s.sut.EnergyCharged, model.MeasurementTypeTypeEnergy, electricity, model.ScopeTypeTypeDCChargeEnergy},
		{s.sut.EnergyDischarged, model.MeasurementTypeTypeEnergy, electricity, model.ScopeTypeTypeDCDischargeEnergy},
	}

	descData := &model.MeasurementDescriptionListDataType{}
	measData := &model.MeasurementListDataType{}
	for i, tc := range tests {
		_, err := tc.fn(s.mockRemoteEntity)
		assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

		_, err = tc.fn(s.batteryEntity)
		assert.NotNil(s.T(), err)

		id := util.Ptr(model.MeasurementIdType(i))
		descData.MeasurementDescriptionData = append(descData.MeasurementDescriptionData, model.MeasurementDescriptionDataType{
			MeasurementId:   id,
			MeasurementType: util.Ptr(tc.measurementType),
			CommodityType:   tc.commodity,
			ScopeType:       util.Ptr(tc.scope),
		})
		measData.MeasurementData = append(measData.MeasurementData, model.MeasurementDataType{
			MeasurementId: id,
			ValueType:     util.Ptr(model.MeasurementValueTypeTypeValue),
			Value:         model.NewScaledNumberType(float64(10 + i)),
		})
	}

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData, descData)
	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData, measData)

	for i, tc := range tests {
		value, err := tc.fn(s.batteryEntity)
		assert.Nil(s.T(), err, tc.scope)
		assert.Equal(s.T(), float64(10+i), value, tc.scope)
	}

	// MOB-005: values with state "outOfRange" or "error" must be ignored
	for i := range measData.MeasurementData {
		measData.MeasurementData[i].ValueState = util.Ptr(model.MeasurementValueStateTypeOutofrange)
	}
	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData, measData)

	for _, tc := range tests {
		_, err := tc.fn(s.batteryEntity)
		assert.Equal(s.T(), api.ErrDataInvalid, err, tc.scope)
	}
}

func (s *MaMOBSuite) Test_LoadCycleCount() {
	_, err := s.sut.LoadCycleCount(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.LoadCycleCount(s.batteryEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData,
		&model.MeasurementDescriptionListDataType{
			MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
				{
					MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
					MeasurementType: util.Ptr(model.MeasurementTypeTypeCount),
					Unit:            util.Ptr(model.UnitOfMeasurementType1),
					ScopeType:       util.Ptr(model.ScopeTypeTypeLoadCycleCount),
				},
			},
		})

	for _, tc := range []struct {
		value *model.ScaledNumberType
		count uint
		err   error
	}{
		{model.NewScaledNumberType(250), 250, nil},
		{model.NewScaledNumberType(-1), 0, api.ErrDataInvalid},
		{model.NewScaledNumberType(2.5), 0, api.ErrDataInvalid},
	} {
		s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData,
			&model.MeasurementListDataType{
				MeasurementData: []model.MeasurementDataType{
					{
						MeasurementId: util.Ptr(model.MeasurementIdType(0)),
						ValueType:     util.Ptr(model.MeasurementValueTypeTypeValue),
						Value:         tc.value,
					},
				},
			})

		count, err := s.sut.LoadCycleCount(s.batteryEntity)
		assert.Equal(s.T(), tc.err, err)
		assert.Equal(s.T(), tc.count, count)
	}
}

func (s *MaMOBSuite) Test_Temperature() {
	_, _, err := s.sut.Temperature(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, _, err = s.sut.Temperature(s.batteryEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData,
		&model.MeasurementDescriptionListDataType{
			MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
				{
					MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
					MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
					Unit:            util.Ptr(model.UnitOfMeasurementTypeK),
					ScopeType:       util.Ptr(model.ScopeTypeTypeComponentTemperature),
				},
			},
		})
	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData,
		&model.MeasurementListDataType{
			MeasurementData: []model.MeasurementDataType{
				{
					MeasurementId: util.Ptr(model.MeasurementIdType(0)),
					ValueType:     util.Ptr(model.MeasurementValueTypeTypeValue),
					Value:         model.NewScaledNumberType(300),
				},
			},
		})

	value, unit, err := s.sut.Temperature(s.batteryEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 300.0, value)
	assert.Equal(s.T(), model.UnitOfMeasurementTypeK, unit)
}

func (s *MaMOBSuite) Test_DeviceConfiguration() {
	_, err := s.sut.BatteryType(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.MaxCycleCountPerDay(s.mockRemoteEntity)
	assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

	_, err = s.sut.BatteryType(s.batteryEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.MaxCycleCountPerDay(s.batteryEntity)
	assert.NotNil(s.T(), err)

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
					Unit:      util.Ptr(model.UnitOfMeasurementType1),
				},
			},
		})

	_, err = s.sut.BatteryType(s.batteryEntity)
	assert.NotNil(s.T(), err)

	keyData := func(count *model.ScaledNumberType) *model.DeviceConfigurationKeyValueListDataType {
		return &model.DeviceConfigurationKeyValueListDataType{
			DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
				{
					KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
					Value: &model.DeviceConfigurationKeyValueValueType{
						String: util.Ptr(model.DeviceConfigurationKeyValueStringType("liIon")),
					},
				},
				{
					KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(1)),
					Value: &model.DeviceConfigurationKeyValueValueType{
						ScaledNumber: count,
					},
				},
			},
		}
	}

	s.updateData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueListData,
		keyData(model.NewScaledNumberType(2)))

	batteryType, err := s.sut.BatteryType(s.batteryEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "liIon", batteryType)

	count, err := s.sut.MaxCycleCountPerDay(s.batteryEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), uint(2), count)

	// MOB 3.4.9.1: { number=200, scale=-2 } is forbidden
	s.updateData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueListData,
		keyData(&model.ScaledNumberType{Number: util.Ptr(model.NumberType(200)), Scale: util.Ptr(model.ScaleType(-2))}))

	_, err = s.sut.MaxCycleCountPerDay(s.batteryEntity)
	assert.Equal(s.T(), api.ErrDataInvalid, err)
}

func (s *MaMOBSuite) Test_Characteristics() {
	tests := []struct {
		fn                 func(spineapi.EntityRemoteInterface) (float64, error)
		characteristicType model.ElectricalConnectionCharacteristicTypeType
	}{
		{s.sut.CapacityNominalMax, model.ElectricalConnectionCharacteristicTypeTypeEnergyCapacityNominalMax},
		{s.sut.ChargePowerNominalMax, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax},
		{s.sut.DischargePowerNominalMax, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax},
	}

	charData := &model.ElectricalConnectionCharacteristicListDataType{}
	for i, tc := range tests {
		_, err := tc.fn(s.mockRemoteEntity)
		assert.Equal(s.T(), api.ErrNoCompatibleEntity, err)

		_, err = tc.fn(s.batteryEntity)
		assert.NotNil(s.T(), err)

		charData.ElectricalConnectionCharacteristicData = append(charData.ElectricalConnectionCharacteristicData,
			model.ElectricalConnectionCharacteristicDataType{
				ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
				ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(min(i, 1))),
				CharacteristicId:       util.Ptr(model.ElectricalConnectionCharacteristicIdType(i)),
				CharacteristicContext:  util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
				CharacteristicType:     util.Ptr(tc.characteristicType),
				Value:                  model.NewScaledNumberType(float64(1000 * (i + 1))),
			})
	}

	s.updateData(model.FeatureTypeTypeElectricalConnection, model.FunctionTypeElectricalConnectionCharacteristicListData, charData)

	for i, tc := range tests {
		value, err := tc.fn(s.batteryEntity)
		assert.Nil(s.T(), err)
		assert.Equal(s.T(), float64(1000*(i+1)), value)
	}
}
