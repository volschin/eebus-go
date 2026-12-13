package cob

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *CemCOBSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CemCOBSuite) Test_IsCompatibleEntityType() {
	assert.True(s.T(), s.sut.IsCompatibleEntityType(s.inverterEntity))
	assert.False(s.T(), s.sut.IsCompatibleEntityType(s.inverterEntity.Device().Entity([]model.AddressEntityType{1})))
}

func (s *CemCOBSuite) Test_AddFeatures() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer))
}

func (s *CemCOBSuite) Test_UseCaseAnnouncement() {
	nm := s.service.LocalDevice().NodeManagement()
	data, ok := nm.DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)
	assert.Len(s.T(), data.UseCaseInformation, 1)
	assert.Equal(s.T(), model.UseCaseActorTypeCEM, *data.UseCaseInformation[0].Actor)

	support := data.UseCaseInformation[0].UseCaseSupport
	assert.Len(s.T(), support, 1)
	assert.Equal(s.T(), model.UseCaseNameTypeControlOfBattery, *support[0].UseCaseName)
	assert.Equal(s.T(), model.SpecificationVersionType("1.0.0"), *support[0].UseCaseVersion)
	assert.Equal(s.T(), []model.UseCaseScenarioSupportType{1, 2, 3, 4, 5}, support[0].ScenarioSupport)
}
