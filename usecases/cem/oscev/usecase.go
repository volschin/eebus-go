package oscev

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/cem/internal/evlimit"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type OSCEV struct {
	*evlimit.EVLimit
}

var _ ucapi.CemOSCEVInterface = (*OSCEV)(nil)

// Add support for the Optimization of Self-Consumption during EV Charging (OSCEV) use case
// as a CEM actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewOSCEV(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *OSCEV {
	return &OSCEV{
		EVLimit: evlimit.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeOptimizationOfSelfConsumptionDuringEVCharging,
			model.LoadControlCategoryTypeRecommendation,
			model.ScopeTypeTypeSelfConsumption,
			false,
			UseCaseSupportUpdate,
			DataUpdateCurrentLimits,
			DataUpdateLimit,
		),
	}
}
