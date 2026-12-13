package podf

import (
	"github.com/evcc-io/eebus-go/usecases/cs/lpc"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

// PODF TS 3.1.2 and 3.2.3.1: use case "powerDemandForecast" 1.0.0, actor "CEM"
func (s *CemPODFSuite) Test_UseCaseAnnouncement() {
	filter := model.UseCaseFilterType{
		Actor:       model.UseCaseActorTypeCEM,
		UseCaseName: model.UseCaseNameTypePowerDemandForecast,
	}
	assert.True(s.T(), s.localEntity.HasUseCaseSupport(filter))

	data, ok := s.service.LocalDevice().NodeManagement().DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)

	var support *model.UseCaseSupportType
	for _, info := range data.UseCaseInformation {
		for index, item := range info.UseCaseSupport {
			if info.Actor != nil && *info.Actor == model.UseCaseActorTypeCEM && item.UseCaseName != nil && *item.UseCaseName == model.UseCaseNameTypePowerDemandForecast {
				support = &info.UseCaseSupport[index]
			}
		}
	}
	assert.NotNil(s.T(), support)
	assert.Equal(s.T(), util.Ptr(model.SpecificationVersionType("1.0.0")), support.UseCaseVersion)
	assert.Equal(s.T(), []model.UseCaseScenarioSupportType{1, 2}, support.ScenarioSupport)
}

// PODF TS Table 17: TimeSeries and ElectricalConnection server features
func (s *CemPODFSuite) Test_Features() {
	ts := s.localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	assert.NotNil(s.T(), ts)

	desc, ok := ts.DataCopy(model.FunctionTypeTimeSeriesDescriptionListData).(*model.TimeSeriesDescriptionListDataType)
	assert.True(s.T(), ok)
	assert.Equal(s.T(), []model.TimeSeriesDescriptionDataType{
		{
			TimeSeriesId:        util.Ptr(model.TimeSeriesIdType(0)),
			TimeSeriesType:      util.Ptr(model.TimeSeriesTypeTypePlan),
			TimeSeriesWriteable: util.Ptr(false),
			Unit:                util.Ptr(model.UnitOfMeasurementTypeW),
			ScopeType:           util.Ptr(model.ScopeTypeTypeActivePowerForecast),
		},
	}, desc.TimeSeriesDescriptionData)

	ec := s.localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	assert.NotNil(s.T(), ec)

	chars, ok := ec.DataCopy(model.FunctionTypeElectricalConnectionCharacteristicListData).(*model.ElectricalConnectionCharacteristicListDataType)
	assert.True(s.T(), ok)
	assert.Equal(s.T(), 2, len(chars.ElectricalConnectionCharacteristicData))
	for _, item := range chars.ElectricalConnectionCharacteristicData {
		assert.NotNil(s.T(), item.ElectricalConnectionId)
		assert.NotNil(s.T(), item.ParameterId)
		assert.NotNil(s.T(), item.CharacteristicId)
		assert.Equal(s.T(), util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity), item.CharacteristicContext)
		assert.Equal(s.T(), util.Ptr(model.UnitOfMeasurementTypeW), item.Unit)
	}
}

// PODF TS 2.5.1: contractual consumption nominal max has to match LPC-042
func (s *CemPODFSuite) Test_SharedWithLPC() {
	localEntity := s.newService().LocalDevice().EntityForType(model.EntityTypeTypeCEM)

	cs := lpc.NewLPC(localEntity, nil, true)
	assert.Nil(s.T(), cs.AddFeatures())

	uc := NewPODF(localEntity, nil)
	assert.Nil(s.T(), uc.AddFeatures())

	assert.Nil(s.T(), cs.SetConsumptionNominalMax(11000))

	value, err := uc.ContractualConsumptionNominalMax()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 11000.0, value)

	ec := localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	chars, _ := ec.DataCopy(model.FunctionTypeElectricalConnectionCharacteristicListData).(*model.ElectricalConnectionCharacteristicListDataType)
	consumption := 0
	for _, item := range chars.ElectricalConnectionCharacteristicData {
		if *item.CharacteristicType == model.ElectricalConnectionCharacteristicTypeTypeContractualConsumptionNominalMax {
			consumption++
		}
	}
	assert.Equal(s.T(), 1, consumption)
}
