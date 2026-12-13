package internal

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type BillCommon struct {
	featureRemote spineapi.FeatureRemoteInterface
}

func NewRemoteBill(featureRemote spineapi.FeatureRemoteInterface) *BillCommon {
	return &BillCommon{
		featureRemote: featureRemote,
	}
}

var _ api.BillCommonInterface = (*BillCommon)(nil)

// return the list of bill descriptions
func (b *BillCommon) GetBillDescriptions() ([]model.BillDescriptionDataType, error) {
	function := model.FunctionTypeBillDescriptionListData
	data, err := featureDataCopyOfType[model.BillDescriptionListDataType](nil, b.featureRemote, function)
	if err != nil || data == nil || len(data.BillDescriptionData) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return data.BillDescriptionData, nil
}

// return the list of bill constraints
func (b *BillCommon) GetBillConstraints() ([]model.BillConstraintsDataType, error) {
	function := model.FunctionTypeBillConstraintsListData
	data, err := featureDataCopyOfType[model.BillConstraintsListDataType](nil, b.featureRemote, function)
	if err != nil || data == nil || len(data.BillConstraintsData) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return data.BillConstraintsData, nil
}
