package opev

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/cem/internal/evlimit"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type OPEV struct {
	*evlimit.EVLimit
}

var _ ucapi.CemOPEVInterface = (*OPEV)(nil)

// Add support for the Overload Protection by EV Charging Current Curtailment (OPEV) use case
// as a CEM actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewOPEV(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *OPEV {
	return &OPEV{
		EVLimit: evlimit.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeOverloadProtectionByEVChargingCurrentCurtailment,
			model.LoadControlCategoryTypeObligation,
			model.ScopeTypeTypeOverloadProtection,
			true,
			UseCaseSupportUpdate,
			DataUpdateCurrentLimits,
			DataUpdateLimit,
		),
	}
}
