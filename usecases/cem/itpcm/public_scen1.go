package itpcm

import (
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// [ITPCM-031MAX_SIMUL_CYCLES]
func (e *ITPCM) SimulationCyclesMax(entity spineapi.EntityRemoteInterface) (uint, error) {
	value, err := e.keyValue(entity, model.DeviceConfigurationKeyNameTypeIncentivesSimulationCyclesMax, model.DeviceConfigurationKeyValueTypeTypeInteger)
	if err != nil {
		return 0, err
	}

	if value.Integer == nil || *value.Integer < 0 {
		return 0, api.ErrDataInvalid
	}

	return uint(*value.Integer), nil
}

// [ITPCM-030CONCURRENT_SIMUL]
func (e *ITPCM) SimulationConcurrent(entity spineapi.EntityRemoteInterface) (bool, error) {
	value, err := e.keyValue(entity, model.DeviceConfigurationKeyNameTypeIncentivesSimulationConcurrent, model.DeviceConfigurationKeyValueTypeTypeBoolean)
	if err != nil {
		return false, err
	}

	if value.Boolean == nil {
		return false, api.ErrDataInvalid
	}

	return *value.Boolean, nil
}

// [ITPCM-005TIMEOUT_IT_REQUEST]
func (e *ITPCM) TimeoutIncentiveRequest(entity spineapi.EntityRemoteInterface) (time.Duration, error) {
	return e.durationKeyValue(entity, model.DeviceConfigurationKeyNameTypeIncentivesTimeoutIncentiveRequest)
}

// [ITPCM-008WAIT_IT_MODIFIABLE]
func (e *ITPCM) WaitIncentiveWriteable(entity spineapi.EntityRemoteInterface) (time.Duration, error) {
	return e.durationKeyValue(entity, model.DeviceConfigurationKeyNameTypeIncentivesWaitIncentiveWriteable)
}

func (e *ITPCM) durationKeyValue(entity spineapi.EntityRemoteInterface, key model.DeviceConfigurationKeyNameType) (time.Duration, error) {
	value, err := e.keyValue(entity, key, model.DeviceConfigurationKeyValueTypeTypeDuration)
	if err != nil {
		return 0, err
	}

	if value.Duration == nil {
		return 0, api.ErrDataInvalid
	}

	return value.Duration.GetTimeDuration()
}

// return the value of a device configuration key with the given value type
func (e *ITPCM) keyValue(
	entity spineapi.EntityRemoteInterface,
	key model.DeviceConfigurationKeyNameType,
	valueType model.DeviceConfigurationKeyValueTypeType,
) (*model.DeviceConfigurationKeyValueValueType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity)
	if err != nil {
		return nil, api.ErrDataNotAvailable
	}

	filter := model.DeviceConfigurationKeyValueDescriptionDataType{
		KeyName:   util.Ptr(key),
		ValueType: util.Ptr(valueType),
	}
	data, err := deviceConfiguration.GetKeyValueDataForFilter(filter)
	if err != nil || data == nil || data.Value == nil {
		return nil, api.ErrDataNotAvailable
	}

	return data.Value, nil
}
