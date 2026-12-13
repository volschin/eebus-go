package tout

import (
	"slices"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	"github.com/evcc-io/spine-go/model"
)

// Scenario 1, 2 & 3

func (e *TOUT) tariffForScope(scope model.ScopeTypeType) (tariff, *server.IncentiveTable, error) {
	for _, t := range e.tariffs {
		if t.scope == scope {
			it, err := server.NewIncentiveTable(e.LocalEntity)
			return t, it, err
		}
	}
	return tariff{}, nil, api.ErrDataNotAvailable
}

// return the tiers a broker wrote for the tariff with the given scope
func (e *TOUT) IncentiveTableDescription(scope model.ScopeTypeType) (model.IncentiveTableDescriptionType, error) {
	t, it, err := e.tariffForScope(scope)
	if err != nil {
		return model.IncentiveTableDescriptionType{}, err
	}

	descriptions, err := it.GetDescriptionsForFilter(model.TariffDescriptionDataType{TariffId: &t.id})
	if err != nil || len(descriptions) == 0 || len(descriptions[0].Tier) == 0 {
		return model.IncentiveTableDescriptionType{}, api.ErrDataNotAvailable
	}

	return descriptions[0], nil
}

// return the slots a broker wrote for the tariff with the given scope
func (e *TOUT) IncentiveTable(scope model.ScopeTypeType) (model.IncentiveTableType, error) {
	t, it, err := e.tariffForScope(scope)
	if err != nil {
		return model.IncentiveTableType{}, err
	}

	tables, err := it.GetData()
	if err != nil {
		return model.IncentiveTableType{}, err
	}

	for _, table := range tables {
		if table.Tariff != nil && table.Tariff.TariffId != nil && *table.Tariff.TariffId == t.id && len(table.IncentiveSlot) > 0 {
			return table, nil
		}
	}

	return model.IncentiveTableType{}, api.ErrDataNotAvailable
}

// ask the responsible broker to update the tariff with the given scope, [TOUT-016], [TOUT-026], [TOUT-036]
func (e *TOUT) RequestIncentiveTableUpdate(scope model.ScopeTypeType) error {
	t, it, err := e.tariffForScope(scope)
	if err != nil {
		return err
	}

	e.mux.Lock()
	defer e.mux.Unlock()

	descriptions, err := it.GetDescriptionsForFilter(model.TariffDescriptionDataType{})
	if err != nil {
		return err
	}

	index := slices.IndexFunc(descriptions, func(d model.IncentiveTableDescriptionType) bool {
		return *d.TariffDescription.TariffId == t.id
	})
	if index < 0 {
		return api.ErrDataNotAvailable
	}

	setUpdateRequired(&descriptions[index], true)
	it.SetDescriptions(descriptions)

	return nil
}
