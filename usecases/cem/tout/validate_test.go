package tout

import (
	"testing"
	"time"

	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func TestValidateDescription(t *testing.T) {
	assert.Nil(t, validateDescription(description(1).Tier))

	for name, modify := range map[string]func(*model.IncentiveTableDescriptionTierType){
		"missing tierId": func(d *model.IncentiveTableDescriptionTierType) { d.TierDescription.TierId = nil },
		"fixed cost": func(d *model.IncentiveTableDescriptionTierType) {
			d.TierDescription.TierType = util.Ptr(model.TierTypeTypeFixedCost)
		},
		"two boundaries": func(d *model.IncentiveTableDescriptionTierType) {
			d.BoundaryDescription = append(d.BoundaryDescription, d.BoundaryDescription[0])
		},
		"boundary unit": func(d *model.IncentiveTableDescriptionTierType) {
			d.BoundaryDescription[0].BoundaryUnit = util.Ptr(model.UnitOfMeasurementTypeA)
		},
		"no incentive": func(d *model.IncentiveTableDescriptionTierType) { d.IncentiveDescription = nil },
		"no absolute cost": func(d *model.IncentiveTableDescriptionTierType) {
			d.IncentiveDescription[0].IncentiveType = util.Ptr(model.IncentiveTypeTypeCo2Emission)
		},
		"no currency": func(d *model.IncentiveTableDescriptionTierType) { d.IncentiveDescription[0].Currency = nil },
		"incentive per W": func(d *model.IncentiveTableDescriptionTierType) {
			d.IncentiveDescription[0].Unit = util.Ptr(model.UnitOfMeasurementTypeW)
		},
		"missing boundaries": func(d *model.IncentiveTableDescriptionTierType) { d.BoundaryDescription = nil },
	} {
		tier := descriptionTier(1)
		modify(&tier)
		assert.NotNil(t, validateDescription([]model.IncentiveTableDescriptionTierType{tier}), name)
	}

	assert.NotNil(t, validateDescription(nil))
	assert.NotNil(t, validateDescription([]model.IncentiveTableDescriptionTierType{descriptionTier(1), descriptionTier(1)}))
	tiers := []model.IncentiveTableDescriptionTierType{}
	for i := range maxTiers + 1 {
		tiers = append(tiers, descriptionTier(uint(i)))
	}
	assert.NotNil(t, validateDescription(tiers))
}

func TestValidateTable(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	tiers := description(1).Tier
	at := func(d time.Duration) *model.AbsoluteOrRecurringTimeType {
		return &model.AbsoluteOrRecurringTimeType{DateTime: model.NewDateTimeTypeFromTime(now.Add(d))}
	}

	assert.Nil(t, validateTable(table(1, now, false), tiers, false, now))
	assert.Nil(t, validateTable(table(2, now, true), tiers, true, now))

	for name, modify := range map[string]func(*model.IncentiveTableType){
		"no slots":        func(it *model.IncentiveTableType) { it.IncentiveSlot = nil },
		"no timeInterval": func(it *model.IncentiveTableType) { it.IncentiveSlot[1].TimeInterval = nil },
		"no timeSlotId":   func(it *model.IncentiveTableType) { it.IncentiveSlot[0].TimeInterval.TimeSlotId = nil },
		"same timeSlotId": func(it *model.IncentiveTableType) {
			it.IncentiveSlot[1].TimeInterval.TimeSlotId = util.Ptr(model.TimeSlotIdType(1))
		},
		"no start":    func(it *model.IncentiveTableType) { it.IncentiveSlot[0].TimeInterval.StartTime = nil },
		"no last end": func(it *model.IncentiveTableType) { it.IncentiveSlot[1].TimeInterval.EndTime = nil },
		"local time": func(it *model.IncentiveTableType) {
			it.IncentiveSlot[0].TimeInterval.StartTime.DateTime = util.Ptr(model.DateTimeType("2024-01-01T00:00:00+01:00"))
		},
		"gap":              func(it *model.IncentiveTableType) { it.IncentiveSlot[0].TimeInterval.EndTime = at(11 * time.Hour) },
		"unordered":        func(it *model.IncentiveTableType) { it.IncentiveSlot[1].TimeInterval.StartTime = at(-2 * time.Hour) },
		"starts in future": func(it *model.IncentiveTableType) { it.IncentiveSlot[0].TimeInterval.StartTime = at(time.Minute) },
		"less than 24h":    func(it *model.IncentiveTableType) { it.IncentiveSlot[1].TimeInterval.EndTime = at(23 * time.Hour) },
		"more than 7 days": func(it *model.IncentiveTableType) { it.IncentiveSlot[1].TimeInterval.EndTime = at(168 * time.Hour) },
		"unknown tier": func(it *model.IncentiveTableType) {
			it.IncentiveSlot[0].Tier[0].Tier.TierId = util.Ptr(model.TierIdType(9))
		},
	} {
		it := table(1, now, false)
		modify(&it)
		assert.NotNil(t, validateTable(it, tiers, false, now), name)
	}

	// consumption boundaries are used for a production tariff
	assert.NotNil(t, validateTable(table(1, now, false), tiers, true, now))
	assert.NotNil(t, validateTable(table(2, now, true), tiers, false, now))
}

func TestValidateTiers(t *testing.T) {
	tiers := description(1).Tier

	assert.Nil(t, validateTiers([]model.IncentiveTableTierType{slotTier(1, 0, 1e10, 1)}, tiers, false))

	for name, slotTiers := range map[string][]model.IncentiveTableTierType{
		"no tiers":            nil,
		"too many tiers":      {slotTier(1, 0, 1, 1), slotTier(2, 1, 2, 1), slotTier(2, 2, 3, 1)},
		"negative lower":      {slotTier(1, -1, 1e10, 1)},
		"upper below lower":   {slotTier(1, 0, 1000, 1), slotTier(2, 1000, 500, 1)},
		"gap":                 {slotTier(1, 0, 1000, 1), slotTier(2, 2000, 1e10, 1)},
		"not starting at 0 W": {slotTier(1, 100, 1e10, 1)},
		"missing value":       {{Tier: slotTier(1, 0, 1, 1).Tier, Boundary: slotTier(1, 0, 1, 1).Boundary}},
		"missing boundary":    {{Tier: slotTier(1, 0, 1, 1).Tier, Incentive: slotTier(1, 0, 1, 1).Incentive}},
		"missing tier":        {{}},
	} {
		assert.NotNil(t, validateTiers(slotTiers, tiers, false), name)
	}

	assert.NotNil(t, validateTiers([]model.IncentiveTableTierType{slotTier(1, -1e10, -100, -1)}, tiers, true))
	assert.NotNil(t, validateTiers([]model.IncentiveTableTierType{slotTier(1, -1e10, 100, -1)}, tiers, true))
}

func TestCurrentSlots(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	slots := table(1, now, false).IncentiveSlot

	past := slots[0]
	past.TimeInterval = &model.TimeTableDataType{
		TimeSlotId: util.Ptr(model.TimeSlotIdType(0)),
		StartTime:  &model.AbsoluteOrRecurringTimeType{DateTime: model.NewDateTimeTypeFromTime(now.Add(-2 * time.Hour))},
	}

	// sorted by start time, the slot which ended an hour ago is dropped
	assert.Equal(t, slots, currentSlots([]model.IncentiveTableIncentiveSlotType{slots[1], past, slots[0]}, now))

	// slots without start time are kept for the validation
	invalid := []model.IncentiveTableIncentiveSlotType{{}, slots[0]}
	assert.Len(t, currentSlots(invalid, now), 2)
}
