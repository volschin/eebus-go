package itpcm

import (
	"testing"
	"time"

	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

const (
	committedTariffId   = model.TariffIdType(1)
	preliminaryTariffId = model.TariffIdType(2)
)

func (s *CemITPCMSuite) setTariffDescriptions(committedWriteable, updateRequired, preliminaryWriteable bool) {
	descData := &model.IncentiveTableDescriptionDataType{
		IncentiveTableDescription: []model.IncentiveTableDescriptionType{
			{
				TariffDescription: &model.TariffDescriptionDataType{
					TariffId:        util.Ptr(committedTariffId),
					TariffWriteable: util.Ptr(committedWriteable),
					UpdateRequired:  util.Ptr(updateRequired),
					ScopeType:       util.Ptr(model.ScopeTypeTypeSimpleCommittedIncentiveTable),
					SlotIdSupport:   util.Ptr(true),
				},
			},
			{
				TariffDescription: &model.TariffDescriptionDataType{
					TariffId:        util.Ptr(preliminaryTariffId),
					TariffWriteable: util.Ptr(preliminaryWriteable),
					ScopeType:       util.Ptr(model.ScopeTypeTypeSimplePreliminaryIncentiveTable),
					SlotIdSupport:   util.Ptr(true),
				},
			},
		},
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.heatPumpEntity, model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeIncentiveTableDescriptionData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	constData := &model.IncentiveTableConstraintsDataType{
		IncentiveTableConstraints: []model.IncentiveTableConstraintsType{
			{
				Tariff: &model.TariffDataType{TariffId: util.Ptr(committedTariffId)},
				TariffConstraints: &model.TariffOverallConstraintsDataType{
					MaxTiersPerTariff:    util.Ptr(model.TierCountType(3)),
					MaxBoundariesPerTier: util.Ptr(model.TierBoundaryCountType(1)),
					MaxIncentivesPerTier: util.Ptr(model.IncentiveCountType(2)),
				},
				IncentiveSlotConstraints: &model.TimeTableConstraintsDataType{
					SlotCountMax: util.Ptr(model.TimeSlotCountType(10)),
				},
			},
			{
				Tariff: &model.TariffDataType{TariffId: util.Ptr(preliminaryTariffId)},
				TariffConstraints: &model.TariffOverallConstraintsDataType{
					MaxTiersPerTariff: util.Ptr(model.TierCountType(5)),
				},
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeIncentiveTableConstraintsData, constData, nil, nil)
	assert.Nil(s.T(), fErr)
}

func testDescription() ucapi.IncentiveTariffDescription {
	tier := func(id uint, label string) ucapi.IncentiveTableDescriptionTier {
		return ucapi.IncentiveTableDescriptionTier{
			Id:    id,
			Type:  model.TierTypeTypeDynamicCost,
			Label: label,
			Boundaries: []ucapi.TierBoundaryDescription{
				{Id: 1, Type: model.TierBoundaryTypeTypePowerBoundary, Unit: model.UnitOfMeasurementTypeW},
			},
			Incentives: []ucapi.IncentiveDescription{
				{Id: 1, Type: model.IncentiveTypeTypeAbsoluteCost, Currency: model.CurrencyTypeEur},
				{Id: 2, Type: model.IncentiveTypeTypeRenewableEnergyPercentage},
			},
		}
	}

	return ucapi.IncentiveTariffDescription{
		Tiers: []ucapi.IncentiveTableDescriptionTier{tier(1, "Surplus power"), tier(2, "Grid power")},
	}
}

func testSlots(now time.Time) []ucapi.IncentiveTableSlot {
	tiers := []ucapi.IncentiveTableTier{
		{Id: 1, LowerBoundary: 0, Incentives: []ucapi.IncentiveValue{{Id: 1, Value: 0}, {Id: 2, Value: 100}}},
		{Id: 2, LowerBoundary: 1500, Incentives: []ucapi.IncentiveValue{{Id: 1, Value: 0.0003}, {Id: 2, Value: 40}}},
	}

	return []ucapi.IncentiveTableSlot{
		{Start: now.Add(-time.Minute), Tiers: tiers},
		{Start: now.Add(12 * time.Hour), End: now.Add(48 * time.Hour), Tiers: tiers},
	}
}

func (s *CemITPCMSuite) Test_IncentiveTableState() {
	_, err := s.sut.CommittedIncentiveTableRequested(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)
	_, err = s.sut.CommittedIncentiveTableWriteable(s.heatPumpEntity)
	assert.NotNil(s.T(), err)
	_, err = s.sut.PreliminaryIncentiveTableWriteable(s.heatPumpEntity)
	assert.NotNil(s.T(), err)

	s.setTariffDescriptions(true, true, false)

	requested, err := s.sut.CommittedIncentiveTableRequested(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.True(s.T(), requested)

	writeable, err := s.sut.CommittedIncentiveTableWriteable(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.True(s.T(), writeable)

	writeable, err = s.sut.PreliminaryIncentiveTableWriteable(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.False(s.T(), writeable)
}

func (s *CemITPCMSuite) Test_IncentiveTableConstraints() {
	_, err := s.sut.CommittedIncentiveTableConstraints(s.heatPumpEntity)
	assert.NotNil(s.T(), err)

	s.setTariffDescriptions(true, true, true)

	constraints, err := s.sut.CommittedIncentiveTableConstraints(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), ucapi.IncentiveTableConstraints{MaxTiers: 3, MaxBoundariesPerTier: 1, MaxIncentivesPerTier: 2, MaxSlots: 10}, constraints)

	constraints, err = s.sut.PreliminaryIncentiveTableConstraints(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), ucapi.IncentiveTableConstraints{MaxTiers: 5}, constraints)
}

func (s *CemITPCMSuite) Test_WriteIncentiveTable() {
	now := time.Now()

	err := s.sut.WriteCommittedIncentiveTable(s.mockRemoteEntity, testDescription(), testSlots(now))
	assert.NotNil(s.T(), err)

	err = s.sut.WriteCommittedIncentiveTable(s.heatPumpEntity, testDescription(), testSlots(now))
	assert.NotNil(s.T(), err)

	// [ITPCM-006IT_UNMODIFIABLE], [ITPCM-037PIT_UNMODIFIABLE]
	s.setTariffDescriptions(false, false, false)
	err = s.sut.WriteCommittedIncentiveTable(s.heatPumpEntity, testDescription(), testSlots(now))
	assert.NotNil(s.T(), err)
	err = s.sut.WritePreliminaryIncentiveTable(s.heatPumpEntity, testDescription(), testSlots(now))
	assert.NotNil(s.T(), err)

	s.setTariffDescriptions(true, true, true)

	err = s.sut.WriteCommittedIncentiveTable(s.heatPumpEntity, ucapi.IncentiveTariffDescription{}, testSlots(now))
	assert.NotNil(s.T(), err)
	assert.False(s.T(), s.sut.isPending(s.heatPumpEntity, model.ScopeTypeTypeSimpleCommittedIncentiveTable))

	// the write stays pending for the maximum response delay of the remote feature
	feature := s.heatPumpEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)
	feature.SetMaxResponseDelay(util.Ptr(model.MaxResponseDelayType("PT30S")))

	sent := len(s.sentMessages)
	err = s.sut.WriteCommittedIncentiveTable(s.heatPumpEntity, testDescription(), testSlots(now))
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), sent+2, len(s.sentMessages))
	assert.True(s.T(), s.sut.isPending(s.heatPumpEntity, model.ScopeTypeTypeSimpleCommittedIncentiveTable))
	deadline, _ := s.sut.pending.Load(pendingKey{entity: s.heatPumpEntity, scope: model.ScopeTypeTypeSimpleCommittedIncentiveTable})
	assert.WithinDuration(s.T(), time.Now().Add(30*time.Second), deadline.(time.Time), time.Second)

	// delete-add pattern on the committed tariff only
	desc := string(s.sentMessages[sent])
	for _, item := range []string{`"incentiveTableDescriptionData"`, `"delete"`, `"tariffId":1`, `"label":"Grid power"`, `"unit":"Wh"`, `"unit":"pct"`, `"currency":"EUR"`} {
		assert.Contains(s.T(), desc, item)
	}
	assert.NotContains(s.T(), desc, `"tariffId":2`)

	values := string(s.sentMessages[sent+1])
	for _, item := range []string{`"incentiveTableData"`, `"delete"`, `"tariffId":1`, `"timeSlotId":1`, `"endTime"`, `"number":1500,"scale":0`, `"number":3,"scale":-4`} {
		assert.Contains(s.T(), values, item)
	}

	err = s.sut.WritePreliminaryIncentiveTable(s.heatPumpEntity, testDescription(), testSlots(now))
	assert.Nil(s.T(), err)
	assert.Contains(s.T(), string(s.sentMessages[len(s.sentMessages)-1]), `"tariffId":2`)
}

func (s *CemITPCMSuite) Test_ValidateIncentiveTable() {
	now := time.Now()
	constraints := ucapi.IncentiveTableConstraints{MaxTiers: 3, MaxIncentivesPerTier: 2, MaxSlots: 2}

	assert.Nil(s.T(), validateIncentiveTable(testDescription(), testSlots(now), constraints, now))

	tests := []struct {
		name   string
		modify func(*ucapi.IncentiveTariffDescription, *[]ucapi.IncentiveTableSlot)
	}{
		{"no tiers", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) { d.Tiers = nil }},
		{"too many tiers", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers = append(d.Tiers, d.Tiers[0], d.Tiers[0])
		}},
		{"duplicate tier", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) { d.Tiers[1].Id = 1 }},
		{"tier type", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers[0].Type = model.TierTypeTypeFixedCost
		}},
		{"boundary unit", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers[0].Boundaries[0].Unit = model.UnitOfMeasurementTypeWh
		}},
		{"too many incentives", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers[0].Incentives = append(d.Tiers[0].Incentives, ucapi.IncentiveDescription{Id: 3, Type: model.IncentiveTypeTypeCo2Emission})
		}},
		{"missing price", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers[0].Incentives[0].Type = model.IncentiveTypeTypeCo2Emission
		}},
		{"missing currency", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers[0].Incentives[0].Currency = ""
		}},
		{"duplicate incentive type", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers[0].Incentives[1].Type = model.IncentiveTypeTypeAbsoluteCost
		}},
		{"differing incentive types", func(d *ucapi.IncentiveTariffDescription, _ *[]ucapi.IncentiveTableSlot) {
			d.Tiers[1].Incentives[1].Type = model.IncentiveTypeTypeCo2Emission
		}},
		{"no slots", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) { *s = nil }},
		{"too many slots", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			*s = append([]ucapi.IncentiveTableSlot{(*s)[0]}, *s...)
		}},
		{"starts in the future", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[0].Start = now.Add(time.Minute)
		}},
		{"first slot ended", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[0].Start = now.Add(-2 * time.Hour)
			(*s)[1].Start = now.Add(-time.Hour)
		}},
		{"unordered slots", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[1].End = (*s)[1].Start
		}},
		{"shorter than 24h", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[1].End = now.Add(23 * time.Hour)
		}},
		{"longer than 7 days", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[1].End = now.Add(8 * 24 * time.Hour)
		}},
		{"unknown tier", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[0].Tiers = []ucapi.IncentiveTableTier{{Id: 9, Incentives: (*s)[0].Tiers[0].Incentives}}
		}},
		{"negative boundary", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[0].Tiers = []ucapi.IncentiveTableTier{{Id: 1, LowerBoundary: -1, Incentives: (*s)[0].Tiers[0].Incentives}}
		}},
		{"overlapping boundaries", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[0].Tiers = []ucapi.IncentiveTableTier{
				{Id: 1, Incentives: (*s)[0].Tiers[0].Incentives},
				{Id: 2, Incentives: (*s)[0].Tiers[0].Incentives},
			}
		}},
		{"missing incentive value", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[0].Tiers = []ucapi.IncentiveTableTier{{Id: 1, Incentives: []ucapi.IncentiveValue{{Id: 1}}}}
		}},
		{"renewable percentage out of range", func(_ *ucapi.IncentiveTariffDescription, s *[]ucapi.IncentiveTableSlot) {
			(*s)[0].Tiers = []ucapi.IncentiveTableTier{{Id: 1, Incentives: []ucapi.IncentiveValue{{Id: 1}, {Id: 2, Value: 101}}}}
		}},
	}

	for _, tc := range tests {
		s.T().Run(tc.name, func(t *testing.T) {
			description := testDescription()
			slots := testSlots(now)
			tc.modify(&description, &slots)
			assert.NotNil(t, validateIncentiveTable(description, slots, constraints, now))
		})
	}
}

func (s *CemITPCMSuite) Test_PowerPlan() {
	_, err := s.sut.CommittedPowerPlan(s.mockRemoteEntity)
	assert.NotNil(s.T(), err)

	_, err = s.sut.CommittedPowerPlan(s.heatPumpEntity)
	assert.NotNil(s.T(), err)

	descData := &model.TimeSeriesDescriptionListDataType{
		TimeSeriesDescriptionData: []model.TimeSeriesDescriptionDataType{
			{
				TimeSeriesId:   util.Ptr(model.TimeSeriesIdType(1)),
				TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypePlan),
				Unit:           util.Ptr(model.UnitOfMeasurementTypeW),
				ScopeType:      util.Ptr(model.ScopeTypeTypeCommittedPowerPlan),
			},
			{
				TimeSeriesId:   util.Ptr(model.TimeSeriesIdType(2)),
				TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypePlan),
				Unit:           util.Ptr(model.UnitOfMeasurementTypeW),
				ScopeType:      util.Ptr(model.ScopeTypeTypePreliminaryPowerPlan),
			},
		},
	}
	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.heatPumpEntity, model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeTimeSeriesDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	start := time.Date(2026, 7, 15, 20, 0, 0, 0, time.UTC)
	data := &model.TimeSeriesListDataType{
		TimeSeriesData: []model.TimeSeriesDataType{
			{
				TimeSeriesId: util.Ptr(model.TimeSeriesIdType(1)),
				TimeSeriesSlot: []model.TimeSeriesSlotType{
					{
						TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(0)),
						TimePeriod:       &model.TimePeriodType{StartTime: model.NewAbsoluteOrRelativeTimeTypeFromTime(start)},
						Duration:         model.NewDurationType(time.Hour),
						Value:            model.NewScaledNumberType(2000),
						MinValue:         model.NewScaledNumberType(1000),
						MaxValue:         model.NewScaledNumberType(3000),
					},
					{
						TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(1)),
						TimePeriod:       &model.TimePeriodType{StartTime: model.NewAbsoluteOrRelativeTimeTypeFromTime(start.Add(time.Hour))},
						Duration:         model.NewDurationType(2 * time.Hour),
						Value:            model.NewScaledNumberType(0),
					},
				},
			},
			{
				TimeSeriesId: util.Ptr(model.TimeSeriesIdType(2)),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeTimeSeriesListData, data, nil, nil)
	assert.Nil(s.T(), fErr)

	plan, err := s.sut.CommittedPowerPlan(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), ucapi.ChargePlan{Slots: []ucapi.ChargePlanSlotValue{
		{Start: start, End: start.Add(time.Hour), Value: 2000, MinValue: 1000, MaxValue: 3000},
		{Start: start.Add(time.Hour), End: start.Add(3 * time.Hour)},
	}}, plan)

	// [ITPCM-038PPLAN_DEL_POWER] an empty preliminary power plan
	plan, err = s.sut.PreliminaryPowerPlan(s.heatPumpEntity)
	assert.Nil(s.T(), err)
	assert.Empty(s.T(), plan.Slots)

	// slots without duration are invalid
	data.TimeSeriesData[0].TimeSeriesSlot[0].Duration = nil
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeTimeSeriesListData, data, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err = s.sut.CommittedPowerPlan(s.heatPumpEntity)
	assert.NotNil(s.T(), err)
}

// The late result of an older write must keep the key of a newer write for the
// same table, which is the normal case after one unanswered write.
func (s *CemITPCMSuite) Test_LateResultKeepsANewerPendingWrite() {
	key := pendingKey{entity: s.heatPumpEntity, scope: model.ScopeTypeTypeSimpleCommittedIncentiveTable}
	older := time.Now().Add(time.Minute)
	newer := time.Now().Add(2 * time.Minute)
	s.sut.pending.Store(key, older)
	s.sut.pending.Store(key, newer)

	s.sut.clearWrite(key, older)
	assert.True(s.T(), s.sut.isPending(s.heatPumpEntity, model.ScopeTypeTypeSimpleCommittedIncentiveTable))

	s.sut.clearWrite(key, newer)
	assert.False(s.T(), s.sut.isPending(s.heatPumpEntity, model.ScopeTypeTypeSimpleCommittedIncentiveTable))
}

// A write the remote never answers must not suppress updateRequired forever:
// past the TTL the key is dropped, and the next notify flows again.
func (s *CemITPCMSuite) Test_PendingWriteExpires() {
	key := pendingKey{entity: s.heatPumpEntity, scope: model.ScopeTypeTypeSimpleCommittedIncentiveTable}
	s.sut.pending.Store(key, time.Now().Add(-time.Second))

	assert.False(s.T(), s.sut.isPending(s.heatPumpEntity, model.ScopeTypeTypeSimpleCommittedIncentiveTable))

	_, still := s.sut.pending.Load(key)
	assert.False(s.T(), still, "an expired key must be removed, not just ignored")
}
