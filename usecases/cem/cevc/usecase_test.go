package cevc

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *CemCEVCSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CemCEVCSuite) Test_AddFeatures_GenericClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))

	for _, f := range localEntity.Features() {
		if f.Role() == model.RoleTypeClient {
			assert.Equal(s.T(), model.FeatureTypeTypeGeneric, f.Type())
		}
	}
}

func (s *CemCEVCSuite) Test_UseCaseAnnouncement() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	NewCEVC(localEntity, nil, true).AddUseCase()

	nm := s.service.LocalDevice().NodeManagement()
	data, ok := nm.DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)

	scenarios := map[model.UseCaseActorType][]model.UseCaseScenarioSupportType{}
	for _, info := range data.UseCaseInformation {
		assert.Len(s.T(), info.UseCaseSupport, 1)
		scenarios[*info.Actor] = info.UseCaseSupport[0].ScenarioSupport
	}

	assert.Equal(s.T(), map[model.UseCaseActorType][]model.UseCaseScenarioSupportType{
		model.UseCaseActorTypeEnergyBroker: {1, 2, 3, 4, 6, 8},
		model.UseCaseActorTypeCEM:          {1, 2, 3, 4, 5, 6, 7, 8},
	}, scenarios)
}
