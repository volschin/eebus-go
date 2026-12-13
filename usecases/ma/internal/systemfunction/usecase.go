package systemfunction

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/usecases/internal/hvacsystemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// SystemFunction implements the Monitoring Appliance actor shared by the
// MRCSF, MRHSF and MDSF use cases, which differ in the HVAC system function
// and the data MDSF adds through an Extension
type SystemFunction struct {
	*hvacsystemfunction.SystemFunction
}

// Extension adapts the shared actor to a use case with another remote actor
// and additional data; nil hooks are skipped
type Extension = hvacsystemfunction.Extension

// New creates the shared actor, a nil ext keeps the HVAC room actor of MRCSF and MRHSF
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
			model.UseCaseActorTypeMonitoringAppliance,
			false,
			useCaseName,
			systemFunction,
			useCaseSupportEvent,
			operationModeEvent,
			ext,
		),
	}
}
