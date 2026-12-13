package internal_test

import (
	"testing"

	"github.com/evcc-io/eebus-go/features/internal"
	shipmocks "github.com/evcc-io/ship-go/mocks"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestStateInformation_GetDataForFilter(t *testing.T) {
	mockWriter := shipmocks.NewShipConnectionDataWriterInterface(t)
	mockWriter.EXPECT().WriteShipMessageWithPayload(mock.Anything).Return().Maybe()

	_, remoteEntity := setupFeatures(t, mockWriter, []featureFunctions{
		{
			featureType: model.FeatureTypeTypeStateInformation,
			functions:   []model.FunctionType{model.FunctionTypeStateInformationListData},
		},
	})

	remoteFeature := remoteEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeStateInformation, model.RoleTypeServer)
	assert.NotNil(t, remoteFeature)
	sut := internal.NewRemoteStateInformation(remoteFeature)

	filter := model.StateInformationDataType{IsActive: util.Ptr(true)}
	data, err := sut.GetDataForFilter(filter)
	assert.NotNil(t, err)
	assert.Nil(t, data)

	fData := &model.StateInformationListDataType{
		StateInformationData: []model.StateInformationDataType{
			{
				StateInformationId: util.Ptr(model.StateInformationIdType(1)),
				StateInformation:   util.Ptr(model.StateInformationTypeMppt),
				IsActive:           util.Ptr(true),
			},
			{
				StateInformationId: util.Ptr(model.StateInformationIdType(2)),
				StateInformation:   util.Ptr(model.StateInformationTypeGridFault),
				IsActive:           util.Ptr(false),
			},
		},
	}
	_, _ = remoteFeature.UpdateData(true, model.FunctionTypeStateInformationListData, fData, nil, nil)

	data, err = sut.GetDataForFilter(filter)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(data))
	assert.Equal(t, model.StateInformationTypeMppt, *data[0].StateInformation)
}
