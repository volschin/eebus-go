package client

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

type Bill struct {
	*Feature

	*internal.BillCommon
}

// Get a new Bill features helper
// the local feature has to be of role client, the remote feature of role server
func NewBill(
	localEntity spineapi.EntityLocalInterface,
	remoteEntity spineapi.EntityRemoteInterface) (*Bill, error) {
	feature, err := NewFeature(model.FeatureTypeTypeBill, localEntity, remoteEntity)
	if err != nil {
		return nil, err
	}

	b := &Bill{
		Feature:    feature,
		BillCommon: internal.NewRemoteBill(feature.featureRemote),
	}

	return b, nil
}

var _ api.BillClientInterface = (*Bill)(nil)

// request FunctionTypeBillDescriptionListData from a remote entity
func (b *Bill) RequestBillDescriptions(
	selector *model.BillDescriptionListDataSelectorsType,
	elements *model.BillDescriptionDataElementsType,
) (*model.MsgCounterType, error) {
	return b.requestData(model.FunctionTypeBillDescriptionListData, selector, elements)
}

// request FunctionTypeBillConstraintsListData from a remote entity
func (b *Bill) RequestBillConstraints(
	selector *model.BillConstraintsListDataSelectorsType,
	elements *model.BillConstraintsDataElementsType,
) (*model.MsgCounterType, error) {
	return b.requestData(model.FunctionTypeBillConstraintsListData, selector, elements)
}

// request FunctionTypeBillListData from a remote entity
func (b *Bill) RequestBillData(
	selector *model.BillListDataSelectorsType,
	elements *model.BillDataElementsType,
) (*model.MsgCounterType, error) {
	return b.requestData(model.FunctionTypeBillListData, selector, elements)
}

// write bill data with a partial write
// returns an error if this failed
func (b *Bill) WriteBillData(data []model.BillDataType) (*model.MsgCounterType, error) {
	if len(data) == 0 {
		return nil, api.ErrMissingData
	}

	// the remote server feature must advertise write support
	operation := b.featureRemote.Operations()[model.FunctionTypeBillListData]
	if operation == nil || !operation.Write() {
		return nil, api.ErrOperationOnFunctionNotSupported
	}

	// always partial, with no full write fallback: EVCS TS 3.2.1.2.1 and 3.4.1.3 require partial
	// write on billListData, and a full write would replace the other bills of the server
	cmd := model.CmdType{
		Function: util.Ptr(model.FunctionTypeBillListData),
		Filter:   []model.FilterType{*model.NewFilterTypePartial()},
		BillListData: &model.BillListDataType{
			BillData: data,
		},
	}

	return b.remoteDevice.Sender().Write(b.featureLocal.Address(), b.featureRemote.Address(), cmd)
}
