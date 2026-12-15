package api

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
)

// Actor: Monitoring Appliance
// UseCase: EV State Of Charge
type MaEVSOCInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the EVscurrent state of charge of the EV or an error it is unknown
	//
	// parameters:
	//   - entity: the entity of the EV
	StateOfCharge(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 2

	// return the nominal energy capacity of the EV battery in Wh
	//
	// parameters:
	//   - entity: the entity of the EV
	NominalCapacity(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 3

	// return the state of health of the EV battery in %
	//
	// parameters:
	//   - entity: the entity of the EV
	StateOfHealth(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 4

	// return the actual travel range of the EV in m
	//
	// parameters:
	//   - entity: the entity of the EV
	TravelRange(entity spineapi.EntityRemoteInterface) (float64, error)
}
