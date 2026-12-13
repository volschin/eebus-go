package roomtemperature

import (
	"math"
	"slices"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 1

// return the current room temperature setpoints of the HVAC room entity in degC,
// returns ErrDataNotAvailable if no such data is (yet) available
func (e *RoomTemperature) Setpoints(entity spineapi.EntityRemoteInterface) ([]ucapi.Setpoint, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	setpointIds, err := e.setpointIds(entity)
	if err != nil {
		return nil, err
	}

	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	setpoints := make([]ucapi.Setpoint, 0)
	for _, id := range setpointIds {
		data, err := sp.GetSetpointForId(id)
		if err != nil {
			continue
		}

		unit, err := e.setpointUnit(sp, id)
		if err != nil {
			continue
		}

		setpoint := ucapi.Setpoint{
			Id: uint(id),
			// if absent, the setpoint is active and changeable
			IsActive:       data.IsSetpointActive == nil || *data.IsSetpointActive,
			IsChangeable:   data.IsSetpointChangeable == nil || *data.IsSetpointChangeable,
			OperationModes: e.operationModesForSetpoint(entity, id),
		}
		if data.Value != nil {
			setpoint.Value, _ = convertTemperature(data.Value.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.ValueMin != nil {
			setpoint.MinValue, _ = convertTemperature(data.ValueMin.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.ValueMax != nil {
			setpoint.MaxValue, _ = convertTemperature(data.ValueMax.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}

		setpoints = append(setpoints, setpoint)
	}

	if len(setpoints) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return setpoints, nil
}

// return the constraints for the room temperature setpoints in degC,
// returns ErrDataNotAvailable if no such data is (yet) available
func (e *RoomTemperature) SetpointConstraints(entity spineapi.EntityRemoteInterface) ([]ucapi.SetpointConstraints, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	setpointIds, err := e.setpointIds(entity)
	if err != nil {
		return nil, err
	}

	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	constraints := make([]ucapi.SetpointConstraints, 0)
	for _, id := range setpointIds {
		data, err := sp.GetSetpointConstraintsForId(id)
		if err != nil {
			continue
		}

		unit, err := e.setpointUnit(sp, id)
		if err != nil {
			continue
		}

		constraint := ucapi.SetpointConstraints{
			Id: uint(id),
		}
		if data.SetpointRangeMin != nil {
			constraint.MinValue, _ = convertTemperature(data.SetpointRangeMin.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.SetpointRangeMax != nil {
			constraint.MaxValue, _ = convertTemperature(data.SetpointRangeMax.GetValue(), unit, model.UnitOfMeasurementTypedegC)
		}
		if data.SetpointStepSize != nil {
			constraint.StepSize = temperatureStepToCelsius(data.SetpointStepSize.GetValue(), unit)
		}

		constraints = append(constraints, constraint)
	}

	if len(constraints) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return constraints, nil
}

// write the room temperature setpoint in degree Celsius for an operation
// mode (on, off or eco), returns ErrNotSupported if it is not changeable.
//
// The returned message counter and the resultCB let the caller observe the
// device result: a non-zero ResultData.ErrorNumber signals a rejected write.
func (e *RoomTemperature) WriteSetpoint(
	entity spineapi.EntityRemoteInterface,
	mode ucapi.HvacOperationModeType,
	degC float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	// the setpoints of the "auto" mode are controlled by a timetable of the device
	if mode == ucapi.HvacOperationModeTypeAuto {
		return nil, api.ErrNotSupported
	}

	setpointId, err := e.setpointIdForMode(entity, mode)
	if err != nil {
		return nil, err
	}

	return e.writeSetpoint(entity, setpointId, degC, resultCB)
}

// write the room temperature setpoint in degree Celsius by setpoint id,
// e.g. for a setpoint only used by the auto mode
func (e *RoomTemperature) WriteSetpointForId(
	entity spineapi.EntityRemoteInterface,
	id uint,
	degC float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	setpointIds, err := e.setpointIds(entity)
	if err != nil {
		return nil, err
	}

	setpointId := model.SetpointIdType(id)
	if !slices.Contains(setpointIds, setpointId) {
		return nil, api.ErrDataNotAvailable
	}

	return e.writeSetpoint(entity, setpointId, degC, resultCB)
}

func (e *RoomTemperature) writeSetpoint(
	entity spineapi.EntityRemoteInterface,
	setpointId model.SetpointIdType,
	degC float64,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	sp, err := client.NewSetpoint(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	// A description can arrive before the list containing the changeability flag.
	current, err := sp.GetSetpointDataForFilter(model.SetpointDataType{SetpointId: &setpointId})
	if err != nil || len(current) != 1 {
		return nil, api.ErrDataNotAvailable
	}
	if current[0].IsSetpointChangeable != nil && !*current[0].IsSetpointChangeable {
		return nil, api.ErrNotSupported
	}

	unit, err := e.setpointUnit(sp, setpointId)
	if err != nil {
		return nil, err
	}

	value, err := convertTemperature(degC, model.UnitOfMeasurementTypedegC, unit)
	if err != nil {
		return nil, err
	}

	constraints, err := sp.GetSetpointConstraintsForFilter(model.SetpointConstraintsDataType{SetpointId: &setpointId})
	if err != nil || len(constraints) != 1 {
		return nil, api.ErrDataNotAvailable
	}
	minimum, maximum := constraints[0].SetpointRangeMin, constraints[0].SetpointRangeMax
	if minimum == nil || minimum.Number == nil || maximum == nil || maximum.Number == nil {
		return nil, api.ErrDataNotAvailable
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value < minimum.GetValue() || value > maximum.GetValue() {
		return nil, api.ErrDataInvalid
	}

	data := []model.SetpointDataType{
		{
			SetpointId: util.Ptr(setpointId),
			Value:      model.NewScaledNumberType(value),
		},
	}

	msgCounter, err := sp.WriteSetpointListData(data, nil, nil)
	if err != nil {
		return msgCounter, err
	}
	return msgCounter, registerSetpointResultCallback(sp, msgCounter, resultCB)
}

type setpointResultHandler interface {
	AddResponseCallback(model.MsgCounterType, func(spineapi.ResponseMessage)) error
	RequestSetpoints(
		*model.SetpointListDataSelectorsType,
		*model.SetpointDataElementsType,
	) (*model.MsgCounterType, error)
}

// registerSetpointResultCallback refreshes the setpoint cache after an
// accepted result and before forwarding that result to the caller.
func registerSetpointResultCallback(
	sp setpointResultHandler,
	msgCounter *model.MsgCounterType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) error {
	if sp == nil || msgCounter == nil {
		return api.ErrDataInvalid
	}

	// Read back the value the device accepted, which may have been rounded.
	cb := func(msg spineapi.ResponseMessage) {
		if response, ok := msg.Data.(*model.ResultDataType); ok {
			if response.ErrorNumber == nil || *response.ErrorNumber == model.ErrorNumberTypeNoError {
				_, _ = sp.RequestSetpoints(nil, nil)
			}
			if resultCB != nil {
				resultCB(*response, *msgCounter)
			}
		}
	}
	return sp.AddResponseCallback(*msgCounter, cb)
}

// return the ids of the setpoints related to the system function
func (e *RoomTemperature) setpointIds(entity spineapi.EntityRemoteInterface) ([]model.SetpointIdType, error) {
	relations, err := e.setpointRelations(entity)
	if err != nil {
		return nil, err
	}

	// a setpoint may be related to several operation modes, list it once
	var ids []model.SetpointIdType
	for _, relation := range relations {
		for _, id := range relation.SetpointId {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}

	if len(ids) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	return ids, nil
}

// return the id of the setpoint related to the given operation mode
func (e *RoomTemperature) setpointIdForMode(
	entity spineapi.EntityRemoteInterface,
	mode ucapi.HvacOperationModeType,
) (model.SetpointIdType, error) {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	modeFilter := model.HvacOperationModeDescriptionDataType{
		OperationModeType: util.Ptr(model.HvacOperationModeTypeType(mode)),
	}
	modeDescriptions, err := hvac.GetHvacOperationModeDescriptionsForFilter(modeFilter)
	if err != nil {
		return 0, api.ErrDataNotAvailable
	}

	relations, err := e.setpointRelations(entity)
	if err != nil {
		return 0, err
	}

	// Modes sharing a type must agree on one target within this system function.
	var target *model.SetpointIdType
	for _, desc := range modeDescriptions {
		for _, relation := range relations {
			if desc.OperationModeId == nil || relation.OperationModeId == nil ||
				*relation.OperationModeId != *desc.OperationModeId {
				continue
			}
			for _, id := range relation.SetpointId {
				if target != nil && *target != id {
					return 0, api.ErrDataNotAvailable
				}
				target = &id
			}
		}
	}
	if target == nil {
		return 0, api.ErrDataNotAvailable
	}
	return *target, nil
}

// return the types of the operation modes related to the given setpoint
func (e *RoomTemperature) operationModesForSetpoint(
	entity spineapi.EntityRemoteInterface,
	id model.SetpointIdType,
) []ucapi.HvacOperationModeType {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return nil
	}

	relations, err := e.setpointRelations(entity)
	if err != nil {
		return nil
	}

	var modes []ucapi.HvacOperationModeType
	for _, relation := range relations {
		if relation.OperationModeId == nil || !slices.Contains(relation.SetpointId, id) {
			continue
		}

		filter := model.HvacOperationModeDescriptionDataType{
			OperationModeId: relation.OperationModeId,
		}
		descs, err := hvac.GetHvacOperationModeDescriptionsForFilter(filter)
		if err != nil || len(descs) == 0 || descs[0].OperationModeType == nil {
			continue
		}

		modes = append(modes, ucapi.HvacOperationModeType(*descs[0].OperationModeType))
	}

	return modes
}

// return the setpoint relations of the system function
func (e *RoomTemperature) setpointRelations(
	entity spineapi.EntityRemoteInterface,
) ([]model.HvacSystemFunctionSetpointRelationDataType, error) {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	descFilter := model.HvacSystemFunctionDescriptionDataType{
		SystemFunctionType: util.Ptr(e.systemFunction),
	}
	descriptions, err := hvac.GetHvacSystemFunctionDescriptionsForFilter(descFilter)
	// fail closed on an ambiguous result so the wrong system function is never controlled
	if err != nil || len(descriptions) != 1 || descriptions[0].SystemFunctionId == nil {
		return nil, api.ErrDataNotAvailable
	}

	relationFilter := model.HvacSystemFunctionSetpointRelationDataType{
		SystemFunctionId: descriptions[0].SystemFunctionId,
	}

	return hvac.GetHvacSystemFunctionSetpointRelationsForFilter(relationFilter)
}

// return the announced unit of a setpoint, one of degC, degF or K
func (e *RoomTemperature) setpointUnit(sp *client.Setpoint, id model.SetpointIdType) (model.UnitOfMeasurementType, error) {
	desc, err := sp.GetSetpointDescriptionForId(id)
	if err != nil || desc == nil {
		return "", api.ErrDataNotAvailable
	}

	// Some heating gateways omit the unit on room-air setpoints.
	if desc.Unit == nil {
		if e.systemFunction == model.HvacSystemFunctionTypeTypeHeating && desc.ScopeType != nil && *desc.ScopeType == model.ScopeTypeTypeRoomAirTemperature {
			return model.UnitOfMeasurementTypedegC, nil
		}
		return "", api.ErrDataNotAvailable
	}
	switch *desc.Unit {
	case model.UnitOfMeasurementTypedegC, model.UnitOfMeasurementTypedegF, model.UnitOfMeasurementTypeK:
		return *desc.Unit, nil
	default:
		return "", api.ErrDataInvalid
	}
}

// convertTemperature converts a temperature value between degC, degF and K
func convertTemperature(value float64, from, to model.UnitOfMeasurementType) (float64, error) {
	var celsius float64
	switch from {
	case model.UnitOfMeasurementTypedegC:
		celsius = value
	case model.UnitOfMeasurementTypedegF:
		celsius = (value - 32) * 5 / 9
	case model.UnitOfMeasurementTypeK:
		celsius = value - 273.15
	default:
		return 0, api.ErrNotSupported
	}

	switch to {
	case model.UnitOfMeasurementTypedegC:
		return celsius, nil
	case model.UnitOfMeasurementTypedegF:
		return celsius*9/5 + 32, nil
	case model.UnitOfMeasurementTypeK:
		return celsius + 273.15, nil
	default:
		return 0, api.ErrNotSupported
	}
}

// temperatureStepToCelsius converts a temperature difference to degC
func temperatureStepToCelsius(step float64, unit model.UnitOfMeasurementType) float64 {
	if unit == model.UnitOfMeasurementTypedegF {
		return step * 5 / 9
	}
	return step
}
