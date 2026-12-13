package lpp

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/eg/internal/powerlimit"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type LPP struct {
	*usecase.UseCaseBase

	pl *powerlimit.PowerLimit
}

var _ ucapi.EgLPPInterface = (*LPP)(nil)

// Add support for the Limitation of Power Production (LPP) use case
// as a Energy Guard actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewLPP(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *LPP {
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeCEM,
		model.EntityTypeTypeEVSE,
		model.EntityTypeTypeInverter,
		model.EntityTypeTypeSmartEnergyAppliance,
		model.EntityTypeTypeSubMeterElectricity,
	}

	pl := powerlimit.New(
		localEntity,
		eventCB,
		model.UseCaseNameTypeLimitationOfPowerProduction,
		model.EnergyDirectionTypeProduce,
		validEntityTypes,
		powerlimit.Events{
			UseCaseSupportUpdate:    UseCaseSupportUpdate,
			Limit:                   DataUpdateLimit,
			FailsafeLimit:           DataUpdateFailsafeProductionActivePowerLimit,
			FailsafeDurationMinimum: DataUpdateFailsafeDurationMinimum,
			Heartbeat:               DataUpdateHeartbeat,
			NominalMax:              DataUpdatePowerProductionNominalMax,
		},
	)

	return &LPP{UseCaseBase: pl.UseCaseBase, pl: pl}
}

// ProductionLimit forwards to the shared powerlimit implementation
func (e *LPP) ProductionLimit(entity spineapi.EntityRemoteInterface) (ucapi.LoadLimit, error) {
	return e.pl.Limit(entity)
}

// WriteProductionLimit forwards to the shared powerlimit implementation
func (e *LPP) WriteProductionLimit(
	entity spineapi.EntityRemoteInterface,
	limit ucapi.LoadLimit,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.pl.WriteLimit(entity, limit, resultCB)
}

// FailsafeProductionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPP) FailsafeProductionActivePowerLimit(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.pl.FailsafeActivePowerLimit(entity)
}

// WriteFailsafeProductionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPP) WriteFailsafeProductionActivePowerLimit(entity spineapi.EntityRemoteInterface, value float64, resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType)) (*model.MsgCounterType, error) {
	return e.pl.WriteFailsafeActivePowerLimit(entity, value, resultCB)
}

// ProductionNominalMax forwards to the shared powerlimit implementation
func (e *LPP) ProductionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.pl.NominalMax(entity)
}

// HandleEvent forwards to the shared powerlimit implementation
func (e *LPP) HandleEvent(payload spineapi.EventPayload) {
	e.pl.HandleEvent(payload)
}

// AddFeatures forwards to the shared powerlimit implementation
func (e *LPP) AddFeatures() error {
	return e.pl.AddFeatures()
}

// FailsafeDurationMinimum forwards to the shared powerlimit implementation
func (e *LPP) FailsafeDurationMinimum(entity spineapi.EntityRemoteInterface) (time.Duration, error) {
	return e.pl.FailsafeDurationMinimum(entity)
}

// WriteFailsafeDurationMinimum forwards to the shared powerlimit implementation
func (e *LPP) WriteFailsafeDurationMinimum(entity spineapi.EntityRemoteInterface, duration time.Duration, resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType)) (*model.MsgCounterType, error) {
	return e.pl.WriteFailsafeDurationMinimum(entity, duration, resultCB)
}

// StartHeartbeat forwards to the shared powerlimit implementation
func (e *LPP) StartHeartbeat() {
	e.pl.StartHeartbeat()
}

// StopHeartbeat forwards to the shared powerlimit implementation
func (e *LPP) StopHeartbeat() {
	e.pl.StopHeartbeat()
}

// IsHeartbeatWithinDuration forwards to the shared powerlimit implementation
func (e *LPP) IsHeartbeatWithinDuration(entity spineapi.EntityRemoteInterface) bool {
	return e.pl.IsHeartbeatWithinDuration(entity)
}
