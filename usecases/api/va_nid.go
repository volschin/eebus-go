package api

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
)

// Actor: Visualization Appliance
// UseCase: Node Identification
type VaNIDInterface interface {
	api.UseCaseInterface

	// Scenario 1: return the manufacturer data of an identifiable node.
	// Errors: ErrNoCompatibleEntity, ErrDataNotAvailable and others
	ManufacturerData(entity spineapi.EntityRemoteInterface) (ManufacturerData, error)
}
