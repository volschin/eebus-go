package api

import (
	"github.com/evcc-io/eebus-go/api"
)

// Actor: Customer Energy Manager
// UseCase: Power Demand Forecast
type CemPODFInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the active power forecast of the building at the grid connection point
	PowerForecast() ([]PowerForecastSlot, error)

	// set the active power forecast, it has to start now, cover at least the next 6 hours
	// and end within 48 hours, without gaps between slots
	SetPowerForecast(slots []PowerForecastSlot) error

	// Scenario 2

	// return the nominal maximum active power the building may consume due to the contract
	ContractualConsumptionNominalMax() (float64, error)

	// set the nominal maximum active power in W the building may consume due to the contract
	SetContractualConsumptionNominalMax(value float64) error

	// return the nominal maximum active power the building may produce due to the contract
	ContractualProductionNominalMax() (float64, error)

	// set the nominal maximum active power in W the building may produce due to the contract
	SetContractualProductionNominalMax(value float64) error
}
