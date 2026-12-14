package evsoc

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// return the last known SoC of the connected EV
//
// only works with a current ISO15118-2 with VAS or ISO15118-20
// communication between EVSE and EV
//
// possible errors:
//   - ErrDataNotAvailable if no such measurement is (yet) available
//   - ErrDataInvalid if the measurement is marked as not usable
//   - and others
func (e *EVSOC) StateOfCharge(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurement(entity, model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypePercentage),
		CommodityType:   util.Ptr(model.CommodityTypeTypeElectricity),
		ScopeType:       util.Ptr(model.ScopeTypeTypeStateOfCharge),
	})
}

// return the nominal energy capacity of the connected EV battery in Wh,
// or ErrDataNotAvailable if the EV does not provide it (yet)
func (e *EVSOC) NominalCapacity(entity spineapi.EntityRemoteInterface) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	evElectricalConnection, err := client.NewElectricalConnection(e.LocalEntity, entity)
	if err != nil || evElectricalConnection == nil {
		return 0, err
	}

	result, err := evElectricalConnection.GetCharacteristicsForFilter(nominalCapacityFilter)
	if err != nil || len(result) == 0 || result[0].Value == nil {
		return 0, api.ErrDataNotAvailable
	}

	return result[0].Value.GetValue(), nil
}

// return the last known state of health of the connected EV battery in %, or ErrDataNotAvailable
// if it is not (yet) available, or ErrDataInvalid if it is marked as not usable
func (e *EVSOC) StateOfHealth(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurement(entity, model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypePercentage),
		ScopeType:       util.Ptr(model.ScopeTypeTypeStateOfHealth),
	})
}

// return the last known travel range of the connected EV in m, or ErrDataNotAvailable
// if it is not (yet) available, or ErrDataInvalid if it is marked as not usable
func (e *EVSOC) TravelRange(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.measurement(entity, model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeDistance),
		ScopeType:       util.Ptr(model.ScopeTypeTypeTravelRange),
	})
}

func (e *EVSOC) measurement(entity spineapi.EntityRemoteInterface, filter model.MeasurementDescriptionDataType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	evMeasurement, err := client.NewMeasurement(e.LocalEntity, entity)
	if err != nil || evMeasurement == nil {
		return 0, err
	}

	result, err := evMeasurement.GetDataForFilter(filter)
	if err != nil || len(result) == 0 || result[0].Value == nil {
		return 0, api.ErrDataNotAvailable
	}
	// a value state other than normal marks the value as not usable
	if result[0].ValueState != nil && *result[0].ValueState != model.MeasurementValueStateTypeNormal {
		return 0, api.ErrDataInvalid
	}

	return result[0].Value.GetValue(), nil
}
