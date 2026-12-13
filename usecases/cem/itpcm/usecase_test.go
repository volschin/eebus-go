package itpcm

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *CemITPCMSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CemITPCMSuite) Test_AddFeatures_GenericClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))
}

func (s *CemITPCMSuite) Test_UseCaseAnnouncement() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.True(s.T(), localEntity.HasUseCaseSupport(model.UseCaseFilterType{
		Actor:       model.UseCaseActorTypeCEM,
		UseCaseName: model.UseCaseNameTypeIncentiveTableBasedPowerConsumptionManagement,
	}))
}
