package api

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: Customer Energy Management
// UseCase: Time of Use Tariff
type CemTOUTInterface interface {
	api.UseCaseInterface

	// Scenario 1, 2 & 3

	// return the tiers a broker wrote for the tariff with the given scope, e.g. ScopeTypeTypeIncentiveTableEnConsWithPoETF;
	// ErrDataNotAvailable if the tariff is not supported or has no tiers yet
	IncentiveTableDescription(scope model.ScopeTypeType) (model.IncentiveTableDescriptionType, error)

	// return the slots a broker wrote for the tariff with the given scope;
	// ErrDataNotAvailable if the tariff is not supported or has no slots yet
	IncentiveTable(scope model.ScopeTypeType) (model.IncentiveTableType, error)

	// ask the responsible broker to update the tariff with the given scope (updateRequired),
	// reset once the broker wrote it; ErrDataNotAvailable if the tariff is not supported
	RequestIncentiveTableUpdate(scope model.ScopeTypeType) error
}
