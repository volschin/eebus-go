package tout

import (
	"time"

	"github.com/evcc-io/eebus-go/features/server"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemTOUTSuite) Test_AddFeatures() {
	it, err := server.NewIncentiveTable(s.sut.LocalEntity)
	assert.Nil(s.T(), err)

	descriptions, err := it.GetDescriptionsForFilter(model.TariffDescriptionDataType{})
	assert.Nil(s.T(), err)
	assert.Len(s.T(), descriptions, 6)
	for i, d := range descriptions {
		assert.Equal(s.T(), allTariffs[i].id, *d.TariffDescription.TariffId)
		assert.Equal(s.T(), allTariffs[i].scope, *d.TariffDescription.ScopeType)
		assert.True(s.T(), *d.TariffDescription.TariffWriteable)
		assert.False(s.T(), *d.TariffDescription.UpdateRequired)
		assert.True(s.T(), *d.TariffDescription.SlotIdSupport)
	}

	constraints, err := it.GetConstraints()
	assert.Nil(s.T(), err)
	assert.Len(s.T(), constraints, 6)
	assert.Equal(s.T(), model.TierCountType(5), *constraints[0].TariffConstraints.MaxTiersPerTariff)
	assert.Equal(s.T(), model.TierBoundaryCountType(1), *constraints[0].TariffConstraints.MaxBoundariesPerTier)
	assert.Equal(s.T(), model.IncentiveCountType(1), *constraints[0].TariffConstraints.MaxIncentivesPerTier)
	assert.Equal(s.T(), model.TimeSlotCountType(maxSlots), *constraints[0].IncentiveSlotConstraints.SlotCountMax)

	ops := s.localFeature.Operations()
	assert.True(s.T(), ops[model.FunctionTypeIncentiveTableDescriptionData].Write())
	assert.False(s.T(), ops[model.FunctionTypeIncentiveTableConstraintsData].Write())
	assert.True(s.T(), ops[model.FunctionTypeIncentiveTableData].Write())
	// Table 18: partial write is mandatory
	assert.True(s.T(), ops[model.FunctionTypeIncentiveTableDescriptionData].WritePartial())
	assert.True(s.T(), ops[model.FunctionTypeIncentiveTableData].WritePartial())
}

func (s *CemTOUTSuite) Test_ConsumptionOnly() {
	sut := NewTOUT(s.sut.LocalEntity, nil, false)
	assert.Len(s.T(), sut.tariffs, 3)
	for _, t := range sut.tariffs {
		assert.False(s.T(), t.production)
	}
}

func (s *CemTOUTSuite) Test_isResponsible() {
	assert.False(s.T(), s.sut.isResponsible(s.energyBroker, 1))

	s.announce([]model.UseCaseScenarioSupportType{1, 2}, []model.UseCaseScenarioSupportType{3})
	assert.True(s.T(), s.sut.isResponsible(s.energyBroker, 1))
	assert.True(s.T(), s.sut.isResponsible(s.energyBroker, 2))
	assert.False(s.T(), s.sut.isResponsible(s.energyBroker, 3))
	assert.True(s.T(), s.sut.isResponsible(s.transmissionBroker, 3))
	assert.False(s.T(), s.sut.isResponsible(s.transmissionBroker, 1))
	assert.False(s.T(), s.sut.isResponsible(nil, 1))

	// a second Energy Broker is not accepted, [TOUT] 2.2.1
	s.announce([]model.UseCaseScenarioSupportType{1}, []model.UseCaseScenarioSupportType{2})
	assert.True(s.T(), s.sut.isResponsible(s.energyBroker, 1))
	assert.False(s.T(), s.sut.isResponsible(s.transmissionBroker, 2))
}

// write through the spine write approval of the local feature
func (s *CemTOUTSuite) Test_Write() {
	s.announce([]model.UseCaseScenarioSupportType{1}, []model.UseCaseScenarioSupportType{3})
	now := time.Now().UTC().Truncate(time.Second)

	s.localFeature.HandleMessage(s.writeMsg(s.energyBroker, 1, model.CmdType{
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: []model.IncentiveTableDescriptionType{description(1)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
		return err == nil
	}, time.Second, 10*time.Millisecond)

	assert.Nil(s.T(), s.sut.RequestIncentiveTableUpdate(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF))
	desc, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)
	assert.True(s.T(), *desc.TariffDescription.UpdateRequired)

	s.localFeature.HandleMessage(s.writeMsg(s.energyBroker, 2, model.CmdType{
		IncentiveTableData: &model.IncentiveTableDataType{
			IncentiveTable: []model.IncentiveTableType{table(1, now, false)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
		return err == nil
	}, time.Second, 10*time.Millisecond)

	// a successful update resets the update request, [TOUT-016]
	desc, err = s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)
	assert.False(s.T(), *desc.TariffDescription.UpdateRequired)

	// a full write of the Transmission Broker keeps the tariffs of the Energy Broker
	s.localFeature.HandleMessage(s.writeMsg(s.transmissionBroker, 3, model.CmdType{
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: []model.IncentiveTableDescriptionType{description(5)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithTF)
		return err == nil
	}, time.Second, 10*time.Millisecond)
	_, err = s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)

	s.localFeature.HandleMessage(s.writeMsg(s.transmissionBroker, 4, model.CmdType{
		IncentiveTableData: &model.IncentiveTableDataType{
			IncentiveTable: []model.IncentiveTableType{table(5, now, false)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithTF)
		return err == nil
	}, time.Second, 10*time.Millisecond)
	_, err = s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)

	slots := func() int {
		table, _ := s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
		return len(table.IncentiveSlot)
	}
	assert.Equal(s.T(), 2, slots())

	// a partial write appends a slot, spec 3.4.1.4.1.2
	appended := table(1, now, false)
	appended.IncentiveSlot = appended.IncentiveSlot[1:]
	appended.IncentiveSlot[0].TimeInterval = &model.TimeTableDataType{
		TimeSlotId: util.Ptr(model.TimeSlotIdType(3)),
		StartTime:  &model.AbsoluteOrRecurringTimeType{DateTime: model.NewDateTimeTypeFromTime(now.Add(25 * time.Hour))},
		EndTime:    &model.AbsoluteOrRecurringTimeType{DateTime: model.NewDateTimeTypeFromTime(now.Add(49 * time.Hour))},
	}
	msg := s.writeMsg(s.energyBroker, 5, model.CmdType{
		IncentiveTableData: &model.IncentiveTableDataType{IncentiveTable: []model.IncentiveTableType{appended}},
	})
	msg.FilterPartial = model.NewFilterTypePartial()
	s.localFeature.HandleMessage(msg)
	assert.Eventually(s.T(), func() bool { return slots() == 3 }, time.Second, 10*time.Millisecond)

	// the delete-add pattern replaces the table of the tariff
	msg = s.writeMsg(s.energyBroker, 6, model.CmdType{
		IncentiveTableData: &model.IncentiveTableDataType{IncentiveTable: []model.IncentiveTableType{table(1, now, false)}},
	})
	msg.FilterPartial = model.NewFilterTypePartial()
	msg.FilterDelete = &model.FilterType{
		CmdControl: &model.CmdControlType{Delete: &model.ElementTagType{}},
		IncentiveTableDataSelectors: &model.IncentiveTableDataSelectorsType{
			Tariff: &model.TariffListDataSelectorsType{TariffId: util.Ptr(model.TariffIdType(1))},
		},
	}
	s.localFeature.HandleMessage(msg)
	assert.Eventually(s.T(), func() bool { return slots() == 2 }, time.Second, 10*time.Millisecond)
	_, err = s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithTF)
	assert.Nil(s.T(), err)

	// the Transmission Broker must not write the tariffs of the Energy Broker
	s.sut.writeCB(s.writeMsg(s.transmissionBroker, 7, model.CmdType{
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: []model.IncentiveTableDescriptionType{{
				TariffDescription: &model.TariffDescriptionDataType{TariffId: util.Ptr(model.TariffIdType(1))},
				Tier:              []model.IncentiveTableDescriptionTierType{descriptionTier(7)},
			}},
		},
	}))
	desc, err = s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)
	assert.Len(s.T(), desc.Tier, 2)

	assert.Contains(s.T(), s.receivedEvents(), DataUpdateIncentiveTableDescription)
	assert.Contains(s.T(), s.receivedEvents(), DataUpdateIncentiveTable)

	// no msg counter, no approval to answer
	s.sut.writeCB(&spineapi.Message{})
}

func (s *CemTOUTSuite) Test_mergeWrite() {
	s.announce([]model.UseCaseScenarioSupportType{1, 2}, []model.UseCaseScenarioSupportType{3})
	now := time.Now().UTC().Truncate(time.Second)

	descriptions := func(items ...model.IncentiveTableDescriptionType) model.CmdType {
		return model.CmdType{IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{IncentiveTableDescription: items}}
	}
	tables := func(items ...model.IncentiveTableType) model.CmdType {
		return model.CmdType{IncentiveTableData: &model.IncentiveTableDataType{IncentiveTable: items}}
	}

	invalid := description(3)
	invalid.Tier = nil

	for _, tc := range []struct {
		name   string
		entity spineapi.EntityRemoteInterface
		cmd    model.CmdType
	}{
		{"unknown tariff", s.energyBroker, descriptions(description(9))},
		{"not responsible", s.transmissionBroker, descriptions(description(1))},
		{"missing tariffDescription", s.energyBroker, descriptions(model.IncentiveTableDescriptionType{})},
		{"invalid tiers", s.energyBroker, descriptions(invalid)},
		{"missing tariff", s.energyBroker, tables(model.IncentiveTableType{})},
		{"slots without tiers", s.energyBroker, tables(table(1, now, false))},
		{"unsupported function", s.energyBroker, model.CmdType{IncentiveTableConstraintsData: &model.IncentiveTableConstraintsDataType{}}},
	} {
		assert.NotNil(s.T(), s.sut.mergeWrite(s.writeMsg(tc.entity, 1, tc.cmd), now), tc.name)
	}

	// a partial write may only change the own tariffs
	msg := s.writeMsg(s.transmissionBroker, 1, descriptions(description(1)))
	msg.FilterPartial = model.NewFilterTypePartial()
	assert.NotNil(s.T(), s.sut.mergeWrite(msg, now))

	// deleting single elements is not supported
	msg = s.writeMsg(s.energyBroker, 1, descriptions())
	msg.FilterDelete = &model.FilterType{IncentiveTableDescriptionDataElements: &model.IncentiveTableDescriptionDataElementsType{}}
	assert.NotNil(s.T(), s.sut.mergeWrite(msg, now))

	// a partial write adds a tier and keeps the tariff description of the CEM
	msg = s.writeMsg(s.energyBroker, 1, descriptions(model.IncentiveTableDescriptionType{
		TariffDescription: &model.TariffDescriptionDataType{TariffId: util.Ptr(model.TariffIdType(1)), TariffWriteable: util.Ptr(false)},
		Tier:              []model.IncentiveTableDescriptionTierType{descriptionTier(3)},
	}))
	msg.FilterPartial = model.NewFilterTypePartial()
	assert.Nil(s.T(), s.sut.mergeWrite(msg, now))
	assert.Nil(s.T(), msg.FilterPartial)
	partial := msg.Cmd.IncentiveTableDescriptionData.IncentiveTableDescription
	assert.Len(s.T(), partial, 6)
	assert.Len(s.T(), partial[0].Tier, 1)
	assert.True(s.T(), *partial[0].TariffDescription.TariffWriteable)

	// the merged write contains all tariffs with the server owned fields
	msg = s.writeMsg(s.energyBroker, 1, descriptions(description(2)))
	assert.Nil(s.T(), s.sut.mergeWrite(msg, now))
	merged := msg.Cmd.IncentiveTableDescriptionData.IncentiveTableDescription
	assert.Len(s.T(), merged, 6)
	assert.Equal(s.T(), model.ScopeTypeTypeIncentiveTableEnProdWithPoETF, *merged[1].TariffDescription.ScopeType)
	assert.Len(s.T(), merged[1].Tier, 2)

	// the feature data is unchanged until spine applies the approved write
	_, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnProdWithPoETF)
	assert.NotNil(s.T(), err)
}
