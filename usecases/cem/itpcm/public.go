package itpcm

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 2 & 4

// [ITPCM-004IT_REQUEST], [ITPCM-007IT_NO_REQUEST]
func (e *ITPCM) CommittedIncentiveTableRequested(entity spineapi.EntityRemoteInterface) (bool, error) {
	_, desc, err := e.tariffDescription(entity, model.ScopeTypeTypeSimpleCommittedIncentiveTable)
	if err != nil {
		return false, err
	}

	return desc.UpdateRequired != nil && *desc.UpdateRequired, nil
}

// [ITPCM-003IT_MODIFIABLE], [ITPCM-006IT_UNMODIFIABLE]
func (e *ITPCM) CommittedIncentiveTableWriteable(entity spineapi.EntityRemoteInterface) (bool, error) {
	return e.incentiveTableWriteable(entity, model.ScopeTypeTypeSimpleCommittedIncentiveTable)
}

func (e *ITPCM) CommittedIncentiveTableConstraints(entity spineapi.EntityRemoteInterface) (ucapi.IncentiveTableConstraints, error) {
	return e.incentiveTableConstraints(entity, model.ScopeTypeTypeSimpleCommittedIncentiveTable)
}

func (e *ITPCM) WriteCommittedIncentiveTable(entity spineapi.EntityRemoteInterface, description ucapi.IncentiveTariffDescription, slots []ucapi.IncentiveTableSlot) error {
	return e.writeIncentiveTable(entity, model.ScopeTypeTypeSimpleCommittedIncentiveTable, description, slots)
}

// Scenario 2 & 5

// [ITPCM-024PLAN], [ITPCM-047PLAN_COMMITTED]
func (e *ITPCM) CommittedPowerPlan(entity spineapi.EntityRemoteInterface) (ucapi.ChargePlan, error) {
	return e.powerPlan(entity, model.ScopeTypeTypeCommittedPowerPlan)
}

// Scenario 3

// [ITPCM-036PIT_MODIFIABLE], [ITPCM-037PIT_UNMODIFIABLE]
func (e *ITPCM) PreliminaryIncentiveTableWriteable(entity spineapi.EntityRemoteInterface) (bool, error) {
	return e.incentiveTableWriteable(entity, model.ScopeTypeTypeSimplePreliminaryIncentiveTable)
}

func (e *ITPCM) PreliminaryIncentiveTableConstraints(entity spineapi.EntityRemoteInterface) (ucapi.IncentiveTableConstraints, error) {
	return e.incentiveTableConstraints(entity, model.ScopeTypeTypeSimplePreliminaryIncentiveTable)
}

func (e *ITPCM) WritePreliminaryIncentiveTable(entity spineapi.EntityRemoteInterface, description ucapi.IncentiveTariffDescription, slots []ucapi.IncentiveTableSlot) error {
	return e.writeIncentiveTable(entity, model.ScopeTypeTypeSimplePreliminaryIncentiveTable, description, slots)
}

// [ITPCM-024PLAN], [ITPCM-048PLAN_PRELIMINARY], [ITPCM-038PPLAN_DEL_POWER]
func (e *ITPCM) PreliminaryPowerPlan(entity spineapi.EntityRemoteInterface) (ucapi.ChargePlan, error) {
	return e.powerPlan(entity, model.ScopeTypeTypePreliminaryPowerPlan)
}

// return the incentive table feature and the tariff description with the given scope,
// [ITPCM-045IT_COMMITTED], [ITPCM-046IT_PRELIMINARY]
func (e *ITPCM) tariffDescription(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (*client.IncentiveTable, *model.TariffDescriptionDataType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, nil, api.ErrNoCompatibleEntity
	}

	incentiveTable, err := client.NewIncentiveTable(e.LocalEntity, entity)
	if err != nil {
		return nil, nil, api.ErrDataNotAvailable
	}

	data, err := incentiveTable.GetDescriptionsForFilter(model.TariffDescriptionDataType{ScopeType: util.Ptr(scope)})
	if err != nil || len(data) == 0 || data[0].TariffDescription.TariffId == nil {
		return nil, nil, api.ErrDataNotAvailable
	}

	return incentiveTable, data[0].TariffDescription, nil
}

func (e *ITPCM) incentiveTableWriteable(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (bool, error) {
	_, desc, err := e.tariffDescription(entity, scope)
	if err != nil {
		return false, err
	}

	return desc.TariffWriteable != nil && *desc.TariffWriteable, nil
}

// [ITPCM-009MAX_TIERS], [ITPCM-043MAX_BOUNDARIES], [ITPCM-014MAX_INCENTIVES], [ITPCM-044MAX_SLOTS]
func (e *ITPCM) incentiveTableConstraints(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (ucapi.IncentiveTableConstraints, error) {
	result := ucapi.IncentiveTableConstraints{}

	incentiveTable, desc, err := e.tariffDescription(entity, scope)
	if err != nil {
		return result, err
	}

	constraints, err := incentiveTable.GetConstraints()
	if err != nil {
		return result, err
	}

	for _, item := range constraints {
		if item.Tariff == nil || item.Tariff.TariffId == nil || *item.Tariff.TariffId != *desc.TariffId {
			continue
		}

		if c := item.TariffConstraints; c != nil {
			if c.MaxTiersPerTariff != nil {
				result.MaxTiers = uint(*c.MaxTiersPerTariff)
			}
			if c.MaxBoundariesPerTier != nil {
				result.MaxBoundariesPerTier = uint(*c.MaxBoundariesPerTier)
			}
			if c.MaxIncentivesPerTier != nil {
				result.MaxIncentivesPerTier = uint(*c.MaxIncentivesPerTier)
			}
		}
		if c := item.IncentiveSlotConstraints; c != nil && c.SlotCountMax != nil {
			result.MaxSlots = uint(*c.SlotCountMax)
		}

		return result, nil
	}

	return result, api.ErrDataNotAvailable
}

// write the tiers and slots of the incentive table with the given scope
func (e *ITPCM) writeIncentiveTable(
	entity spineapi.EntityRemoteInterface,
	scope model.ScopeTypeType,
	description ucapi.IncentiveTariffDescription,
	slots []ucapi.IncentiveTableSlot,
) error {
	incentiveTable, desc, err := e.tariffDescription(entity, scope)
	if err != nil {
		return err
	}

	// [ITPCM-006IT_UNMODIFIABLE], [ITPCM-037PIT_UNMODIFIABLE]
	if desc.TariffWriteable == nil || !*desc.TariffWriteable {
		return api.ErrNotSupported
	}

	constraints, err := e.incentiveTableConstraints(entity, scope)
	if err != nil {
		return err
	}

	if err := validateIncentiveTable(description, slots, constraints, time.Now()); err != nil {
		return err
	}

	descData, valueData := incentiveTableData(*desc.TariffId, description, slots)

	// the remote notifies updateRequired until both writes are processed
	key := pendingKey{entity: entity, scope: scope}
	ttl := incentiveWriteTTL
	if feature := entity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer); feature != nil {
		ttl = feature.MaxResponseDelayDuration()
	}
	deadline := time.Now().Add(ttl)
	e.pending.Store(key, deadline)

	if _, err := incentiveTable.WriteTariffDescription(descData); err != nil {
		e.clearWrite(key, deadline)
		return err
	}

	msgCounter, err := incentiveTable.WriteTariffValues(valueData)
	if err != nil || msgCounter == nil {
		e.clearWrite(key, deadline)
		return err
	}

	if err := incentiveTable.AddResponseCallback(*msgCounter, func(spineapi.ResponseMessage) {
		e.clearWrite(key, deadline)
	}); err != nil {
		e.clearWrite(key, deadline)
	}

	return nil
}

// key of an incentive table write awaiting its result
type pendingKey struct {
	entity spineapi.EntityRemoteInterface
	scope  model.ScopeTypeType
}

// incentiveWriteTTL bounds a write that no answer arrives for. The use case spec
// sets no timeout for updateRequired, so the bound is the maximum response delay
// spine-go knows for the remote feature, which defaults to ten seconds. This
// value only covers a table whose feature cannot be found. Expiry is checked
// when the next description update arrives, so a stale key is dropped by the
// following notify, not at its deadline.
const incentiveWriteTTL = 10 * time.Second

func (e *ITPCM) isPending(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) bool {
	key := pendingKey{entity: entity, scope: scope}
	value, ok := e.pending.Load(key)
	if !ok {
		return false
	}
	deadline := value.(time.Time)
	if time.Now().After(deadline) {
		e.clearWrite(key, deadline)
		return false
	}
	return true
}

// clearWrite drops a pending key only while it still holds this write's
// deadline, so the late result of an older write keeps the key of a newer one.
func (e *ITPCM) clearWrite(key pendingKey, deadline time.Time) {
	e.pending.CompareAndDelete(key, deadline)
}

// clearPending drops every write still awaiting a result for entity, and
// clearPendingDevice those of a disconnected device. A removed entity or device
// never answers, so its keys would otherwise stay for the life of the use case
// and suppress the request events of the entity that connects in its place.
func (e *ITPCM) clearPending(entity spineapi.EntityRemoteInterface) {
	e.pending.Range(func(key, _ any) bool {
		if pending, ok := key.(pendingKey); ok && pending.entity == entity {
			e.pending.Delete(key)
		}
		return true
	})
}

func (e *ITPCM) clearPendingDevice(device spineapi.DeviceRemoteInterface) {
	e.pending.Range(func(key, _ any) bool {
		if pending, ok := key.(pendingKey); ok && pending.entity != nil && pending.entity.Device() == device {
			e.pending.Delete(key)
		}
		return true
	})
}

// convert the incentive table into the SPINE description and data of the tariff
func incentiveTableData(tariffId model.TariffIdType, description ucapi.IncentiveTariffDescription, slots []ucapi.IncentiveTableSlot) (model.IncentiveTableDescriptionType, model.IncentiveTableType) {
	descData := model.IncentiveTableDescriptionType{
		TariffDescription: &model.TariffDescriptionDataType{TariffId: util.Ptr(tariffId)},
	}

	boundaryIds := make(map[uint]uint)
	for _, tier := range description.Tiers {
		boundaryIds[tier.Id] = tier.Boundaries[0].Id

		newTier := model.IncentiveTableDescriptionTierType{
			TierDescription: &model.TierDescriptionDataType{
				TierId:   util.Ptr(model.TierIdType(tier.Id)),
				TierType: util.Ptr(tier.Type),
			},
			BoundaryDescription: []model.TierBoundaryDescriptionDataType{
				{
					BoundaryId:   util.Ptr(model.TierBoundaryIdType(tier.Boundaries[0].Id)),
					BoundaryType: util.Ptr(model.TierBoundaryTypeTypePowerBoundary),
					BoundaryUnit: util.Ptr(model.UnitOfMeasurementTypeW),
				},
			},
		}
		if tier.Label != "" {
			newTier.TierDescription.Label = util.Ptr(model.LabelType(tier.Label))
		}

		for _, incentive := range tier.Incentives {
			newIncentive := model.IncentiveDescriptionDataType{
				IncentiveId:   util.Ptr(model.IncentiveIdType(incentive.Id)),
				IncentiveType: util.Ptr(incentive.Type),
				Unit:          util.Ptr(incentiveUnits[incentive.Type]),
			}
			if incentive.Currency != "" {
				newIncentive.Currency = util.Ptr(incentive.Currency)
			}
			newTier.IncentiveDescription = append(newTier.IncentiveDescription, newIncentive)
		}

		descData.Tier = append(descData.Tier, newTier)
	}

	valueData := model.IncentiveTableType{
		Tariff: &model.TariffDataType{TariffId: util.Ptr(tariffId)},
	}

	for index, slot := range slots {
		timeInterval := &model.TimeTableDataType{
			TimeSlotId: util.Ptr(model.TimeSlotIdType(index)),
			StartTime:  &model.AbsoluteOrRecurringTimeType{DateTime: model.NewDateTimeTypeFromTime(slot.Start)},
		}
		// [ITPCM-033IT_GAPLESS] only the last slot states its end time
		if index == len(slots)-1 {
			timeInterval.EndTime = &model.AbsoluteOrRecurringTimeType{DateTime: model.NewDateTimeTypeFromTime(slot.End)}
		}

		newSlot := model.IncentiveTableIncentiveSlotType{TimeInterval: timeInterval}
		for _, tier := range slot.Tiers {
			newTier := model.IncentiveTableTierType{
				Tier: &model.TierDataType{TierId: util.Ptr(model.TierIdType(tier.Id))},
				Boundary: []model.TierBoundaryDataType{
					{
						BoundaryId:         util.Ptr(model.TierBoundaryIdType(boundaryIds[tier.Id])),
						LowerBoundaryValue: model.NewScaledNumberType(tier.LowerBoundary),
					},
				},
			}
			for _, incentive := range tier.Incentives {
				newTier.Incentive = append(newTier.Incentive, model.IncentiveDataType{
					IncentiveId: util.Ptr(model.IncentiveIdType(incentive.Id)),
					Value:       incentiveValue(incentive.Value),
				})
			}
			newSlot.Tier = append(newSlot.Tier, newTier)
		}

		valueData.IncentiveSlot = append(valueData.IncentiveSlot, newSlot)
	}

	return descData, valueData
}

// model.NewScaledNumberType truncates to 4 decimals, too coarse for prices per Wh
func incentiveValue(value float64) *model.ScaledNumberType {
	formatted := strconv.FormatFloat(value, 'f', -1, 64)
	decimals := 0
	if index := strings.IndexByte(formatted, '.'); index > -1 {
		decimals = min(len(formatted)-index-1, 9)
	}

	return &model.ScaledNumberType{
		Number: util.Ptr(model.NumberType(math.Round(value * math.Pow10(decimals)))),
		Scale:  util.Ptr(model.ScaleType(-decimals)),
	}
}

// the unit each incentive type has to use, [ITPCM-016ABSOLUTE_PRICE], [ITPCM-017RENEWABLE_PCT], [ITPCM-018CO2]
var incentiveUnits = map[model.IncentiveTypeType]model.UnitOfMeasurementType{
	model.IncentiveTypeTypeAbsoluteCost:              model.UnitOfMeasurementTypeWh,
	model.IncentiveTypeTypeRenewableEnergyPercentage: model.UnitOfMeasurementTypepct,
	model.IncentiveTypeTypeCo2Emission:               model.UnitOfMeasurementTypekgWh,
}

// check the incentive table against the rules of the use case and the constraints of the energy consumer
func validateIncentiveTable(description ucapi.IncentiveTariffDescription, slots []ucapi.IncentiveTableSlot, constraints ucapi.IncentiveTableConstraints, now time.Time) error {
	// [ITPCM-013IT_TIER], [ITPCM-009MAX_TIERS]
	if len(description.Tiers) == 0 || len(description.Tiers) > 5 ||
		(constraints.MaxTiers > 0 && uint(len(description.Tiers)) > constraints.MaxTiers) {
		return errors.New("invalid number of tiers")
	}

	// incentive types per tier id
	tierIncentives := make(map[uint]map[uint]model.IncentiveTypeType)
	var incentiveTypes []model.IncentiveTypeType

	for index, tier := range description.Tiers {
		if _, ok := tierIncentives[tier.Id]; ok {
			return fmt.Errorf("duplicate tier %d", tier.Id)
		}

		// [ITPCM-010IT_GEN]
		if tier.Type != model.TierTypeTypeDynamicCost {
			return fmt.Errorf("tier %d: type has to be %s", tier.Id, model.TierTypeTypeDynamicCost)
		}

		// [ITPCM-012IT_POWER], [ITPCM-043MAX_BOUNDARIES]
		if len(tier.Boundaries) != 1 ||
			tier.Boundaries[0].Type != model.TierBoundaryTypeTypePowerBoundary ||
			tier.Boundaries[0].Unit != model.UnitOfMeasurementTypeW {
			return fmt.Errorf("tier %d: exactly one power boundary in W required", tier.Id)
		}

		// [ITPCM-014MAX_INCENTIVES]
		if len(tier.Incentives) == 0 || len(tier.Incentives) > 3 ||
			(constraints.MaxIncentivesPerTier > 0 && uint(len(tier.Incentives)) > constraints.MaxIncentivesPerTier) {
			return fmt.Errorf("tier %d: invalid number of incentives", tier.Id)
		}

		incentives := make(map[uint]model.IncentiveTypeType)
		var types []model.IncentiveTypeType
		hasPrice := false
		for _, incentive := range tier.Incentives {
			if _, ok := incentiveUnits[incentive.Type]; !ok {
				return fmt.Errorf("tier %d: unsupported incentive type %s", tier.Id, incentive.Type)
			}
			if _, ok := incentives[incentive.Id]; ok || slices.Contains(types, incentive.Type) {
				return fmt.Errorf("tier %d: duplicate incentive %d", tier.Id, incentive.Id)
			}

			// [ITPCM-016ABSOLUTE_PRICE]
			if incentive.Type == model.IncentiveTypeTypeAbsoluteCost {
				if incentive.Currency == "" {
					return fmt.Errorf("tier %d: absolute cost requires a currency", tier.Id)
				}
				hasPrice = true
			}

			incentives[incentive.Id] = incentive.Type
			types = append(types, incentive.Type)
		}

		if !hasPrice {
			return fmt.Errorf("tier %d: absolute cost incentive required", tier.Id)
		}

		// [ITPCM-019UNIQUE_I_TYPES]
		if index == 0 {
			incentiveTypes = types
		} else if len(types) != len(incentiveTypes) || slices.ContainsFunc(types, func(t model.IncentiveTypeType) bool {
			return !slices.Contains(incentiveTypes, t)
		}) {
			return fmt.Errorf("tier %d: incentive types differ from the other tiers", tier.Id)
		}

		tierIncentives[tier.Id] = incentives
	}

	// [ITPCM-011IT_SLOT], [ITPCM-044MAX_SLOTS]
	if len(slots) == 0 || (constraints.MaxSlots > 0 && uint(len(slots)) > constraints.MaxSlots) {
		return errors.New("invalid number of slots")
	}

	// [ITPCM-021SLOT_PERIOD], [ITPCM-033IT_GAPLESS] slots end where the next one starts
	end := slots[len(slots)-1].End
	for index, slot := range slots {
		next := end
		if index < len(slots)-1 {
			next = slots[index+1].Start
		}
		if !slot.Start.Before(next) {
			return fmt.Errorf("slot %d: start has to be before its end", index)
		}
	}

	// the table must cover now, last at least 24 hours and at most 7 days
	firstEnd := end
	if len(slots) > 1 {
		firstEnd = slots[1].Start
	}
	if slots[0].Start.After(now) || !now.Before(firstEnd) {
		return errors.New("first slot has to cover the current time")
	}
	if end.Before(now.Add(24 * time.Hour)) {
		return errors.New("incentive table has to cover at least 24 hours")
	}
	if end.Sub(slots[0].Start) > 7*24*time.Hour {
		return errors.New("incentive table must not be longer than 7 days")
	}

	for index, slot := range slots {
		if len(slot.Tiers) == 0 || len(slot.Tiers) > len(description.Tiers) {
			return fmt.Errorf("slot %d: invalid number of tiers", index)
		}

		boundaries := make(map[float64]struct{})
		tiers := make(map[uint]struct{})
		for _, tier := range slot.Tiers {
			incentives, ok := tierIncentives[tier.Id]
			if !ok {
				return fmt.Errorf("slot %d: unknown tier %d", index, tier.Id)
			}
			if _, ok := tiers[tier.Id]; ok {
				return fmt.Errorf("slot %d: duplicate tier %d", index, tier.Id)
			}
			tiers[tier.Id] = struct{}{}

			// [ITPCM-035IT_CONSUMPTION], [ITPCM-040IT_P_GAPLESS] boundary ranges must not overlap
			if tier.LowerBoundary < 0 {
				return fmt.Errorf("slot %d tier %d: negative power boundary", index, tier.Id)
			}
			if _, ok := boundaries[tier.LowerBoundary]; ok {
				return fmt.Errorf("slot %d tier %d: overlapping power boundary", index, tier.Id)
			}
			boundaries[tier.LowerBoundary] = struct{}{}

			// [ITPCM-019UNIQUE_I_TYPES], [ITPCM-022INCENTIVE], [ITPCM-023INCENTIVE_VALUE]
			if len(tier.Incentives) != len(incentives) {
				return fmt.Errorf("slot %d tier %d: one value per incentive required", index, tier.Id)
			}
			for _, incentive := range tier.Incentives {
				incentiveType, ok := incentives[incentive.Id]
				if !ok {
					return fmt.Errorf("slot %d tier %d: unknown incentive %d", index, tier.Id, incentive.Id)
				}

				switch {
				// [ITPCM-017RENEWABLE_PCT]
				case incentiveType == model.IncentiveTypeTypeRenewableEnergyPercentage && (incentive.Value < 0 || incentive.Value > 100):
					return fmt.Errorf("slot %d tier %d: renewable energy percentage out of range", index, tier.Id)
				// [ITPCM-018CO2]
				case incentiveType == model.IncentiveTypeTypeCo2Emission && incentive.Value < 0:
					return fmt.Errorf("slot %d tier %d: negative CO2 emission", index, tier.Id)
				}
			}
		}
	}

	return nil
}

// return the power plan with the given scope
func (e *ITPCM) powerPlan(entity spineapi.EntityRemoteInterface, scope model.ScopeTypeType) (ucapi.ChargePlan, error) {
	plan := ucapi.ChargePlan{}

	if !e.IsCompatibleEntityType(entity) {
		return plan, api.ErrNoCompatibleEntity
	}

	timeSeries, err := client.NewTimeSeries(e.LocalEntity, entity)
	if err != nil {
		return plan, api.ErrDataNotAvailable
	}

	data, err := timeSeries.GetDataForFilter(model.TimeSeriesDescriptionDataType{ScopeType: util.Ptr(scope)})
	if err != nil || len(data) == 0 {
		return plan, api.ErrDataNotAvailable
	}

	// [ITPCM-025PLAN_SLOT], [ITPCM-034PLAN_GAPLESS] each slot has a start time and a duration
	for _, slot := range data[0].TimeSeriesSlot {
		if slot.TimePeriod == nil || slot.TimePeriod.StartTime == nil || slot.Duration == nil {
			return ucapi.ChargePlan{}, api.ErrDataInvalid
		}

		start, err := slot.TimePeriod.StartTime.GetTime()
		if err != nil {
			return ucapi.ChargePlan{}, api.ErrDataInvalid
		}

		duration, err := slot.Duration.GetTimeDuration()
		if err != nil {
			return ucapi.ChargePlan{}, api.ErrDataInvalid
		}

		newSlot := ucapi.ChargePlanSlotValue{
			Start: start,
			End:   start.Add(duration),
		}
		// [ITPCM-027PLAN_PEXP], [ITPCM-026PLAN_PMIN], [ITPCM-028PLAN_PMAX]
		if slot.Value != nil {
			newSlot.Value = slot.Value.GetValue()
		}
		if slot.MinValue != nil {
			newSlot.MinValue = slot.MinValue.GetValue()
		}
		if slot.MaxValue != nil {
			newSlot.MaxValue = slot.MaxValue.GetValue()
		}

		plan.Slots = append(plan.Slots, newSlot)
	}

	return plan, nil
}
