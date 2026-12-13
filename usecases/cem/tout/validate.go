package tout

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/evcc-io/spine-go/model"
)

// check the tiers written to incentiveTableDescriptionData against Table 19 and Table 20
func validateDescription(tiers []model.IncentiveTableDescriptionTierType) error {
	if len(tiers) == 0 || len(tiers) > maxTiers {
		return errors.New("invalid number of tiers") // [TOUT-003]
	}

	var ids []model.TierIdType
	for _, tier := range tiers {
		td := tier.TierDescription
		if td == nil || td.TierId == nil || slices.Contains(ids, *td.TierId) {
			return errors.New("missing or duplicate tierId")
		}
		ids = append(ids, *td.TierId)

		if td.TierType == nil || *td.TierType != model.TierTypeTypeDynamicCost {
			return errors.New("tierType must be dynamicCost")
		}

		if len(tier.BoundaryDescription) != maxBoundaries {
			return errors.New("invalid number of boundaries")
		}
		bd := tier.BoundaryDescription[0]
		if bd.BoundaryType == nil || *bd.BoundaryType != model.TierBoundaryTypeTypePowerBoundary ||
			(bd.BoundaryUnit != nil && *bd.BoundaryUnit != model.UnitOfMeasurementTypeW) {
			return errors.New("boundary must be a power boundary in W")
		}

		// [TOUT-005], [TOUT-006]: maxIncentivesPerTier leaves only the mandatory absolute price
		if len(tier.IncentiveDescription) != maxIncentives {
			return errors.New("invalid number of incentives")
		}
		id := tier.IncentiveDescription[0]
		if id.IncentiveType == nil || *id.IncentiveType != model.IncentiveTypeTypeAbsoluteCost ||
			id.Currency == nil || (id.Unit != nil && *id.Unit != model.UnitOfMeasurementTypeWh) {
			return errors.New("incentive must be an absolute cost with currency per Wh")
		}
	}

	return nil
}

func dateTime(t *model.AbsoluteOrRecurringTimeType) (time.Time, error) {
	if t == nil || t.DateTime == nil {
		return time.Time{}, errors.New("missing absolute time")
	}
	return t.DateTime.GetTime() // only accepts UTC, [TOUT-009]
}

// check the slots written to incentiveTableData against Table 21 and section 2.2.3
func validateTable(table model.IncentiveTableType, tiers []model.IncentiveTableDescriptionTierType, production bool, now time.Time) error {
	slots := table.IncentiveSlot
	if len(slots) == 0 || len(slots) > maxSlots {
		return errors.New("invalid number of slots")
	}

	starts := make([]time.Time, len(slots))
	var ids []model.TimeSlotIdType
	for i, slot := range slots {
		if slot.TimeInterval == nil {
			return errors.New("missing timeInterval")
		}
		id := slot.TimeInterval.TimeSlotId
		if id == nil || slices.Contains(ids, *id) {
			return errors.New("missing or duplicate timeSlotId")
		}
		ids = append(ids, *id)
		var err error
		if starts[i], err = dateTime(slot.TimeInterval.StartTime); err != nil {
			return err
		}
	}

	var end time.Time
	for i, slot := range slots {
		last := i == len(slots)-1
		if !last {
			end = starts[i+1]
		}

		// the end of a slot is the start of the next one, only the last slot must state it [TOUT-010]
		if slot.TimeInterval.EndTime != nil || last {
			slotEnd, err := dateTime(slot.TimeInterval.EndTime)
			if err != nil {
				return err
			}
			if !last && !slotEnd.Equal(end) {
				return errors.New("slots must not have gaps")
			}
			end = slotEnd
		}

		if !end.After(starts[i]) {
			return errors.New("slots must be ordered and not overlap")
		}

		if err := validateTiers(slot.Tier, tiers, production); err != nil {
			return err
		}
	}

	switch first := starts[0]; {
	case first.After(now):
		return errors.New("incentive table must not begin later than now")
	case end.Before(now.Add(24 * time.Hour)):
		return errors.New("incentive table must cover the next 24 hours")
	case end.Sub(first) > 7*24*time.Hour:
		return errors.New("incentive table must not be longer than 7 days")
	}

	return nil
}

// check the tiers of a slot, the boundaries have to cover all power values without gaps
func validateTiers(slotTiers []model.IncentiveTableTierType, tiers []model.IncentiveTableDescriptionTierType, production bool) error {
	if len(slotTiers) == 0 || len(slotTiers) > len(tiers) {
		return errors.New("invalid number of tiers")
	}

	type boundary struct{ lower, upper float64 }
	var boundaries []boundary
	for _, tier := range slotTiers {
		if tier.Tier == nil || tier.Tier.TierId == nil || !slices.ContainsFunc(tiers, func(t model.IncentiveTableDescriptionTierType) bool {
			return *t.TierDescription.TierId == *tier.Tier.TierId
		}) {
			return errors.New("unknown tierId")
		}

		if len(tier.Incentive) != maxIncentives || tier.Incentive[0].IncentiveId == nil || tier.Incentive[0].Value == nil {
			return errors.New("missing incentive value")
		}

		if len(tier.Boundary) != maxBoundaries || tier.Boundary[0].BoundaryId == nil ||
			tier.Boundary[0].LowerBoundaryValue == nil || tier.Boundary[0].UpperBoundaryValue == nil {
			return errors.New("missing boundary value")
		}
		b := boundary{tier.Boundary[0].LowerBoundaryValue.GetValue(), tier.Boundary[0].UpperBoundaryValue.GetValue()}

		// [TOUT-001a], [TOUT-001b], [TOUT-002a], [TOUT-002b]
		if (!production && b.lower < 0) || (production && b.upper > 0) || b.upper <= b.lower {
			return errors.New("invalid boundary values")
		}
		boundaries = append(boundaries, b)
	}

	slices.SortFunc(boundaries, func(a, b boundary) int { return cmp.Compare(a.lower, b.lower) })
	for i := 1; i < len(boundaries); i++ {
		if boundaries[i].lower != boundaries[i-1].upper {
			return errors.New("tier boundaries must not have gaps") // [TOUT-002c]
		}
	}

	// [TOUT-002d]: one tier is valid for any power, starting at 0 W
	if (!production && boundaries[0].lower != 0) || (production && boundaries[len(boundaries)-1].upper != 0) {
		return errors.New("tier boundaries must start at 0 W")
	}

	return nil
}
