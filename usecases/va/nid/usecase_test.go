package nid

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *VaNIDSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *VaNIDSuite) Test_AddFeatures_DeviceClassificationClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeDeviceClassification, model.RoleTypeClient))
}

func (s *VaNIDSuite) Test_UseCaseAnnouncement() {
	localDevice := s.service.LocalDevice()
	nodeMgmt := localDevice.NodeManagement()
	data, ok := nodeMgmt.DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)

	var found bool
	for _, info := range data.UseCaseInformation {
		if info.Actor == nil || *info.Actor != model.UseCaseActorTypeVisualizationAppliance {
			continue
		}
		for _, support := range info.UseCaseSupport {
			if support.UseCaseName == nil || *support.UseCaseName != model.UseCaseNameTypeNodeIdentification {
				continue
			}
			found = true
			assert.Equal(s.T(), model.SpecificationVersionType("1.0.0"), *support.UseCaseVersion)
			assert.Equal(s.T(), []model.UseCaseScenarioSupportType{1}, support.ScenarioSupport)
		}
	}
	assert.True(s.T(), found)
}
