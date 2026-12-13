package cob

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemCOBSuite) updateRemoteData(featureType model.FeatureTypeType, function model.FunctionType, data any) {
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.inverterEntity, featureType, model.RoleTypeServer)
	_, err := rFeature.UpdateData(true, function, data, nil, nil)
	assert.Nil(s.T(), err)
}

func (s *CemCOBSuite) addSetpoints(isChangeable bool) {
	s.updateRemoteData(model.FeatureTypeTypeSetpoint, model.FunctionTypeSetpointDescriptionListData,
		&model.SetpointDescriptionListDataType{
			SetpointDescriptionData: []model.SetpointDescriptionDataType{
				{
					SetpointId:   util.Ptr(model.SetpointIdType(1)),
					SetpointType: util.Ptr(model.SetpointTypeTypeValueAbsolute),
					Unit:         util.Ptr(model.UnitOfMeasurementTypeW),
					ScopeType:    util.Ptr(model.ScopeTypeTypeBatteryAcPower),
				},
				{
					SetpointId:   util.Ptr(model.SetpointIdType(3)),
					SetpointType: util.Ptr(model.SetpointTypeTypeValueAbsolute),
					Unit:         util.Ptr(model.UnitOfMeasurementTypeW),
					ScopeType:    util.Ptr(model.ScopeTypeTypePccPower),
				},
			},
		})
	s.updateRemoteData(model.FeatureTypeTypeSetpoint, model.FunctionTypeSetpointConstraintsListData,
		&model.SetpointConstraintsListDataType{
			SetpointConstraintsData: []model.SetpointConstraintsDataType{
				{
					SetpointId:       util.Ptr(model.SetpointIdType(1)),
					SetpointRangeMin: model.NewScaledNumberType(-5000),
					SetpointRangeMax: model.NewScaledNumberType(5000),
					SetpointStepSize: model.NewScaledNumberType(10),
				},
			},
		})
	s.updateRemoteData(model.FeatureTypeTypeSetpoint, model.FunctionTypeSetpointListData,
		&model.SetpointListDataType{
			SetpointData: []model.SetpointDataType{
				{
					SetpointId:           util.Ptr(model.SetpointIdType(1)),
					Value:                model.NewScaledNumberType(-2000),
					IsSetpointChangeable: util.Ptr(isChangeable),
					IsSetpointActive:     util.Ptr(true),
					TimePeriod: &model.TimePeriodType{
						EndTime: model.NewAbsoluteOrRelativeTimeType("PT1H"),
					},
				},
				{
					SetpointId:           util.Ptr(model.SetpointIdType(3)),
					IsSetpointChangeable: util.Ptr(isChangeable),
					IsSetpointActive:     util.Ptr(false),
				},
			},
		})
}

func (s *CemCOBSuite) addConfiguration(isChangeable bool) {
	s.updateRemoteData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData,
		&model.DeviceConfigurationKeyValueDescriptionListDataType{
			DeviceConfigurationKeyValueDescriptionData: []model.DeviceConfigurationKeyValueDescriptionDataType{
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(1)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeMaxAcChargePower),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
					Unit:      util.Ptr(model.UnitOfMeasurementTypeW),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(2)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeDefaultAcPower),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
					Unit:      util.Ptr(model.UnitOfMeasurementTypeW),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(3)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeFailsafeAcPowerSetpoint),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeScaledNumber),
					Unit:      util.Ptr(model.UnitOfMeasurementTypeW),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(4)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeBatteryActiveControlMode),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeString),
				},
				{
					KeyId:     util.Ptr(model.DeviceConfigurationKeyIdType(5)),
					KeyName:   util.Ptr(model.DeviceConfigurationKeyNameTypeFailsafeDurationMinimum),
					ValueType: util.Ptr(model.DeviceConfigurationKeyValueTypeTypeDuration),
				},
			},
		})
	s.updateRemoteData(model.FeatureTypeTypeDeviceConfiguration, model.FunctionTypeDeviceConfigurationKeyValueListData,
		&model.DeviceConfigurationKeyValueListDataType{
			DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
				{
					KeyId:             util.Ptr(model.DeviceConfigurationKeyIdType(1)),
					Value:             &model.DeviceConfigurationKeyValueValueType{ScaledNumber: model.NewScaledNumberType(4000)},
					IsValueChangeable: util.Ptr(isChangeable),
				},
				{
					KeyId:             util.Ptr(model.DeviceConfigurationKeyIdType(2)),
					Value:             &model.DeviceConfigurationKeyValueValueType{ScaledNumber: model.NewScaledNumberType(0)},
					IsValueChangeable: util.Ptr(false),
				},
				{
					KeyId:             util.Ptr(model.DeviceConfigurationKeyIdType(3)),
					Value:             &model.DeviceConfigurationKeyValueValueType{ScaledNumber: model.NewScaledNumberType(-100)},
					IsValueChangeable: util.Ptr(isChangeable),
				},
				{
					KeyId:             util.Ptr(model.DeviceConfigurationKeyIdType(4)),
					Value:             &model.DeviceConfigurationKeyValueValueType{String: util.Ptr(model.DeviceConfigurationKeyValueStringType("pcc"))},
					IsValueChangeable: util.Ptr(isChangeable),
				},
				{
					KeyId:             util.Ptr(model.DeviceConfigurationKeyIdType(5)),
					Value:             &model.DeviceConfigurationKeyValueValueType{Duration: model.NewDurationType(4 * time.Hour)},
					IsValueChangeable: util.Ptr(isChangeable),
				},
			},
		})
}

func (s *CemCOBSuite) Test_PowerSetpoint() {
	_, err := s.sut.PowerSetpoint(s.mockRemoteEntity, model.ScopeTypeTypeBatteryAcPower)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.PowerSetpoint(s.inverterEntity, model.ScopeTypeTypeACPowerTotal)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	_, err = s.sut.PowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addSetpoints(true)

	data, err := s.sut.PowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), -2000.0, data.Value)
	assert.True(s.T(), data.IsActive)
	assert.True(s.T(), data.IsChangeable)
	assert.Equal(s.T(), time.Hour, data.Duration)

	// an inactive setpoint without value
	data, err = s.sut.PowerSetpoint(s.inverterEntity, model.ScopeTypeTypePccPower)
	assert.Nil(s.T(), err)
	assert.False(s.T(), data.IsActive)

	_, err = s.sut.PowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryDcPower)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
}

func (s *CemCOBSuite) Test_PowerSetpointConstraints() {
	_, err := s.sut.PowerSetpointConstraints(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addSetpoints(true)

	data, err := s.sut.PowerSetpointConstraints(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), ucapi.SetpointConstraints{Id: 1, MinValue: -5000, MaxValue: 5000, StepSize: 10}, data)

	_, err = s.sut.PowerSetpointConstraints(s.inverterEntity, model.ScopeTypeTypePccPower)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
}

func (s *CemCOBSuite) Test_WritePowerSetpoint() {
	setpoint := ucapi.LoadLimit{Value: 1000, IsActive: true}

	_, err := s.sut.WritePowerSetpoint(s.mockRemoteEntity, model.ScopeTypeTypeBatteryAcPower, setpoint, nil)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.WritePowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower, setpoint, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addSetpoints(false)

	_, err = s.sut.WritePowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower, setpoint, nil)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	s.addSetpoints(true)

	_, err = s.sut.WritePowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower, ucapi.LoadLimit{Value: 6000}, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	// without duration the previous endTime is deleted
	msgCounter, err := s.sut.WritePowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower, setpoint, func(model.ResultDataType, model.MsgCounterType) {})
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)

	data, err := s.sut.PowerSetpoint(s.inverterEntity, model.ScopeTypeTypeBatteryAcPower)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 1000.0, data.Value)
	assert.Equal(s.T(), time.Duration(0), data.Duration)

	setpoint.Duration = 2 * time.Hour
	msgCounter, err = s.sut.WritePowerSetpoint(s.inverterEntity, model.ScopeTypeTypePccPower, setpoint, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)
}

func (s *CemCOBSuite) Test_PowerConfiguration() {
	_, err := s.sut.PowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeBatteryActiveControlMode)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	_, err = s.sut.PowerConfiguration(s.mockRemoteEntity, model.DeviceConfigurationKeyNameTypeMaxAcChargePower)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.PowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeMaxAcChargePower)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addConfiguration(true)

	value, err := s.sut.PowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeMaxAcChargePower)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 4000.0, value)

	value, err = s.sut.PowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeFailsafeAcPowerSetpoint)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), -100.0, value)

	_, err = s.sut.PowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeMaxDcChargePower)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
}

func (s *CemCOBSuite) Test_WritePowerConfiguration() {
	_, err := s.sut.WritePowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeDefaultAcPower, 0, nil)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	_, err = s.sut.WritePowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeMaxAcChargePower, -1, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	_, err = s.sut.WritePowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeMaxAcChargePower, 3000, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addConfiguration(false)

	_, err = s.sut.WritePowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeMaxAcChargePower, 3000, nil)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	s.addConfiguration(true)

	msgCounter, err := s.sut.WritePowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeMaxAcChargePower, 3000, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)

	// failsafe setpoints follow the passive sign convention
	msgCounter, err = s.sut.WritePowerConfiguration(s.inverterEntity, model.DeviceConfigurationKeyNameTypeFailsafeAcPowerSetpoint, -500, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)
}

func (s *CemCOBSuite) Test_ActiveControlMode() {
	_, _, err := s.sut.ActiveControlMode(s.inverterEntity)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addConfiguration(true)

	mode, changeable, err := s.sut.ActiveControlMode(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), ucapi.BatteryControlModeTypePcc, mode)
	assert.True(s.T(), changeable)
}

func (s *CemCOBSuite) Test_WriteActiveControlMode() {
	_, err := s.sut.WriteActiveControlMode(s.inverterEntity, ucapi.BatteryControlModeTypeAuto, nil)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	_, err = s.sut.WriteActiveControlMode(s.inverterEntity, ucapi.BatteryControlModeTypePower, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addConfiguration(false)

	_, err = s.sut.WriteActiveControlMode(s.inverterEntity, ucapi.BatteryControlModeTypePower, nil)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	s.addConfiguration(true)

	msgCounter, err := s.sut.WriteActiveControlMode(s.inverterEntity, ucapi.BatteryControlModeTypePower, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)
}

func (s *CemCOBSuite) Test_FailsafeDurationMinimum() {
	_, err := s.sut.FailsafeDurationMinimum(s.inverterEntity)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addConfiguration(true)

	duration, err := s.sut.FailsafeDurationMinimum(s.inverterEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 4*time.Hour, duration)
}

func (s *CemCOBSuite) Test_WriteFailsafeDurationMinimum() {
	_, err := s.sut.WriteFailsafeDurationMinimum(s.inverterEntity, time.Hour, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	_, err = s.sut.WriteFailsafeDurationMinimum(s.inverterEntity, 25*time.Hour, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	_, err = s.sut.WriteFailsafeDurationMinimum(s.inverterEntity, 2*time.Hour, nil)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	s.addConfiguration(true)

	msgCounter, err := s.sut.WriteFailsafeDurationMinimum(s.inverterEntity, 2*time.Hour, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), msgCounter)
}

func (s *CemCOBSuite) Test_Heartbeat() {
	s.sut.StartHeartbeat()
	s.sut.StopHeartbeat()

	assert.False(s.T(), s.sut.IsHeartbeatWithinDuration(s.mockRemoteEntity))
	assert.False(s.T(), s.sut.IsHeartbeatWithinDuration(s.inverterEntity))

	s.updateRemoteData(model.FeatureTypeTypeDeviceDiagnosis, model.FunctionTypeDeviceDiagnosisHeartbeatData,
		&model.DeviceDiagnosisHeartbeatDataType{
			Timestamp:        model.NewAbsoluteOrRelativeTimeTypeFromTime(time.Now()),
			HeartbeatCounter: util.Ptr(uint64(1)),
			HeartbeatTimeout: model.NewDurationType(60 * time.Second),
		})
	assert.True(s.T(), s.sut.IsHeartbeatWithinDuration(s.inverterEntity))
}
