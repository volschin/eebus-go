package client

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type StateInformation struct {
	*Feature

	*internal.StateInformationCommon
}

// Get a new StateInformation features helper (local feature role client, remote feature role server)
func NewStateInformation(
	localEntity spineapi.EntityLocalInterface,
	remoteEntity spineapi.EntityRemoteInterface) (*StateInformation, error) {
	feature, err := NewFeature(model.FeatureTypeTypeStateInformation, localEntity, remoteEntity)
	if err != nil {
		return nil, err
	}

	si := &StateInformation{
		Feature:                feature,
		StateInformationCommon: internal.NewRemoteStateInformation(feature.featureRemote),
	}

	return si, nil
}

var _ api.StateInformationClientInterface = (*StateInformation)(nil)

// request FunctionTypeStateInformationListData from a remote entity
func (s *StateInformation) RequestData(
	selector *model.StateInformationListDataSelectorsType,
	elements *model.StateInformationDataElementsType,
) (*model.MsgCounterType, error) {
	return s.requestData(model.FunctionTypeStateInformationListData, selector, elements)
}
