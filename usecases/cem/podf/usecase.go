package podf

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

type PODF struct {
	*usecase.UseCaseBase
}

var _ ucapi.CemPODFInterface = (*PODF)(nil)

// Add support for the Power Demand Forecast (PODF) use case as a CEM actor;
// if Limitation of Power Consumption (LPC) or Production (LPP) will be supported, add them first
func NewPODF(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *PODF {
	validActorTypes := []model.UseCaseActorType{
		model.UseCaseActorTypeEnergyBroker,
		model.UseCaseActorTypeTransmissionBroker,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeTimeSeries},
		},
		{
			Scenario:       model.UseCaseScenarioSupportType(2),
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeElectricalConnection},
		},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeCEM,
		model.UseCaseNameTypePowerDemandForecast,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		nil,
		true,
	)

	return &PODF{UseCaseBase: usecase}
}

func (e *PODF) AddFeatures() error {
	f := e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeTimeSeriesDescriptionListData, true, false)
	f.AddFunctionType(model.FunctionTypeTimeSeriesListData, true, false)

	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return err
	}

	description := forecastFilter
	description.TimeSeriesWriteable = util.Ptr(false)
	description.Unit = util.Ptr(model.UnitOfMeasurementTypeW)
	if ts.AddDescription(description) == nil {
		return errors.New("failed to add time series description")
	}

	f = e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeElectricalConnectionCharacteristicListData, true, false)

	ec, err := server.NewElectricalConnection(e.LocalEntity)
	if err != nil {
		return err
	}

	electricalConnectionId := internal.GetElectricalConnectionId(e.LocalEntity)
	measurementId := internal.GetPowerTotalMeasurementId(e.LocalEntity)
	parameterId := internal.GetParameterIdForACPowerTotalMeasurement(e.LocalEntity, electricalConnectionId, measurementId)

	for _, characteristicType := range []model.ElectricalConnectionCharacteristicTypeType{
		model.ElectricalConnectionCharacteristicTypeTypeContractualConsumptionNominalMax,
		model.ElectricalConnectionCharacteristicTypeTypeContractualProductionNominalMax,
	} {
		// LPC and LPP provide the same value, PODF 2.5.1/2.5.2 require them to be equal
		if data, err := ec.GetCharacteristicsForFilter(characteristicFilter(characteristicType)); err == nil && len(data) > 0 {
			continue
		}

		characteristic := characteristicFilter(characteristicType)
		characteristic.ElectricalConnectionId = util.Ptr(electricalConnectionId)
		characteristic.ParameterId = util.Ptr(parameterId)
		characteristic.Unit = util.Ptr(model.UnitOfMeasurementTypeW)
		if _, err := ec.AddCharacteristic(characteristic); err != nil {
			return err
		}
	}

	return nil
}
