// Package inverter holds the measurement handling shared by the VABD and VAPD use cases
package inverter

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// subscribe to and request the electrical connection and measurement descriptions of a connected inverter
func Connected(localEntity spineapi.EntityLocalInterface, entity spineapi.EntityRemoteInterface) {
	if electricalConnection, err := client.NewElectricalConnection(localEntity, entity); err == nil {
		if !electricalConnection.HasSubscription() {
			if _, err := electricalConnection.Subscribe(); err != nil {
				logging.Log().Error(err)
			}
		}

		// get electrical connection parameter
		if _, err := electricalConnection.RequestDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}

		if _, err := electricalConnection.RequestParameterDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}

	if measurement, err := client.NewMeasurement(localEntity, entity); err == nil {
		if !measurement.HasSubscription() {
			if _, err := measurement.Subscribe(); err != nil {
				logging.Log().Error(err)
			}
		}

		// get measurement parameters
		if _, err := measurement.RequestDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}

		if _, err := measurement.RequestConstraints(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the measurement description data of an inverter was updated
func MeasurementDescriptionDataUpdate(localEntity spineapi.EntityLocalInterface, entity spineapi.EntityRemoteInterface) {
	if measurement, err := client.NewMeasurement(localEntity, entity); err == nil {
		// measurement descriptions received, now get the data
		if _, err := measurement.RequestData(nil, nil); err != nil {
			logging.Log().Debug("Error getting measurement list values:", err)
		}
	}
}

// return the first measurement value matching the filter
func MeasurementValue(
	localEntity spineapi.EntityLocalInterface,
	entity spineapi.EntityRemoteInterface,
	filter model.MeasurementDescriptionDataType,
) (float64, error) {
	if entity == nil {
		return 0, api.ErrDeviceDisconnected
	}

	measurementF, err := client.NewMeasurement(localEntity, entity)
	if err != nil {
		return 0, api.ErrFunctionNotSupported
	}

	result, err := measurementF.GetDataForFilter(filter)
	if err != nil || len(result) == 0 || result[0].Value == nil {
		return 0, api.ErrDataNotAvailable
	}
	// a value state other than normal marks the value as not usable
	if result[0].ValueState != nil && *result[0].ValueState != model.MeasurementValueStateTypeNormal {
		return 0, api.ErrDataInvalid
	}

	return result[0].Value.GetValue(), nil
}
