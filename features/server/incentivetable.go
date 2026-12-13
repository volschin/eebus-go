package server

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type IncentiveTable struct {
	*Feature

	*internal.IncentiveTableCommon
}

func NewIncentiveTable(localEntity spineapi.EntityLocalInterface) (*IncentiveTable, error) {
	feature, err := NewFeature(model.FeatureTypeTypeIncentiveTable, localEntity)
	if err != nil {
		return nil, err
	}

	i := &IncentiveTable{
		Feature:              feature,
		IncentiveTableCommon: internal.NewLocalIncentiveTable(feature.featureLocal),
	}

	return i, nil
}

var _ api.IncentiveTableServerInterface = (*IncentiveTable)(nil)

// set the incentive table descriptions
func (i *IncentiveTable) SetDescriptions(data []model.IncentiveTableDescriptionType) {
	i.featureLocal.SetData(model.FunctionTypeIncentiveTableDescriptionData, &model.IncentiveTableDescriptionDataType{
		IncentiveTableDescription: data,
	})
}

// set the incentive table constraints
func (i *IncentiveTable) SetConstraints(data []model.IncentiveTableConstraintsType) {
	i.featureLocal.SetData(model.FunctionTypeIncentiveTableConstraintsData, &model.IncentiveTableConstraintsDataType{
		IncentiveTableConstraints: data,
	})
}
