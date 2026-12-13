package roomtemperature

import (
	"math"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// State returns the complete room-air temperature setpoint selected for CRHT.
// A setpoint referenced by several operation modes is considered once. The
// method deliberately fails closed when the remote cache is incomplete or
// when several distinct room-air temperature setpoints remain, because the
// client cannot safely choose one of them for a single-zone product model.
func (e *RoomTemperature) State(entity spineapi.EntityRemoteInterface) (ucapi.RoomHeatingSetpointState, error) {
	if e.systemFunction != model.HvacSystemFunctionTypeTypeHeating || !e.IsCompatibleEntityType(entity) {
		return ucapi.RoomHeatingSetpointState{}, api.ErrNoCompatibleEntity
	}

	ids, err := e.roomAirTemperatureSetpointIds(entity)
	if err != nil || len(ids) != 1 {
		return ucapi.RoomHeatingSetpointState{}, api.ErrDataNotAvailable
	}

	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return ucapi.RoomHeatingSetpointState{}, err
	}
	data, err := sp.GetSetpointForId(ids[0])
	if err != nil || data == nil || data.Value == nil {
		return ucapi.RoomHeatingSetpointState{}, api.ErrDataNotAvailable
	}
	constraints, err := sp.GetSetpointConstraintsForId(ids[0])
	if err != nil || constraints == nil || constraints.SetpointRangeMin == nil ||
		constraints.SetpointRangeMax == nil || constraints.SetpointStepSize == nil {
		return ucapi.RoomHeatingSetpointState{}, api.ErrDataNotAvailable
	}

	unit, err := e.setpointUnit(sp, ids[0])
	if err != nil {
		return ucapi.RoomHeatingSetpointState{}, err
	}
	value, _ := convertTemperature(data.Value.GetValue(), unit, model.UnitOfMeasurementTypedegC)
	minimum, _ := convertTemperature(constraints.SetpointRangeMin.GetValue(), unit, model.UnitOfMeasurementTypedegC)
	maximum, _ := convertTemperature(constraints.SetpointRangeMax.GetValue(), unit, model.UnitOfMeasurementTypedegC)
	step := temperatureStepToCelsius(constraints.SetpointStepSize.GetValue(), unit)
	if math.IsNaN(value) || math.IsInf(value, 0) ||
		math.IsNaN(minimum) || math.IsInf(minimum, 0) ||
		math.IsNaN(maximum) || math.IsInf(maximum, 0) ||
		math.IsNaN(step) || math.IsInf(step, 0) || step <= 0 || minimum > maximum {
		return ucapi.RoomHeatingSetpointState{}, api.ErrDataNotAvailable
	}

	return ucapi.RoomHeatingSetpointState{
		Id:           uint(ids[0]),
		Value:        value,
		MinValue:     minimum,
		MaxValue:     maximum,
		StepSize:     step,
		IsActive:     data.IsSetpointActive == nil || *data.IsSetpointActive,
		IsChangeable: data.IsSetpointChangeable == nil || *data.IsSetpointChangeable,
		IsWritable:   sp.IsSetpointListDataWritable(),
	}, nil
}

func (e *RoomTemperature) roomAirTemperatureSetpointIds(
	entity spineapi.EntityRemoteInterface,
) ([]model.SetpointIdType, error) {
	relatedIds, err := e.setpointIds(entity)
	if err != nil {
		return nil, err
	}
	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	ids := make([]model.SetpointIdType, 0, len(relatedIds))
	for _, id := range relatedIds {
		description, err := sp.GetSetpointDescriptionForId(id)
		if err != nil || description == nil || description.ScopeType == nil {
			return nil, api.ErrDataNotAvailable
		}
		if *description.ScopeType != model.ScopeTypeTypeRoomAirTemperature {
			continue
		}

		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, api.ErrDataNotAvailable
	}
	return ids, nil
}

// WriteRoomAirTemperatureSetpoint writes the single room-air temperature
// setpoint selected by State. Selection is independent of the current HVAC
// operation mode, so callers never have to alias auto or off to another mode.
// The write fails closed if the relation is ambiguous, the cached state is
// incomplete, the setpoint is read-only, or the value violates its range or
// step constraints.
func (e *RoomTemperature) WriteRoomAirTemperatureSetpoint(
	entity spineapi.EntityRemoteInterface,
	degC float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	state, err := e.State(entity)
	if err != nil {
		return nil, err
	}
	if !state.IsWritable || !state.IsChangeable {
		return nil, api.ErrNotSupported
	}
	if !roomHeatingSetpointValueFitsState(degC, state) {
		return nil, api.ErrDataInvalid
	}

	return e.writeSetpoint(entity, model.SetpointIdType(state.Id), degC, resultCB)
}

func roomHeatingSetpointValueFitsState(value float64, state ucapi.RoomHeatingSetpointState) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) ||
		value < state.MinValue || value > state.MaxValue || state.StepSize <= 0 {
		return false
	}
	steps := math.Round((value - state.MinValue) / state.StepSize)
	return math.Abs(state.MinValue+steps*state.StepSize-value) <= 1e-6
}
