package poen

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/spine-go/model"
)

// shortcut: not in the spine-go model yet, move there when it is added
const useCaseName model.UseCaseNameType = "powerEnvelope"

// shortcut: not in the spine-go model yet, move there when it is added
const transmissionBrokerActor model.UseCaseActorType = "TransmissionBroker"

// shortcut: not in the spine-go model yet, move there when it is added
const fallbackConsumptionLimitCurve model.TimeSeriesTypeType = "fallbackConsumptionLimitCurve"

// shortcut: not in the spine-go model yet, move there when it is added
const fallbackProductionLimitCurve model.TimeSeriesTypeType = "fallbackProductionLimitCurve"

const (
	// Update of the list of remote entities supporting the Use Case
	// Use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "cem-poen-UseCaseSupportUpdate"

	// Scenario 1: the Transmission Broker wrote the active power consumption limit curves
	// Use `ConsumptionLimitCurve` to get the current data
	DataUpdateConsumptionLimitCurve api.EventType = "cem-poen-DataUpdateConsumptionLimitCurve"

	// Scenario 2: the Transmission Broker wrote the active power production limit curves
	// Use `ProductionLimitCurve` to get the current data
	DataUpdateProductionLimitCurve api.EventType = "cem-poen-DataUpdateProductionLimitCurve"

	// Scenario 3: the Transmission Broker wrote the fallback consumption limit curve
	// Use `FallbackConsumptionLimitCurve` to get the current data
	DataUpdateFallbackConsumptionLimitCurve api.EventType = "cem-poen-DataUpdateFallbackConsumptionLimitCurve"

	// Scenario 3: the Transmission Broker wrote the fallback production limit curve
	// Use `FallbackProductionLimitCurve` to get the current data
	DataUpdateFallbackProductionLimitCurve api.EventType = "cem-poen-DataUpdateFallbackProductionLimitCurve"

	// Scenario 3: the Transmission Broker requested to remove all slots of the fallback consumption limit curve
	// Use `SetFallbackConsumptionLimitCurve` to restore the pre-configured default curve
	FallbackConsumptionLimitCurveRemoved api.EventType = "cem-poen-FallbackConsumptionLimitCurveRemoved"

	// Scenario 3: the Transmission Broker requested to remove all slots of the fallback production limit curve
	// Use `SetFallbackProductionLimitCurve` to restore the pre-configured default curve
	FallbackProductionLimitCurveRemoved api.EventType = "cem-poen-FallbackProductionLimitCurveRemoved"
)
