package evsoc

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaEVSOCSuite) Test_StateOfCharge() {
	data, err := s.sut.StateOfCharge(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	data, err = s.sut.StateOfCharge(s.evEntity)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	ucData := &model.NodeManagementUseCaseDataType{
		UseCaseInformation: []model.UseCaseInformationDataType{
			{
				Actor: util.Ptr(model.UseCaseActorTypeEV),
				UseCaseSupport: []model.UseCaseSupportType{
					{
						UseCaseName:      util.Ptr(model.UseCaseNameTypeEVStateOfCharge),
						UseCaseAvailable: util.Ptr(true),
						ScenarioSupport:  []model.UseCaseScenarioSupportType{1},
					},
				},
			},
		},
	}

	nodemgmtEntity := s.remoteDevice.Entity([]model.AddressEntityType{0})
	nodeFeature := s.remoteDevice.FeatureByEntityTypeAndRole(nodemgmtEntity, model.FeatureTypeTypeNodeManagement, model.RoleTypeSpecial)
	_, fErr := nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, ucData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.sut.StateOfCharge(s.evEntity)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	measDesc := &model.MeasurementDescriptionListDataType{
		MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
			{
				MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
				MeasurementType: util.Ptr(model.MeasurementTypeTypePercentage),
				CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
				ScopeType:       util.Ptr(model.ScopeTypeTypeStateOfCharge),
			},
		},
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.evEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, measDesc, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.sut.StateOfCharge(s.evEntity)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	measData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
			},
		},
	}

	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.sut.StateOfCharge(s.evEntity)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	measData = &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(80),
			},
		},
	}

	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.sut.StateOfCharge(s.evEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 80.0, data)

	// a value state other than normal marks the stored value as not usable
	stateData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				ValueState:    util.Ptr(model.MeasurementValueStateTypeError),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, stateData, model.NewFilterTypePartial(), nil)
	assert.Nil(s.T(), fErr)

	_, err = s.sut.StateOfCharge(s.evEntity)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)
}

func (s *MaEVSOCSuite) Test_NominalCapacity() {
	_, err := s.sut.NominalCapacity(s.mockRemoteEntity)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.NominalCapacity(s.evEntity)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	charData := &model.ElectricalConnectionCharacteristicListDataType{
		ElectricalConnectionCharacteristicData: []model.ElectricalConnectionCharacteristicDataType{
			{
				ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
				ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(0)),
				CharacteristicId:       util.Ptr(model.ElectricalConnectionCharacteristicIdType(0)),
				CharacteristicContext:  util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
				CharacteristicType:     util.Ptr(model.ElectricalConnectionCharacteristicTypeTypeEnergyCapacityNominalMax),
				Value:                  model.NewScaledNumberType(77000),
				Unit:                   util.Ptr(model.UnitOfMeasurementTypeWh),
			},
		},
	}
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.evEntity, model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeElectricalConnectionCharacteristicListData, charData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.NominalCapacity(s.evEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 77000.0, data)
}

func (s *MaEVSOCSuite) Test_StateOfHealth_TravelRange() {
	_, err := s.sut.StateOfHealth(s.mockRemoteEntity)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)
	_, err = s.sut.TravelRange(s.mockRemoteEntity)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	// an EV supporting only scenario 1 provides the state of charge alone
	measDesc := &model.MeasurementDescriptionListDataType{
		MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
			{
				MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
				MeasurementType: util.Ptr(model.MeasurementTypeTypePercentage),
				CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
				ScopeType:       util.Ptr(model.ScopeTypeTypeStateOfCharge),
			},
		},
	}
	measData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{MeasurementId: util.Ptr(model.MeasurementIdType(0)), Value: model.NewScaledNumberType(80)},
		},
	}
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.evEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, measDesc, nil, nil)
	assert.Nil(s.T(), fErr)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err = s.sut.StateOfHealth(s.evEntity)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	_, err = s.sut.TravelRange(s.evEntity)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	measDesc.MeasurementDescriptionData = append(measDesc.MeasurementDescriptionData,
		model.MeasurementDescriptionDataType{
			MeasurementId:   util.Ptr(model.MeasurementIdType(1)),
			MeasurementType: util.Ptr(model.MeasurementTypeTypePercentage),
			ScopeType:       util.Ptr(model.ScopeTypeTypeStateOfHealth),
		},
		model.MeasurementDescriptionDataType{
			MeasurementId:   util.Ptr(model.MeasurementIdType(2)),
			MeasurementType: util.Ptr(model.MeasurementTypeTypeDistance),
			ScopeType:       util.Ptr(model.ScopeTypeTypeTravelRange),
		},
	)
	measData.MeasurementData = append(measData.MeasurementData,
		model.MeasurementDataType{MeasurementId: util.Ptr(model.MeasurementIdType(1)), Value: model.NewScaledNumberType(95)},
		model.MeasurementDataType{MeasurementId: util.Ptr(model.MeasurementIdType(2)), Value: model.NewScaledNumberType(250000)},
	)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, measDesc, nil, nil)
	assert.Nil(s.T(), fErr)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.StateOfHealth(s.evEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 95.0, data)

	data, err = s.sut.TravelRange(s.evEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 250000.0, data)

	data, err = s.sut.StateOfCharge(s.evEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 80.0, data)
}
