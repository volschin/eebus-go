package evsoc

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *MaEVSOCSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

// EVSOC 1.0.0 RC1, 3.2.2.1: the actor is announced as "MonitoringAppliance", and its availability changes with it
func (s *MaEVSOCSuite) Test_UseCaseActor() {
	s.sut.UpdateUseCaseAvailability(false)

	nm := s.service.LocalDevice().NodeManagement()
	data, ok := nm.DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)
	assert.Len(s.T(), data.UseCaseInformation, 1)
	assert.Equal(s.T(), model.UseCaseActorTypeMonitoringAppliance, *data.UseCaseInformation[0].Actor)
	assert.Len(s.T(), data.UseCaseInformation[0].UseCaseSupport, 1)
	assert.False(s.T(), *data.UseCaseInformation[0].UseCaseSupport[0].UseCaseAvailable)
}

func (s *MaEVSOCSuite) Test_AddFeatures_GenericClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))

	for _, f := range localEntity.Features() {
		if f.Role() == model.RoleTypeClient {
			assert.Equal(s.T(), model.FeatureTypeTypeGeneric, f.Type())
		}
	}
}
