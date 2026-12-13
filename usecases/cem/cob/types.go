package cob

import "github.com/evcc-io/eebus-go/api"

const (
	// Update of the list of remote entities supporting the Use Case
	UseCaseSupportUpdate api.EventType = "cem-cob-UseCaseSupportUpdate"

	// Battery AC/DC or PCC power setpoint data updated, use `PowerSetpoint`
	DataUpdatePowerSetpoint api.EventType = "cem-cob-DataUpdatePowerSetpoint"

	// Power setpoint constraints updated, use `PowerSetpointConstraints`
	DataUpdatePowerSetpointConstraints api.EventType = "cem-cob-DataUpdatePowerSetpointConstraints"

	// Max (dis)charge power, default power or failsafe setpoint updated, use `PowerConfiguration`
	DataUpdatePowerConfiguration api.EventType = "cem-cob-DataUpdatePowerConfiguration"

	// Active control mode updated, use `ActiveControlMode`
	DataUpdateActiveControlMode api.EventType = "cem-cob-DataUpdateActiveControlMode"

	// Failsafe duration minimum updated, use `FailsafeDurationMinimum`
	DataUpdateFailsafeDurationMinimum api.EventType = "cem-cob-DataUpdateFailsafeDurationMinimum"

	// Heartbeat of the inverter received
	DataUpdateHeartbeat api.EventType = "cem-cob-DataUpdateHeartbeat"
)
