package api

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: CEM
// UseCase: Control of Battery
type CemCOBInterface interface {
	api.UseCaseInterface

	// Scenario 1 & 2

	// return the power setpoint in W (passive sign convention) for scope batteryAcPower,
	// batteryDcPower (control mode "power") or pccPower (control mode "pcc")
	PowerSetpoint(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (LoadLimit, error)

	// return the constraints in W of the power setpoint for the scope
	PowerSetpointConstraints(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (SetpointConstraints, error)

	// write the power setpoint for the scope, IsChangeable is ignored; returns ErrNotSupported
	// if it is not changeable and ErrDataInvalid if the value violates the constraints
	WritePowerSetpoint(
		entity spineapi.EntityRemoteInterface,
		scope model.ScopeTypeType,
		setpoint LoadLimit,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)

	// Scenario 2, 3 & 4

	// return the value in W of a max (dis)charge power, default power or failsafe setpoint key
	PowerConfiguration(entity spineapi.EntityRemoteInterface, key model.DeviceConfigurationKeyNameType) (float64, error)

	// write a max (dis)charge power (>= 0) or failsafe setpoint in W,
	// returns ErrNotSupported for the read-only default powers
	WritePowerConfiguration(
		entity spineapi.EntityRemoteInterface,
		key model.DeviceConfigurationKeyNameType,
		value float64,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)

	// Scenario 3

	// return the active control mode and whether the CEM may change it
	ActiveControlMode(entity spineapi.EntityRemoteInterface) (BatteryControlModeType, bool, error)

	// write the active control mode power or pcc; after a reconnect the inverter evaluates
	// other writes only after a heartbeat and this write
	WriteActiveControlMode(
		entity spineapi.EntityRemoteInterface,
		mode BatteryControlModeType,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)

	// Scenario 4

	// return the minimum time the inverter remains in "failsafe state"
	FailsafeDurationMinimum(entity spineapi.EntityRemoteInterface) (time.Duration, error)

	// write the failsafe duration minimum, between 2h and 24h
	WriteFailsafeDurationMinimum(
		entity spineapi.EntityRemoteInterface,
		duration time.Duration,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)

	// Scenario 5

	// start sending heartbeat from the local entity supporting this usecase
	StartHeartbeat()

	// stop sending heartbeat from the local entity supporting this usecase
	StopHeartbeat()

	// check whether a heartbeat was received within the last 2 minutes
	IsHeartbeatWithinDuration(entity spineapi.EntityRemoteInterface) bool
}
