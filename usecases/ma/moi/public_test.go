package moi

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMOISuite) Test_ManufacturerData() {
	_, err := s.sut.ManufacturerData(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.ManufacturerData(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeDeviceClassification, model.FunctionTypeDeviceClassificationManufacturerData,
		&model.DeviceClassificationManufacturerDataType{
			DeviceName:   util.Ptr(model.DeviceClassificationStringType("inverter")),
			SerialNumber: util.Ptr(model.DeviceClassificationStringType("1234")),
		})

	data, err := s.sut.ManufacturerData(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "inverter", data.DeviceName)
	assert.Equal(s.T(), "1234", data.SerialNumber)
}

func (s *MaMOISuite) Test_DeviceConfiguration() {
	_, err := s.sut.GridCode(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)
	_, err = s.sut.TimeToAcChargePowerMax(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.GridCode(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData,
		&model.DeviceConfigurationKeyValueDescriptionListDataType{
			DeviceConfigurationKeyValueDescriptionData: []model.DeviceConfigurationKeyValueDescriptionDataType{
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(0)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeInverterGridCode),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeString),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(1)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypePvStringAvailabilityStatus),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeString),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(2)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeBatteryAvailabilityStatus),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeString),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(3)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeGridConnectionStatus),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeString),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(4)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeTimeToAcChargePowerMax),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
					Unit:      util.Ptr(model.UnitOfMeasurementTypes),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(5)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeTimeToAcDischargePowerMax),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
					Unit:      util.Ptr(model.UnitOfMeasurementTypes),
				},
			},
		})

	_, err = s.sut.GridCode(s.inverterEntity)
	assert.NotNil(s.T(), err)

	str := func(v string) *model.DeviceConfigurationKeyValueValueType {
		return &model.DeviceConfigurationKeyValueValueType{String: util.Ptr(model.DeviceConfigurationKeyValueStringType(v))}
	}
	s.updateData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueListData,
		&model.DeviceConfigurationKeyValueListDataType{
			DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
				{KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)), Value: str("DE;VDE-AR-N4105;2019")},
				{KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(1)), Value: str("inOperation")},
				{KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(2)), Value: str("available")},
				{KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(3)), Value: str("connected")},
				{KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(4)), Value: &model.DeviceConfigurationKeyValueValueType{
					ScaledNumber: model.NewScaledNumberType(5),
				}},
				// wrong value type for the description
				{KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(5)), Value: str("10")},
			},
		})

	value, err := s.sut.GridCode(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "DE;VDE-AR-N4105;2019", value)

	value, err = s.sut.PvStringAvailabilityStatus(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "inOperation", value)

	value, err = s.sut.BatteryAvailabilityStatus(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "available", value)

	value, err = s.sut.GridConnectionStatus(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "connected", value)

	duration, err := s.sut.TimeToAcChargePowerMax(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 5*time.Second, duration)

	_, err = s.sut.TimeToAcDischargePowerMax(s.inverterEntity)
	assert.NotNil(s.T(), err)
}

func (s *MaMOISuite) Test_OperatingState() {
	_, _, err := s.sut.OperatingState(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, _, err = s.sut.OperatingState(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeDeviceDiagnosis, model.FunctionTypeDeviceDiagnosisStateData,
		&model.DeviceDiagnosisStateDataType{})

	_, _, err = s.sut.OperatingState(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeDeviceDiagnosis, model.FunctionTypeDeviceDiagnosisStateData,
		&model.DeviceDiagnosisStateDataType{
			OperatingState:  util.Ptr(model.DeviceDiagnosisOperatingStateTypeFailure),
			VendorStateCode: util.Ptr(model.VendorStateCodeType("E42")),
		})

	state, code, err := s.sut.OperatingState(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), model.DeviceDiagnosisOperatingStateTypeFailure, state)
	assert.Equal(s.T(), "E42", code)
}

func (s *MaMOISuite) Test_StateInformation() {
	_, err := s.sut.StateInformation(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.StateInformation(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeStateInformation, model.FunctionTypeStateInformationListData,
		&model.StateInformationListDataType{
			StateInformationData: []model.StateInformationDataType{
				{StateInformationId: util.Ptr(model.StateInformationIdType(1))},
			},
		})

	_, err = s.sut.StateInformation(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeStateInformation, model.FunctionTypeStateInformationListData,
		&model.StateInformationListDataType{
			StateInformationData: []model.StateInformationDataType{
				{
					StateInformationId: util.Ptr(model.StateInformationIdType(10)),
					StateInformation:   util.Ptr(model.StateInformationTypeMppt),
					IsActive:           util.Ptr(true),
					Category:           util.Ptr(model.StateInformationCategoryTypeFunctionality),
				},
				{
					StateInformationId: util.Ptr(model.StateInformationIdType(17)),
					StateInformation:   util.Ptr(model.StateInformationTypeGridFault),
					IsActive:           util.Ptr(false),
					Category:           util.Ptr(model.StateInformationCategoryTypeFailure),
				},
			},
		})

	data, err := s.sut.StateInformation(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), map[model.StateInformationType]bool{
		model.StateInformationTypeMppt:      true,
		model.StateInformationTypeGridFault: false,
	}, data)
}

func (s *MaMOISuite) Test_Measurements() {
	getters := []struct {
		fn              func(spineapi.EntityRemoteInterface) (float64, error)
		measurementType model.MeasurementTypeType
		scope           model.ScopeTypeType
	}{
		{s.sut.ApparentPower, model.MeasurementTypeTypePower, model.ScopeTypeTypeACPowerApparentTotal},
		{s.sut.ReactivePower, model.MeasurementTypeTypePower, model.ScopeTypeTypeACPowerReactiveTotal},
		{s.sut.YieldTotal, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldTotal},
		{s.sut.YieldDay, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldDay},
		{s.sut.YieldMonth, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldMonth},
		{s.sut.YieldYear, model.MeasurementTypeTypeEnergy, model.ScopeTypeTypeACYieldYear},
		{s.sut.PowerFactor, model.MeasurementTypeTypePowerFactor, model.ScopeTypeTypeACCosPhi},
	}

	var descriptions []model.MeasurementDescriptionDataType
	var values []model.MeasurementDataType
	for i, g := range getters {
		_, err := g.fn(s.mockRemoteEntity)
		assert.NotNil(s.T(), err)

		_, err = g.fn(s.inverterEntity)
		assert.NotNil(s.T(), err)

		descriptions = append(descriptions, model.MeasurementDescriptionDataType{
			MeasurementId:   util.Ptr(model.MeasurementIdType(i)),
			MeasurementType: util.Ptr(g.measurementType),
			CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
			ScopeType:       util.Ptr(g.scope),
		})
		values = append(values, model.MeasurementDataType{
			MeasurementId: util.Ptr(model.MeasurementIdType(i)),
			Value:         model.NewScaledNumberType(float64(i + 1)),
		})
	}
	// MOI-005: values with a value state other than normal have to be ignored
	values[1].ValueState = util.Ptr(model.MeasurementValueStateTypeOutofrange)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData,
		&model.MeasurementDescriptionListDataType{MeasurementDescriptionData: descriptions})
	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData,
		&model.MeasurementListDataType{MeasurementData: values})

	for i, g := range getters {
		value, err := g.fn(s.inverterEntity)
		if i == 1 {
			assert.NotNil(s.T(), err)
			continue
		}
		assert.Nil(s.T(), err)
		assert.Equal(s.T(), float64(i+1), value)
	}
}

func (s *MaMOISuite) Test_PerPhase() {
	_, err := s.sut.ApparentPowerPerPhase(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.ReactivePowerPerPhase(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData,
		&model.MeasurementDescriptionListDataType{
			MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
				{
					MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
					MeasurementType: util.Ptr(model.MeasurementTypeTypePower),
					CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
					ScopeType:       util.Ptr(model.ScopeTypeTypeACPowerApparent),
				},
				{
					MeasurementId:   util.Ptr(model.MeasurementIdType(1)),
					MeasurementType: util.Ptr(model.MeasurementTypeTypePower),
					CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
					ScopeType:       util.Ptr(model.ScopeTypeTypeACPowerReactive),
				},
			},
		})
	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData,
		&model.MeasurementListDataType{
			MeasurementData: []model.MeasurementDataType{
				{MeasurementId: util.Ptr(model.MeasurementIdType(0)), Value: model.NewScaledNumberType(100)},
				{MeasurementId: util.Ptr(model.MeasurementIdType(1)), Value: model.NewScaledNumberType(-20)},
			},
		})
	s.updateData(model.FeatureTypeTypeElectricalConnection, model.FunctionTypeElectricalConnectionDescriptionListData,
		&model.ElectricalConnectionDescriptionListDataType{
			ElectricalConnectionDescriptionData: []model.ElectricalConnectionDescriptionDataType{
				{
					ElectricalConnectionId:  util.Ptr(model.ElectricalConnectionIdType(0)),
					PositiveEnergyDirection: util.Ptr(model.EnergyDirectionTypeConsume),
				},
			},
		})
	s.updateData(model.FeatureTypeTypeElectricalConnection, model.FunctionTypeElectricalConnectionParameterDescriptionListData,
		&model.ElectricalConnectionParameterDescriptionListDataType{
			ElectricalConnectionParameterDescriptionData: []model.ElectricalConnectionParameterDescriptionDataType{
				{
					ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
					ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(0)),
					MeasurementId:          util.Ptr(model.MeasurementIdType(0)),
					AcMeasuredPhases:       util.Ptr(model.ElectricalConnectionPhaseNameTypeA),
				},
				{
					ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
					ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(1)),
					MeasurementId:          util.Ptr(model.MeasurementIdType(1)),
					AcMeasuredPhases:       util.Ptr(model.ElectricalConnectionPhaseNameTypeB),
				},
			},
		})

	data, err := s.sut.ApparentPowerPerPhase(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), map[model.ElectricalConnectionPhaseNameType]float64{model.ElectricalConnectionPhaseNameTypeA: 100}, data)

	data, err = s.sut.ReactivePowerPerPhase(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), map[model.ElectricalConnectionPhaseNameType]float64{model.ElectricalConnectionPhaseNameTypeB: -20}, data)
}

func (s *MaMOISuite) Test_YieldHistory() {
	_, err := s.sut.YieldDayHistory(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.YieldMonthHistory(s.inverterEntity)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData,
		&model.MeasurementDescriptionListDataType{
			MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
				{
					MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
					MeasurementType: util.Ptr(model.MeasurementTypeTypeEnergy),
					CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
					ScopeType:       util.Ptr(model.ScopeTypeTypeACYieldDay),
				},
			},
		})

	_, err = s.sut.YieldDayHistory(s.inverterEntity)
	assert.NotNil(s.T(), err)

	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementSeriesListData,
		&model.MeasurementSeriesListDataType{
			MeasurementSeriesData: []model.MeasurementSeriesDataType{
				{
					MeasurementId: util.Ptr(model.MeasurementIdType(0)),
					ValueType:     util.Ptr(model.MeasurementValueTypeTypeValue),
					Timestamp:     model.NewAbsoluteOrRelativeTimeTypeFromTime(day),
					Value:         model.NewScaledNumberType(-5000),
					EvaluationPeriod: &model.TimePeriodType{
						StartTime: model.NewAbsoluteOrRelativeTimeTypeFromTime(day),
						EndTime:   model.NewAbsoluteOrRelativeTimeTypeFromTime(day.Add(24 * time.Hour)),
					},
				},
				{
					MeasurementId: util.Ptr(model.MeasurementIdType(0)),
					ValueType:     util.Ptr(model.MeasurementValueTypeTypeValue),
					Timestamp:     model.NewAbsoluteOrRelativeTimeTypeFromTime(day.Add(24 * time.Hour)),
					Value:         model.NewScaledNumberType(-1),
					ValueState:    util.Ptr(model.MeasurementValueStateTypeError),
				},
			},
		})

	data, err := s.sut.YieldDayHistory(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 1, len(data))
	assert.Equal(s.T(), -5000.0, data[0].Value)
	assert.True(s.T(), day.Equal(data[0].Timestamp))
	assert.True(s.T(), day.Equal(data[0].Start))
	assert.True(s.T(), day.Add(24*time.Hour).Equal(data[0].End))

	_, err = s.sut.YieldYearHistory(s.inverterEntity)
	assert.NotNil(s.T(), err)
}

func (s *MaMOISuite) Test_Characteristics() {
	getters := []struct {
		fn                 func(spineapi.EntityRemoteInterface) (float64, error)
		context            model.ElectricalConnectionCharacteristicContextType
		characteristicType model.ElectricalConnectionCharacteristicTypeType
	}{
		{s.sut.PowerProductionNominalMax, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax},
		{s.sut.PowerConsumptionNominalMax, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax},
		{s.sut.ApparentPowerProductionNominalMax, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypeApparentPowerProductionNominalMax},
		{s.sut.ApparentPowerConsumptionNominalMax, model.ElectricalConnectionCharacteristicContextTypeEntity, model.ElectricalConnectionCharacteristicTypeTypeApparentPowerConsumptionNominalMax},
		{s.sut.BatteryChargePowerNominalMin, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMin},
		{s.sut.BatteryChargePowerNominalMax, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax},
		{s.sut.BatteryChargePowerMax, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionMax},
		{s.sut.BatteryDischargePowerNominalMin, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMin},
		{s.sut.BatteryDischargePowerNominalMax, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax},
		{s.sut.BatteryDischargePowerMax, model.ElectricalConnectionCharacteristicContextTypeBattery, model.ElectricalConnectionCharacteristicTypeTypePowerProductionMax},
	}

	var characteristics []model.ElectricalConnectionCharacteristicDataType
	for i, g := range getters {
		_, err := g.fn(s.mockRemoteEntity)
		assert.NotNil(s.T(), err)

		_, err = g.fn(s.inverterEntity)
		assert.NotNil(s.T(), err)

		characteristics = append(characteristics, model.ElectricalConnectionCharacteristicDataType{
			ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
			ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(0)),
			CharacteristicId:       util.Ptr(model.ElectricalConnectionCharacteristicIdType(i)),
			CharacteristicContext:  util.Ptr(g.context),
			CharacteristicType:     util.Ptr(g.characteristicType),
			Value:                  model.NewScaledNumberType(float64(1000 * (i + 1))),
		})
	}

	s.updateData(model.FeatureTypeTypeElectricalConnection, model.FunctionTypeElectricalConnectionCharacteristicListData,
		&model.ElectricalConnectionCharacteristicListDataType{ElectricalConnectionCharacteristicData: characteristics})

	for i, g := range getters {
		value, err := g.fn(s.inverterEntity)
		assert.Nil(s.T(), err)
		assert.Equal(s.T(), float64(1000*(i+1)), value)
	}
}

func (s *MaMOISuite) Test_Temperature() {
	_, err := s.sut.Temperature(s.mockRemoteEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)

	_, err = s.sut.Temperature(s.inverterEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementDescriptionListData,
		&model.MeasurementDescriptionListDataType{
			MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
				{
					MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
					MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
					ScopeType:       util.Ptr(model.ScopeTypeTypeComponentTemperature),
					Unit:            util.Ptr(model.UnitOfMeasurementTypeK),
				},
			},
		})
	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData,
		&model.MeasurementListDataType{
			MeasurementData: []model.MeasurementDataType{
				{
					MeasurementId: util.Ptr(model.MeasurementIdType(0)),
					Value:         model.NewScaledNumberType(300),
					ValueState:    util.Ptr(model.MeasurementValueStateTypeOutofrange),
				},
			},
		})

	_, err = s.sut.Temperature(s.inverterEntity, model.UnitOfMeasurementTypedegC)
	assert.Equal(s.T(), api.ErrDataInvalid, err)

	s.updateData(model.FeatureTypeTypeMeasurement, model.FunctionTypeMeasurementListData,
		&model.MeasurementListDataType{
			MeasurementData: []model.MeasurementDataType{
				{
					MeasurementId: util.Ptr(model.MeasurementIdType(0)),
					Value:         model.NewScaledNumberType(300),
					ValueState:    util.Ptr(model.MeasurementValueStateTypeNormal),
				},
			},
		})

	value, err := s.sut.Temperature(s.inverterEntity, model.UnitOfMeasurementTypedegC)
	assert.Nil(s.T(), err)
	assert.InDelta(s.T(), 26.85, value, 0.001)
}
