package api

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: Configuration Appliance
// UseCase: Configuration of Room Heating Temperature
type CaCRHTInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// State returns the complete room-air temperature setpoint selected for
	// room heating. Duplicate relation references to the same setpoint are
	// deduplicated. Missing fields or multiple distinct candidates fail closed.
	State(entity spineapi.EntityRemoteInterface) (RoomHeatingSetpointState, error)

	// WriteRoomAirTemperatureSetpoint writes the single relation-safe room-air
	// temperature setpoint selected by State, independent of operation mode.
	// Accepted device results trigger a setpoint refresh before resultCB runs.
	WriteRoomAirTemperatureSetpoint(
		entity spineapi.EntityRemoteInterface,
		degC float64,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)

	// return the current room heating temperature setpoints, values in degC
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//
	// possible errors:
	//   - ErrDataNotAvailable if no such data is (yet) available
	//   - and others
	Setpoints(entity spineapi.EntityRemoteInterface) ([]Setpoint, error)

	// return the constraints for the room heating temperature setpoints, values in degC
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//
	// possible errors:
	//   - ErrDataNotAvailable if no such data is (yet) available
	//   - and others
	SetpointConstraints(entity spineapi.EntityRemoteInterface) ([]SetpointConstraints, error)

	// write the room heating temperature setpoint for a heating operation mode
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//   - mode: the heating operation mode the setpoint is used for (on, off or eco)
	//   - degC: the temperature setpoint in degree Celsius, converted to the unit announced by the HVAC room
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

	// write the room heating temperature setpoint by setpoint id, e.g. for a setpoint only used by the auto mode
	//
	// parameters:
	//   - entity: the entity of the HVAC room
	//   - id: the setpoint id as returned by Setpoints
	//   - degC: the temperature setpoint in degree Celsius, converted to the unit announced by the HVAC room
	//
	// possible errors:
	//   - ErrNotSupported if the setpoint is not changeable
	//   - ErrDataNotAvailable if the setpoint is not related to the heating system function or the required data is not (yet) available
	//   - ErrDataInvalid if the value is outside the announced setpoint range
	//   - and others
	WriteSetpointForId(
		entity spineapi.EntityRemoteInterface,
		id uint,
		degC float64,
		resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	) (*model.MsgCounterType, error)
}
