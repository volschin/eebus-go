package api

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: Configuration Appliance
// UseCase: Configuration of DHW Temperature
type CaCDTInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// return the current DHW temperature setpoints, values in degC
	//
	// parameters:
	//   - entity: the entity of the DHW circuit
	//
	// possible errors:
	//   - ErrDataNotAvailable if no such data is (yet) available
	//   - and others
	Setpoints(entity spineapi.EntityRemoteInterface) ([]Setpoint, error)

	// return the constraints for the DHW temperature setpoints, values in degC
	//
	// parameters:
	//   - entity: the entity of the DHW circuit
	//
	// possible errors:
	//   - ErrDataNotAvailable if no such data is (yet) available
	//   - and others
	SetpointConstraints(entity spineapi.EntityRemoteInterface) ([]SetpointConstraints, error)

	// write the DHW temperature setpoint for a DHW operation mode
	//
	// parameters:
	//   - entity: the entity of the DHW circuit
	//   - mode: the DHW operation mode the setpoint is used for (on, off or eco)
	//   - degC: the temperature setpoint in degree Celsius, converted to the unit announced by the DHW circuit
	//   - resultCB: optional write result callback. When provided, a successful result also triggers a setpoint read request.
	//
	// possible errors:
	//   - ErrNotSupported if the setpoint is not changeable or the mode is auto
	//   - ErrDataNotAvailable if the required data is not (yet) available
	//   - ErrDataInvalid if the value is outside the announced setpoint range
	//   - and others
	WriteSetpoint(
		entity spineapi.EntityRemoteInterface,
		mode HvacOperationModeType,
		degC float64,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)

	// write the DHW temperature setpoint by setpoint id, e.g. for a setpoint only used by the auto mode
	//
	// parameters:
	//   - entity: the entity of the DHW circuit
	//   - id: the setpoint id as returned by Setpoints
	//   - degC: the temperature setpoint in degree Celsius, converted to the unit announced by the DHW circuit
	//   - resultCB: optional write result callback. When provided, a successful result also triggers a setpoint read request.
	//
	// possible errors:
	//   - ErrNotSupported if the setpoint is not changeable
	//   - ErrDataNotAvailable if the setpoint is not related to the DHW system function or the required data is not (yet) available
	//   - ErrDataInvalid if the value is outside the announced setpoint range
	//   - and others
	WriteSetpointForId(
		entity spineapi.EntityRemoteInterface,
		id uint,
		degC float64,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)
}
