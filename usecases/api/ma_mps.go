package api

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: Monitoring Appliance
// UseCase: Monitoring of PV String
type MaMPSInterface interface {
	api.UseCaseInterface

	// Scenario 1: return the DC power of the PV string entity, negative for production
	Power(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 2: return the DC current of the PV string entity, negative for production
	Current(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 3: return the DC voltage of the PV string entity
	Voltage(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 4: return the total DC energy of the PV string entity, negative for production
	Energy(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 5: return the insulation resistance of the PV string entity in Ohm
	InsulationResistance(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 5: return the panel tilt in degrees, 0 is horizontal and 90 vertical
	Tilt(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 5: return the panel azimuth in degrees, 0 is north, 90 east, 180 south, 270 west
	Azimuth(entity spineapi.EntityRemoteInterface) (float64, error)

	// Scenario 6: return the internal component temperature converted to the requested unit (degC, degF or K)
	Temperature(entity spineapi.EntityRemoteInterface, unit model.UnitOfMeasurementType) (float64, error)
}
