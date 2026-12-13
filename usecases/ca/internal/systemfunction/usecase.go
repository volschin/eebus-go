package systemfunction

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/usecases/internal/hvacsystemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// SystemFunction implements the Configuration Appliance actor shared by the
// CRCSF, CRHSF and CDSF use cases, which differ in the HVAC system function
// and the data CDSF adds through an Extension
type SystemFunction struct {
	*hvacsystemfunction.SystemFunction
}

// Extension adapts the shared actor to a use case with another remote actor
// and additional data; nil hooks are skipped
type Extension = hvacsystemfunction.Extension

// New creates the shared actor, a nil ext keeps the HVAC room actor of CRCSF and CRHSF
func New(
	localEntity spineapi.EntityLocalInterface,
	eventCB api.EntityEventCallback,
	useCaseName model.UseCaseNameType,
	systemFunction model.HvacSystemFunctionTypeType,
	useCaseSupportEvent, operationModeEvent api.EventType,
	ext *Extension,
) *SystemFunction {
	return &SystemFunction{
		SystemFunction: hvacsystemfunction.New(
			localEntity,
			eventCB,
			model.UseCaseActorTypeConfigurationAppliance,
			true,
			useCaseName,
			systemFunction,
			useCaseSupportEvent,
			operationModeEvent,
			ext,
		),
	}
}
