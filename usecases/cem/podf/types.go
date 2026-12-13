package podf

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/spine-go/model"
)

const (
	// Update of the list of remote entities supporting the Use Case
	// Use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "cem-podf-UseCaseSupportUpdate"
)

// shortcut: not in the spine-go model yet, move there when it is added
const useCaseName model.UseCaseNameType = "powerDemandForecast"

// shortcut: not in the spine-go model yet, move there when it is added
const useCaseActorTypeTransmissionBroker model.UseCaseActorType = "TransmissionBroker"
