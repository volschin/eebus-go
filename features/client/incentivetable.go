package client

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

type IncentiveTable struct {
	*Feature

	*internal.IncentiveTableCommon
}

// Get a new IncentiveTable features helper
//
// - The feature on the local entity has to be of role client
// - The feature on the remote entity has to be of role server
func NewIncentiveTable(
	localEntity spineapi.EntityLocalInterface,
	remoteEntity spineapi.EntityRemoteInterface) (*IncentiveTable, error) {
	feature, err := NewFeature(model.FeatureTypeTypeIncentiveTable, localEntity, remoteEntity)
	if err != nil {
		return nil, err
	}

	i := &IncentiveTable{
		Feature:              feature,
		IncentiveTableCommon: internal.NewRemoteIncentiveTable(feature.featureRemote),
	}

	return i, nil
}

var _ api.IncentiveTableClientInterface = (*IncentiveTable)(nil)

// request FunctionTypeIncentiveTableDescriptionData from a remote entity
func (i *IncentiveTable) RequestDescriptions() (*model.MsgCounterType, error) {
	return i.requestData(model.FunctionTypeIncentiveTableDescriptionData, nil, nil)
}

// request FunctionTypeIncentiveTableConstraintsData from a remote entity
func (i *IncentiveTable) RequestConstraints() (*model.MsgCounterType, error) {
	return i.requestData(model.FunctionTypeIncentiveTableConstraintsData, nil, nil)
}

// request FunctionTypeIncentiveTableData from a remote entity
func (i *IncentiveTable) RequestValues() (*model.MsgCounterType, error) {
	return i.requestData(model.FunctionTypeIncentiveTableData, nil, nil)
}

// write incentivetable descriptions
// returns an error if this failed
func (i *IncentiveTable) WriteDescriptions(data []model.IncentiveTableDescriptionType) (*model.MsgCounterType, error) {
	if len(data) == 0 {
		return nil, api.ErrMissingData
	}

	// the remote server feature must advertise write support
	if op := i.featureRemote.Operations()[model.FunctionTypeIncentiveTableDescriptionData]; op == nil || !op.Write() {
		return nil, api.ErrOperationOnFunctionNotSupported
	}

	cmd := model.CmdType{
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: data,
		},
	}

	return i.remoteDevice.Sender().Write(i.featureLocal.Address(), i.featureRemote.Address(), cmd)
}

// write the description of a single tariff, replacing its previous tiers with a delete-add partial write
func (i *IncentiveTable) WriteTariffDescription(data model.IncentiveTableDescriptionType) (*model.MsgCounterType, error) {
	if data.TariffDescription == nil || data.TariffDescription.TariffId == nil {
		return nil, api.ErrMissingData
	}

	function := model.FunctionTypeIncentiveTableDescriptionData
	if op := i.featureRemote.Operations()[function]; op == nil || !op.WritePartial() {
		return nil, api.ErrOperationOnFunctionNotSupported
	}

	cmd := model.CmdType{
		Function: util.Ptr(function),
		Filter: []model.FilterType{
			{
				CmdControl: &model.CmdControlType{Delete: &model.ElementTagType{}},
				IncentiveTableDescriptionDataSelectors: &model.IncentiveTableDescriptionDataSelectorsType{
					TariffDescription: &model.TariffDescriptionListDataSelectorsType{
						TariffId: data.TariffDescription.TariffId,
					},
				},
			},
			*model.NewFilterTypePartial(),
		},
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: []model.IncentiveTableDescriptionType{data},
		},
	}

	return i.remoteDevice.Sender().Write(i.featureLocal.Address(), i.featureRemote.Address(), cmd)
}

// write the slots of a single tariff, replacing its previous slots with a delete-add partial write
func (i *IncentiveTable) WriteTariffValues(data model.IncentiveTableType) (*model.MsgCounterType, error) {
	if data.Tariff == nil || data.Tariff.TariffId == nil {
		return nil, api.ErrMissingData
	}

	function := model.FunctionTypeIncentiveTableData
	if op := i.featureRemote.Operations()[function]; op == nil || !op.WritePartial() {
		return nil, api.ErrOperationOnFunctionNotSupported
	}

	cmd := model.CmdType{
		Function: util.Ptr(function),
		Filter: []model.FilterType{
			{
				CmdControl: &model.CmdControlType{Delete: &model.ElementTagType{}},
				IncentiveTableDataSelectors: &model.IncentiveTableDataSelectorsType{
					Tariff: &model.TariffListDataSelectorsType{
						TariffId: data.Tariff.TariffId,
					},
				},
			},
			*model.NewFilterTypePartial(),
		},
		IncentiveTableData: &model.IncentiveTableDataType{
			IncentiveTable: []model.IncentiveTableType{data},
		},
	}

	return i.remoteDevice.Sender().Write(i.featureLocal.Address(), i.featureRemote.Address(), cmd)
}

// write incentivetable descriptions
// returns an error if this failed
func (i *IncentiveTable) WriteValues(data []model.IncentiveTableType) (*model.MsgCounterType, error) {
	if len(data) == 0 {
		return nil, api.ErrMissingData
	}

	// the remote server feature must advertise write support
	if op := i.featureRemote.Operations()[model.FunctionTypeIncentiveTableData]; op == nil || !op.Write() {
		return nil, api.ErrOperationOnFunctionNotSupported
	}

	cmd := model.CmdType{
		IncentiveTableData: &model.IncentiveTableDataType{
			IncentiveTable: data,
		},
	}

	return i.remoteDevice.Sender().Write(i.featureLocal.Address(), i.featureRemote.Address(), cmd)
}
