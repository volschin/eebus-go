package client

import (
	"slices"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

type TimeSeries struct {
	*Feature

	*internal.TimeSeriesCommon
}

// Get a new TimeSeries features helper
//
// - The feature on the local entity has to be of role client
// - The feature on the remote entity has to be of role server
func NewTimeSeries(
	localEntity spineapi.EntityLocalInterface,
	remoteEntity spineapi.EntityRemoteInterface) (*TimeSeries, error) {
	feature, err := NewFeature(model.FeatureTypeTypeTimeSeries, localEntity, remoteEntity)
	if err != nil {
		return nil, err
	}

	t := &TimeSeries{
		Feature:          feature,
		TimeSeriesCommon: internal.NewRemoteTimeSeries(feature.featureRemote),
	}

	return t, nil
}

var _ api.TimeSeriesClientInterface = (*TimeSeries)(nil)

// request FunctionTypeTimeSeriesDescriptionListData from a remote entity
func (t *TimeSeries) RequestDescriptions(
	selector *model.TimeSeriesDescriptionListDataSelectorsType,
	elements *model.TimeSeriesDescriptionDataElementsType,
) (*model.MsgCounterType, error) {
	return t.requestData(model.FunctionTypeTimeSeriesDescriptionListData, selector, elements)
}

// request FunctionTypeTimeSeriesConstraintsListData from a remote entity
func (t *TimeSeries) RequestConstraints(
	selector *model.TimeSeriesConstraintsListDataSelectorsType,
	elements *model.TimeSeriesConstraintsDataElementsType,
) (*model.MsgCounterType, error) {
	return t.requestData(model.FunctionTypeTimeSeriesConstraintsListData, selector, elements)
}

// request FunctionTypeTimeSeriesListData from a remote device
func (t *TimeSeries) RequestData(
	selector *model.TimeSeriesListDataSelectorsType,
	elements *model.TimeSeriesDataElementsType,
) (*model.MsgCounterType, error) {
	return t.requestData(model.FunctionTypeTimeSeriesListData, selector, elements)
}

// write Time Series values, replacing the previous slots of the given series and keeping the other series
// returns an error if this failed
func (t *TimeSeries) WriteData(data []model.TimeSeriesDataType) (*model.MsgCounterType, error) {
	if len(data) == 0 {
		return nil, api.ErrMissingData
	}

	// the remote server feature must advertise write support
	function := model.FunctionTypeTimeSeriesListData
	operation := t.featureRemote.Operations()[function]
	if operation == nil || !operation.Write() {
		return nil, api.ErrOperationOnFunctionNotSupported
	}

	ids := make([]model.TimeSeriesIdType, 0, len(data))
	for _, series := range data {
		if series.TimeSeriesId == nil {
			return nil, api.ErrMissingData
		}
		ids = append(ids, *series.TimeSeriesId)
	}

	listData := &model.TimeSeriesListDataType{TimeSeriesData: data}
	cmd := model.CmdType{TimeSeriesListData: listData}

	// delete-add partial write, a write without filters replaces all series of the remote
	if operation.WritePartial() {
		cmd.Function = util.Ptr(function)
		for _, id := range ids {
			cmd.Filter = append(cmd.Filter, model.FilterType{
				CmdControl:                  &model.CmdControlType{Delete: &model.ElementTagType{}},
				TimeSeriesListDataSelectors: &model.TimeSeriesListDataSelectorsType{TimeSeriesId: util.Ptr(id)},
			})
		}
		cmd.Filter = append(cmd.Filter, *model.NewFilterTypePartial())

		return t.remoteDevice.Sender().Write(t.featureLocal.Address(), t.featureRemote.Address(), cmd)
	}

	// without partial writes the other series have to be sent along, which needs to know them
	cached, _ := t.featureRemote.DataCopy(function).(*model.TimeSeriesListDataType)
	if cached == nil {
		return nil, api.ErrDataNotAvailable
	}
	for _, series := range cached.TimeSeriesData {
		if series.TimeSeriesId == nil || !slices.Contains(ids, *series.TimeSeriesId) {
			listData.TimeSeriesData = append(listData.TimeSeriesData, series)
		}
	}

	return t.writeFullList(function, listData, cmd)
}
