package vhan

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *VaVHANSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *VaVHANSuite) Test_AddFeatures_GenericClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))

	for _, f := range localEntity.Features() {
		if f.Role() == model.RoleTypeClient {
			assert.Equal(s.T(), model.FeatureTypeTypeGeneric, f.Type())
		}
	}
}

func (s *VaVHANSuite) Test_UseCaseAnnouncement() {
	nm := s.service.LocalDevice().NodeManagement()
	data, ok := nm.DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)
	assert.Len(s.T(), data.UseCaseInformation, 1)
	assert.Equal(s.T(), model.UseCaseActorTypeVisualizationAppliance, *data.UseCaseInformation[0].Actor)
	assert.Len(s.T(), data.UseCaseInformation[0].UseCaseSupport, 1)

	support := data.UseCaseInformation[0].UseCaseSupport[0]
	assert.Equal(s.T(), model.UseCaseNameTypeVisualizationOfHeatingAreaName, *support.UseCaseName)
	assert.Equal(s.T(), model.SpecificationVersionType("1.0.0"), *support.UseCaseVersion)
	assert.Equal(s.T(), []model.UseCaseScenarioSupportType{1, 2, 3}, support.ScenarioSupport)
}
