package server

import (
	"errors"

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

func NewTimeSeries(localEntity spineapi.EntityLocalInterface) (*TimeSeries, error) {
	feature, err := NewFeature(model.FeatureTypeTypeTimeSeries, localEntity)
	if err != nil {
		return nil, err
	}

	t := &TimeSeries{
		Feature:          feature,
		TimeSeriesCommon: internal.NewLocalTimeSeries(feature.featureLocal),
	}

	return t, nil
}

var _ api.TimeSeriesServerInterface = (*TimeSeries)(nil)

// Add a new description data set without timeSeriesId and return the new timeSeriesId,
// or nil if the data set could not be added
func (t *TimeSeries) AddDescription(
	description model.TimeSeriesDescriptionDataType,
) *model.TimeSeriesIdType {
	if description.TimeSeriesId != nil {
		return nil
	}

	data, err := t.GetDescriptionsForFilter(model.TimeSeriesDescriptionDataType{})
	if err != nil {
		data = []model.TimeSeriesDescriptionDataType{}
	}

	maxId := model.TimeSeriesIdType(0)

	for _, item := range data {
		if item.TimeSeriesId != nil && *item.TimeSeriesId >= maxId {
			maxId = *item.TimeSeriesId + 1
		}
	}

	timeSeriesId := util.Ptr(maxId)
	description.TimeSeriesId = timeSeriesId

	partial := model.NewFilterTypePartial()
	datalist := &model.TimeSeriesDescriptionListDataType{
		TimeSeriesDescriptionData: []model.TimeSeriesDescriptionDataType{description},
	}

	if err := t.featureLocal.UpdateData(model.FunctionTypeTimeSeriesDescriptionListData, datalist, partial, nil); err != nil {
		return nil
	}

	return timeSeriesId
}

// Set or update the constraints data set of a timeSeriesId
func (t *TimeSeries) UpdateConstraints(data model.TimeSeriesConstraintsDataType) error {
	if data.TimeSeriesId == nil {
		return api.ErrMissingData
	}

	partial := model.NewFilterTypePartial()
	datalist := &model.TimeSeriesConstraintsListDataType{
		TimeSeriesConstraintsData: []model.TimeSeriesConstraintsDataType{data},
	}

	if err := t.featureLocal.UpdateData(model.FunctionTypeTimeSeriesConstraintsListData, datalist, partial, nil); err != nil {
		return errors.New(err.String())
	}

	return nil
}

// Replace the data set of data.TimeSeriesId, including all of its slots
func (t *TimeSeries) UpdateDataForId(data model.TimeSeriesDataType) error {
	if data.TimeSeriesId == nil {
		return api.ErrMissingData
	}

	if desc, err := t.GetDescriptionsForFilter(model.TimeSeriesDescriptionDataType{TimeSeriesId: data.TimeSeriesId}); err != nil || len(desc) == 0 {
		return api.ErrDataNotAvailable
	}

	partial := model.NewFilterTypePartial()
	datalist := &model.TimeSeriesListDataType{
		TimeSeriesData: []model.TimeSeriesDataType{data},
	}

	// delete the old slots first, a merge would keep slots the new data no longer has
	deleteFilter := &model.FilterType{
		TimeSeriesListDataSelectors: &model.TimeSeriesListDataSelectorsType{
			TimeSeriesId: data.TimeSeriesId,
		},
	}

	if err := t.featureLocal.UpdateData(model.FunctionTypeTimeSeriesListData, datalist, partial, deleteFilter); err != nil {
		return errors.New(err.String())
	}

	return nil
}
