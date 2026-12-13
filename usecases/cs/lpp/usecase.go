package lpp

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/cs/internal/powerlimit"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type LPP struct {
	*usecase.UseCaseBase

	pl *powerlimit.PowerLimit
}

var _ ucapi.CsLPPInterface = (*LPP)(nil)

// Add support for the Limitation of Power Production (LPP) use case
// as a Controllable System actor
//
// Note: if the Monitoring of Power Consumption (MPC) or Monitoring of Grid Connection Point (MGCP) will be supported, add them first
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
//   - nominalMax: Support the recommended scenario 4. Without it only scenarios 1 to 3 are announced
//     and ProductionNominalMax and SetProductionNominalMax return an error
func NewLPP(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback, nominalMax bool) *LPP {
	pl := powerlimit.New(localEntity, eventCB, powerlimit.Config{
		Name:                               "LPP",
		UseCase:                            model.UseCaseNameTypeLimitationOfPowerProduction,
		Direction:                          model.EnergyDirectionTypeProduce,
		FailsafeLimitKey:                   model.DeviceConfigurationKeyNameTypeFailsafeProductionActivePowerLimit,
		PowerNominalMax:                    model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax,
		ContractualNominalMax:              model.ElectricalConnectionCharacteristicTypeTypeContractualProductionNominalMax,
		NoNominalMax:                       !nominalMax,
		UseCaseSupportUpdate:               UseCaseSupportUpdate,
		DataUpdateLimit:                    DataUpdateLimit,
		LimitWriteApprovalRequired:         LimitWriteApprovalRequired,
		ConfigurationWriteApprovalRequired: ConfigurationWriteApprovalRequired,
		DataUpdateFailsafeLimit:            DataUpdateFailsafeProductionActivePowerLimit,
		DataUpdateFailsafeDurationMinimum:  DataUpdateFailsafeDurationMinimum,
		DataUpdateHeartbeat:                DataUpdateHeartbeat,
	})

	return &LPP{UseCaseBase: pl.UseCaseBase, pl: pl}
}

func (e *LPP) AddFeatures() error {
	return e.pl.AddFeatures()
}

// handle SPINE events
func (e *LPP) HandleEvent(payload spineapi.EventPayload) {
	e.pl.HandleEvent(payload)
}

// Scenario 1

// return the current production limit data
func (e *LPP) ProductionLimit() (ucapi.LoadLimit, error) {
	return e.pl.Limit()
}

// set the current production limit data
func (e *LPP) SetProductionLimit(limit ucapi.LoadLimit) error {
	return e.pl.SetLimit(limit)
}

// return the currently pending incoming production write limits
func (e *LPP) PendingProductionLimits() map[model.MsgCounterType]ucapi.LoadLimit {
	return e.pl.PendingLimits()
}

// accept or deny an incoming production write limit
//
// use PendingProductionLimits to get the list of currently pending requests
func (e *LPP) ApproveOrDenyProductionLimit(msgCounter model.MsgCounterType, approve bool, reason string) {
	e.pl.ApproveOrDenyLimit(msgCounter, approve, reason)
}

// Scenario 2

// return Failsafe limit for the produced active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPP) FailsafeProductionActivePowerLimit() (float64, bool, error) {
	return e.pl.FailsafeActivePowerLimit()
}

// set Failsafe limit for the produced active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPP) SetFailsafeProductionActivePowerLimit(value float64, changeable bool) error {
	return e.pl.SetFailsafeActivePowerLimit(value, changeable)
}

// return minimum time the Controllable System remains in "failsafe state" unless conditions
// specified in this Use Case permit leaving the "failsafe state"
func (e *LPP) FailsafeDurationMinimum() (time.Duration, bool, error) {
	return e.pl.FailsafeDurationMinimum()
}

// set minimum time the Controllable System remains in "failsafe state" (2h to 24h);
// changeable marks whether the client service may change it
func (e *LPP) SetFailsafeDurationMinimum(duration time.Duration, changeable bool) error {
	return e.pl.SetFailsafeDurationMinimum(duration, changeable)
}

// return the currently pending incoming device configuration writes
func (e *LPP) PendingDeviceConfigurations() map[model.MsgCounterType][]ucapi.PendingDeviceConfiguration {
	return e.pl.PendingDeviceConfigurations()
}

// accept or deny an incoming device configuration write;
// use PendingDeviceConfigurations to get the list of currently pending requests
func (e *LPP) ApproveOrDenyDeviceConfiguration(msgCounter model.MsgCounterType, approve bool, reason string) {
	e.pl.ApproveOrDenyDeviceConfiguration(msgCounter, approve, reason)
}

// Scenario 3

// start sending heartbeat from the local entity supporting this usecase;
// the heartbeat is started by default when a non 0 timeout is set in the service configuration
func (e *LPP) StartHeartbeat() {
	e.pl.StartHeartbeat()
}

// stop sending heartbeat from the local entity supporting this usecase
func (e *LPP) StopHeartbeat() {
	e.pl.StopHeartbeat()
}

// return whether the last heartbeat was received within the heartbeat timeout
func (e *LPP) IsHeartbeatWithinDuration() bool {
	return e.pl.IsHeartbeatWithinDuration()
}

// Scenario 4

// return nominal maximum active (real) power the Controllable System is allowed to produce.
func (e *LPP) ProductionNominalMax() (float64, error) {
	return e.pl.NominalMax()
}

// set nominal maximum active (real) power the Controllable System is allowed to produce.
func (e *LPP) SetProductionNominalMax(value float64) error {
	return e.pl.SetNominalMax(value)
}
