package lpc

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/eg/internal/powerlimit"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type LPC struct {
	*usecase.UseCaseBase

	pl *powerlimit.PowerLimit
}

var _ ucapi.EgLPCInterface = (*LPC)(nil)

// Add support for the Limitation of Power Consumption (LPC) use case
// as a Energy Guard actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewLPC(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *LPC {
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeBatterySystem,
		model.EntityTypeTypeCEM,
		model.EntityTypeTypeCompressor,
		model.EntityTypeTypeEVSE,
		model.EntityTypeTypeHeatPumpAppliance,
		model.EntityTypeTypeInverter,
		model.EntityTypeTypeSmartEnergyAppliance,
		model.EntityTypeTypeSubMeterElectricity,
	}

	pl := powerlimit.New(
		localEntity,
		eventCB,
		model.UseCaseNameTypeLimitationOfPowerConsumption,
		model.EnergyDirectionTypeConsume,
		validEntityTypes,
		powerlimit.Events{
			UseCaseSupportUpdate:    UseCaseSupportUpdate,
			Limit:                   DataUpdateLimit,
			FailsafeLimit:           DataUpdateFailsafeConsumptionActivePowerLimit,
			FailsafeDurationMinimum: DataUpdateFailsafeDurationMinimum,
			Heartbeat:               DataUpdateHeartbeat,
			NominalMax:              DataUpdatePowerConsumptionNominalMax,
		},
	)

	return &LPC{UseCaseBase: pl.UseCaseBase, pl: pl}
}

// ConsumptionLimit forwards to the shared powerlimit implementation
func (e *LPC) ConsumptionLimit(entity spineapi.EntityRemoteInterface) (ucapi.LoadLimit, error) {
	return e.pl.Limit(entity)
}

// WriteConsumptionLimit forwards to the shared powerlimit implementation
func (e *LPC) WriteConsumptionLimit(
	entity spineapi.EntityRemoteInterface,
	limit ucapi.LoadLimit,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.pl.WriteLimit(entity, limit, resultCB)
}

// FailsafeConsumptionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPC) FailsafeConsumptionActivePowerLimit(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.pl.FailsafeActivePowerLimit(entity)
}

// WriteFailsafeConsumptionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPC) WriteFailsafeConsumptionActivePowerLimit(entity spineapi.EntityRemoteInterface, value float64, resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType)) (*model.MsgCounterType, error) {
	return e.pl.WriteFailsafeActivePowerLimit(entity, value, resultCB)
}

// ConsumptionNominalMax forwards to the shared powerlimit implementation
func (e *LPC) ConsumptionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.pl.NominalMax(entity)
}

// HandleEvent forwards to the shared powerlimit implementation
func (e *LPC) HandleEvent(payload spineapi.EventPayload) {
	e.pl.HandleEvent(payload)
}

// AddFeatures forwards to the shared powerlimit implementation
func (e *LPC) AddFeatures() error {
	return e.pl.AddFeatures()
}

// FailsafeDurationMinimum forwards to the shared powerlimit implementation
func (e *LPC) FailsafeDurationMinimum(entity spineapi.EntityRemoteInterface) (time.Duration, error) {
	return e.pl.FailsafeDurationMinimum(entity)
}

// WriteFailsafeDurationMinimum forwards to the shared powerlimit implementation
func (e *LPC) WriteFailsafeDurationMinimum(entity spineapi.EntityRemoteInterface, duration time.Duration, resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType)) (*model.MsgCounterType, error) {
	return e.pl.WriteFailsafeDurationMinimum(entity, duration, resultCB)
}

// StartHeartbeat forwards to the shared powerlimit implementation
func (e *LPC) StartHeartbeat() {
	e.pl.StartHeartbeat()
}

// StopHeartbeat forwards to the shared powerlimit implementation
func (e *LPC) StopHeartbeat() {
	e.pl.StopHeartbeat()
}

// IsHeartbeatWithinDuration forwards to the shared powerlimit implementation
func (e *LPC) IsHeartbeatWithinDuration(entity spineapi.EntityRemoteInterface) bool {
	return e.pl.IsHeartbeatWithinDuration(entity)
}
