package internal

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type StateInformationCommon struct {
	featureLocal  spineapi.FeatureLocalInterface
	featureRemote spineapi.FeatureRemoteInterface
}

func NewRemoteStateInformation(featureRemote spineapi.FeatureRemoteInterface) *StateInformationCommon {
	return &StateInformationCommon{
		featureRemote: featureRemote,
	}
}

var _ api.StateInformationCommonInterface = (*StateInformationCommon)(nil)

// return current state information data for a given filter
func (s *StateInformationCommon) GetDataForFilter(filter model.StateInformationDataType) ([]model.StateInformationDataType, error) {
	function := model.FunctionTypeStateInformationListData

	data, err := featureDataCopyOfType[model.StateInformationListDataType](s.featureLocal, s.featureRemote, function)
	if err != nil || data == nil || data.StateInformationData == nil {
		return nil, api.ErrDataNotAvailable
	}

	return searchFilterInList[model.StateInformationDataType](data.StateInformationData, filter), nil
}
