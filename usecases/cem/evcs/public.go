package evcs

import (
	"slices"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 1

// write the charging summary of the current or last charging session to the EVSE entity
func (e *EVCS) WriteChargingSummary(entity spineapi.EntityRemoteInterface, data ucapi.ChargingSummary) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	evseBill, err := client.NewBill(e.LocalEntity, entity)
	if err != nil {
		return nil, api.ErrDataNotAvailable
	}

	desc, err := chargingSummaryDescription(evseBill)
	if err != nil {
		return nil, err
	}

	if desc.BillWriteable == nil || !*desc.BillWriteable {
		return nil, api.ErrNotSupported
	}

	if data.Currency == "" {
		return nil, api.ErrMissingData
	}

	if constraints, err := evseBill.GetBillConstraints(); err == nil {
		for _, c := range constraints {
			if c.BillId == nil || *c.BillId != *desc.BillId {
				continue
			}

			if (c.PositionCountMin != nil && len(data.Positions) < int(*c.PositionCountMin)) ||
				(c.PositionCountMax != nil && len(data.Positions) > int(*c.PositionCountMax)) {
				return nil, api.ErrDataInvalid
			}
		}
	}

	bill := model.BillDataType{
		BillId:   desc.BillId,
		BillType: util.Ptr(model.BillTypeTypeChargingSummary),
		Total: &model.BillPositionType{
			Value: &model.BillValueType{
				Unit:  util.Ptr(model.UnitOfMeasurementTypeWh),
				Value: model.NewScaledNumberType(data.Energy),
			},
			Cost: &model.BillCostType{
				CostType: util.Ptr(model.BillCostTypeTypeAbsolutePrice),
				Currency: util.Ptr(data.Currency),
				Cost:     model.NewScaledNumberType(data.Cost),
			},
		},
	}

	// the spec models the time period as xs:duration, i.e. relative to now
	if !data.Start.IsZero() {
		now := time.Now()
		end := data.End
		if end.IsZero() {
			end = now
		}

		bill.Total.TimePeriod = &model.TimePeriodType{
			StartTime: model.NewAbsoluteOrRelativeTimeTypeFromDuration(data.Start.Sub(now)),
			EndTime:   model.NewAbsoluteOrRelativeTimeTypeFromDuration(end.Sub(now)),
		}
	}

	for i, position := range data.Positions {
		if position.Type != model.BillPositionTypeTypeGridElectricEnergy &&
			position.Type != model.BillPositionTypeTypeSelfProducedElectricEnergy {
			return nil, api.ErrDataInvalid
		}

		bill.Position = append(bill.Position, model.BillPositionType{
			PositionId:   util.Ptr(model.BillPositionIdType(i + 1)),
			PositionType: util.Ptr(position.Type),
			Value: &model.BillValueType{
				ValuePercentage: model.NewScaledNumberType(position.EnergyPercentage),
			},
			Cost: &model.BillCostType{
				CostPercentage: model.NewScaledNumberType(position.CostPercentage),
			},
		})
	}

	return evseBill.WriteBillData([]model.BillDataType{bill})
}

// return the bill description supporting the charging summary bill type
func chargingSummaryDescription(evseBill *client.Bill) (*model.BillDescriptionDataType, error) {
	descs, err := evseBill.GetBillDescriptions()
	if err != nil {
		return nil, err
	}

	for _, desc := range descs {
		if desc.BillId != nil && slices.Contains(desc.SupportedBillType, model.BillTypeTypeChargingSummary) {
			return &desc, nil
		}
	}

	return nil, api.ErrDataNotAvailable
}
