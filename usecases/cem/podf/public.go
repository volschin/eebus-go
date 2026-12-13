package podf

import (
	"errors"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

var forecastFilter = model.TimeSeriesDescriptionDataType{
	TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypePlan),
	ScopeType:      util.Ptr(model.ScopeTypeTypeActivePowerForecast),
}

func characteristicFilter(characteristicType model.ElectricalConnectionCharacteristicTypeType) model.ElectricalConnectionCharacteristicDataType {
	return model.ElectricalConnectionCharacteristicDataType{
		CharacteristicContext: util.Ptr(model.ElectricalConnectionCharacteristicContextTypeEntity),
		CharacteristicType:    util.Ptr(characteristicType),
	}
}

// Scenario 1

// return the active power forecast of the building at the grid connection point
func (e *PODF) PowerForecast() ([]ucapi.PowerForecastSlot, error) {
	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return nil, err
	}

	data, err := ts.GetDataForFilter(forecastFilter)
	if err != nil || len(data) == 0 || len(data[0].TimeSeriesSlot) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	slots := make([]ucapi.PowerForecastSlot, 0, len(data[0].TimeSeriesSlot))
	for _, item := range data[0].TimeSeriesSlot {
		if item.TimePeriod == nil || item.TimePeriod.StartTime == nil || item.Duration == nil || item.Value == nil {
			return nil, api.ErrDataInvalid
		}

		start, err := item.TimePeriod.StartTime.GetTime()
		if err != nil {
			return nil, api.ErrDataInvalid
		}

		duration, err := item.Duration.GetTimeDuration()
		if err != nil {
			return nil, api.ErrDataInvalid
		}

		slot := ucapi.PowerForecastSlot{
			Start:    start,
			Duration: duration,
			Value:    item.Value.GetValue(),
		}
		if item.MinValue != nil {
			slot.MinValue = util.Ptr(item.MinValue.GetValue())
		}
		if item.MaxValue != nil {
			slot.MaxValue = util.Ptr(item.MaxValue.GetValue())
		}

		slots = append(slots, slot)
	}

	return slots, nil
}

// set the active power forecast, it has to start now, cover at least the next 6 hours
// and end within 48 hours, without gaps between slots
func (e *PODF) SetPowerForecast(slots []ucapi.PowerForecastSlot) error {
	if err := validatePowerForecast(slots, time.Now()); err != nil {
		return err
	}

	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return err
	}

	desc, err := ts.GetDescriptionsForFilter(forecastFilter)
	if err != nil || len(desc) == 0 {
		return api.ErrDataNotAvailable
	}

	data := model.TimeSeriesDataType{
		TimeSeriesId:   desc[0].TimeSeriesId,
		TimeSeriesSlot: make([]model.TimeSeriesSlotType, 0, len(slots)),
	}
	for index, slot := range slots {
		item := model.TimeSeriesSlotType{
			TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(index)), //nolint:gosec // disable G115
			TimePeriod: &model.TimePeriodType{
				StartTime: model.NewAbsoluteOrRelativeTimeTypeFromTime(slot.Start),
			},
			Duration: model.NewDurationType(slot.Duration),
			Value:    model.NewScaledNumberType(slot.Value),
		}
		if slot.MinValue != nil {
			item.MinValue = model.NewScaledNumberType(*slot.MinValue)
		}
		if slot.MaxValue != nil {
			item.MaxValue = model.NewScaledNumberType(*slot.MaxValue)
		}

		data.TimeSeriesSlot = append(data.TimeSeriesSlot, item)
	}

	return ts.UpdateDataForId(data)
}

// PODF 2.2.2, 2.2.3 and Table 19 rules for the forecast curve
func validatePowerForecast(slots []ucapi.PowerForecastSlot, now time.Time) error {
	if len(slots) == 0 {
		return errors.New("forecast has no slots")
	}

	if slots[0].Start.After(now) || !slots[0].Start.Add(slots[0].Duration).After(now) {
		return errors.New("first slot has to contain the current time")
	}

	for index, slot := range slots {
		if slot.Duration <= 0 {
			return errors.New("slot duration has to be greater than zero")
		}

		if index > 0 && !slot.Start.Equal(slots[index-1].Start.Add(slots[index-1].Duration)) {
			return errors.New("slots must not have gaps or overlaps")
		}

		if slot.MinValue != nil && *slot.MinValue > slot.Value {
			return errors.New("slot min value has to be smaller or equal to the value")
		}

		if slot.MaxValue != nil && *slot.MaxValue < slot.Value {
			return errors.New("slot max value has to be greater or equal to the value")
		}
	}

	last := slots[len(slots)-1]
	end := last.Start.Add(last.Duration)

	if end.Before(now.Add(6 * time.Hour)) {
		return errors.New("forecast has to cover at least the next 6 hours")
	}

	if end.After(now.Add(48 * time.Hour)) {
		return errors.New("forecast has to end within 48 hours")
	}

	return nil
}

// Scenario 2

// return the nominal maximum active power the building may consume due to the contract
func (e *PODF) ContractualConsumptionNominalMax() (float64, error) {
	return e.nominalMax(model.ElectricalConnectionCharacteristicTypeTypeContractualConsumptionNominalMax)
}

// set the nominal maximum active power in W the building may consume due to the contract
func (e *PODF) SetContractualConsumptionNominalMax(value float64) error {
	return e.setNominalMax(model.ElectricalConnectionCharacteristicTypeTypeContractualConsumptionNominalMax, value)
}

// return the nominal maximum active power the building may produce due to the contract
func (e *PODF) ContractualProductionNominalMax() (float64, error) {
	return e.nominalMax(model.ElectricalConnectionCharacteristicTypeTypeContractualProductionNominalMax)
}

// set the nominal maximum active power in W the building may produce due to the contract
func (e *PODF) SetContractualProductionNominalMax(value float64) error {
	return e.setNominalMax(model.ElectricalConnectionCharacteristicTypeTypeContractualProductionNominalMax, value)
}

func (e *PODF) nominalMax(characteristicType model.ElectricalConnectionCharacteristicTypeType) (float64, error) {
	ec, err := server.NewElectricalConnection(e.LocalEntity)
	if err != nil {
		return 0, err
	}

	data, err := ec.GetCharacteristicsForFilter(characteristicFilter(characteristicType))
	if err != nil || len(data) == 0 || data[0].Value == nil {
		return 0, api.ErrDataNotAvailable
	}

	return data[0].Value.GetValue(), nil
}

func (e *PODF) setNominalMax(characteristicType model.ElectricalConnectionCharacteristicTypeType, value float64) error {
	// PODF 2.6.1: the nominal max values are always positive
	if value < 0 {
		return errors.New("nominal max must not be negative")
	}

	ec, err := server.NewElectricalConnection(e.LocalEntity)
	if err != nil {
		return err
	}

	data, err := ec.GetCharacteristicsForFilter(characteristicFilter(characteristicType))
	if err != nil || len(data) == 0 {
		return api.ErrDataNotAvailable
	}

	return ec.UpdateCharacteristic(model.ElectricalConnectionCharacteristicDataType{
		ElectricalConnectionId: data[0].ElectricalConnectionId,
		ParameterId:            data[0].ParameterId,
		CharacteristicId:       data[0].CharacteristicId,
		Value:                  model.NewScaledNumberType(value),
	}, nil)
}
