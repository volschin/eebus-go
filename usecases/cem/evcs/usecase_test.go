package evcs

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *CemEVCSSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CemEVCSSuite) Test_AddFeatures_GenericClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))

	for _, f := range localEntity.Features() {
		if f.Role() == model.RoleTypeClient {
			assert.Equal(s.T(), model.FeatureTypeTypeGeneric, f.Type())
		}
	}
}

func (s *CemEVCSSuite) Test_UseCaseAnnouncement() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	filter := model.UseCaseFilterType{
		Actor:       model.UseCaseActorTypeCEM,
		UseCaseName: model.UseCaseNameTypeEVChargingSummary,
	}
	assert.True(s.T(), localEntity.HasUseCaseSupport(filter))
}
