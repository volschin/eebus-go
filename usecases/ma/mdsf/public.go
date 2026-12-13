package mdsf

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 2

// return whether an overrun affecting the DHW system function is active,
// returns ErrDataNotAvailable if no such data is (yet) available
func (e *MDSF) IsOverrunActive(entity spineapi.EntityRemoteInterface) (bool, error) {
	if !e.IsCompatibleEntityType(entity) {
		return false, api.ErrNoCompatibleEntity
	}

	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return false, err
	}

	systemFunctionId, err := e.SystemFunctionId(entity)
	if err != nil {
		return false, err
	}

	data, err := hvac.GetHvacSystemFunctionForId(systemFunctionId)
	if err != nil || data.IsOverrunActive == nil {
		return false, api.ErrDataNotAvailable
	}

	return *data.IsOverrunActive, nil
}

// return the status of the one-time DHW overrun,
// returns ErrDataNotAvailable if no such data is (yet) available
func (e *MDSF) OverrunStatus(entity spineapi.EntityRemoteInterface) (model.HvacOverrunStatusType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return "", api.ErrNoCompatibleEntity
	}

	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return "", err
	}

	overrunId, err := e.overrunId(entity)
	if err != nil {
		return "", err
	}

	data, err := hvac.GetHvacOverrunForId(overrunId)
	if err != nil || data.OverrunStatus == nil {
		return "", api.ErrDataNotAvailable
	}

	return *data.OverrunStatus, nil
}

// return the id of the one-time DHW overrun affecting the DHW system function
func (e *MDSF) overrunId(entity spineapi.EntityRemoteInterface) (model.HvacOverrunIdType, error) {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	systemFunctionId, err := e.SystemFunctionId(entity)
	if err != nil {
		return 0, err
	}

	descFilter := model.HvacOverrunDescriptionDataType{
		OverrunType: util.Ptr(model.HvacOverrunTypeTypeOneTimeDhw),
	}
	descriptions, err := hvac.GetHvacOverrunDescriptionsForFilter(descFilter)
	if err != nil {
		return 0, api.ErrDataNotAvailable
	}

	var overrunIds []model.HvacOverrunIdType
	for _, description := range descriptions {
		if description.OverrunId == nil {
			continue
		}

		for _, affectedId := range description.AffectedSystemFunctionId {
			if affectedId == systemFunctionId {
				overrunIds = append(overrunIds, *description.OverrunId)
				break
			}
		}
	}

	if len(overrunIds) != 1 {
		return 0, api.ErrDataNotAvailable
	}

	return overrunIds[0], nil
}
