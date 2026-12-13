// Package measurement holds the measurement handling shared by the MGCP, MOB and MPC use cases
package measurement

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	internal "github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// subscribe to and request the electrical connection and measurement descriptions of a connected device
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

// the measurement description data of a device was updated
func DescriptionDataUpdate(localEntity spineapi.EntityLocalInterface, entity spineapi.EntityRemoteInterface) {
	if measurement, err := client.NewMeasurement(localEntity, entity); err == nil {
		// measurement descriptions received, now get the data
		if _, err := measurement.RequestData(nil, nil); err != nil {
			logging.Log().Debug("Error getting measurement list values:", err)
		}
	}
}

// return the momentary total active power
func Power(localEntity spineapi.EntityLocalInterface, entity spineapi.EntityRemoteInterface) (float64, error) {
	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypePower),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(model.ScopeTypeTypeACPowerTotal),
	}
	// acMeasuredPhases is optional for total active power, therefore we pass nil for validPhaseNameTypes
	data, err := internal.MeasurementPhaseSpecificDataForFilter(localEntity, entity, filter, model.EnergyDirectionTypeConsume, nil)
	if err != nil {
		return 0, err
	}

	if len(data) != 1 {
		return 0, api.ErrDataNotAvailable
	}

	for _, k := range data {
		// Return first element of map (instead of accessing phase mapping "abc" directly) because only 1 ("a", "b", "c") or 2 ("ab", "bc" "ac") phases may be connected
		return k, nil
	}
	// unreachable
	return 0, api.ErrDataNotAvailable
}

// return the momentary phase specific current
func CurrentPerPhase(localEntity spineapi.EntityLocalInterface, entity spineapi.EntityRemoteInterface) (map[model.ElectricalConnectionPhaseNameType]float64, error) {
	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeCurrent),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(model.ScopeTypeTypeACCurrent),
	}
	return internal.MeasurementPhaseSpecificDataForFilter(localEntity, entity, filter, model.EnergyDirectionTypeConsume, ucapi.PhaseNameMapping)
}

// return the phase specific voltage
func VoltagePerPhase(localEntity spineapi.EntityLocalInterface, entity spineapi.EntityRemoteInterface) (map[model.ElectricalConnectionPhaseNameType]float64, error) {
	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeVoltage),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(model.ScopeTypeTypeACVoltage),
	}
	validPhaseNames := append(ucapi.PhaseNameMapping, model.ElectricalConnectionPhaseNameTypeAb, model.ElectricalConnectionPhaseNameTypeAc, model.ElectricalConnectionPhaseNameTypeBc)
	return internal.MeasurementPhaseSpecificDataForFilter(localEntity, entity, filter, "", validPhaseNames)
}

// return the first electricity value of the measurement type and scope
func Value(
	localEntity spineapi.EntityLocalInterface,
	entity spineapi.EntityRemoteInterface,
	measurementType model.MeasurementTypeType,
	scope model.ScopeTypeType,
) (float64, error) {
	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(measurementType),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(scope),
	}
	return ValueForFilter(localEntity, entity, filter)
}

// return the first value matching the measurement description filter
func ValueForFilter(
	localEntity spineapi.EntityLocalInterface,
	entity spineapi.EntityRemoteInterface,
	filter model.MeasurementDescriptionDataType,
) (float64, error) {
	measurement, err := client.NewMeasurement(localEntity, entity)
	if err != nil || measurement == nil {
		return 0, err
	}

	result, err := measurement.GetDataForFilter(filter)
	if err != nil || len(result) == 0 || result[0].Value == nil {
		return 0, api.ErrDataNotAvailable
	}

	// if the value state is set and not normal, the value is not valid and should be ignored
	// therefore we return an error
	if result[0].ValueState != nil && *result[0].ValueState != model.MeasurementValueStateTypeNormal {
		return 0, api.ErrDataInvalid
	}

	return result[0].Value.GetValue(), nil
}
