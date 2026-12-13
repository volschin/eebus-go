package tout

import (
	"errors"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

const (
	maxTiers      = 5          // [TOUT-003]: SHALL support 3, SHOULD support 5 tiers
	maxBoundaries = 1          // Table 20 maxBoundariesPerTier
	maxIncentives = 1          // Table 20 maxIncentivesPerTier
	maxSlots      = 7 * 24 * 4 // the spec gives no value, allow 7 days of 15 minute slots
)

type tariff struct {
	id         model.TariffIdType
	scope      model.ScopeTypeType
	scenario   uint
	production bool
}

var allTariffs = []tariff{
	{1, model.ScopeTypeTypeIncentiveTableEnConsWithPoETF, 1, false},
	{2, model.ScopeTypeTypeIncentiveTableEnProdWithPoETF, 1, true},
	{3, model.ScopeTypeTypeIncentiveTableEnConsWithPoE, 2, false},
	{4, model.ScopeTypeTypeIncentiveTableEnProdWithPoE, 2, true},
	{5, model.ScopeTypeTypeIncentiveTableEnConsWithTF, 3, false},
	{6, model.ScopeTypeTypeIncentiveTableEnProdWithTF, 3, true},
}

type TOUT struct {
	*usecase.UseCaseBase

	// serializes the read, merge and write of the function data
	mux sync.Mutex

	tariffs []tariff
}

var _ ucapi.CemTOUTInterface = (*TOUT)(nil)

// Add support for the Time of Use Tariff (TOUT) use case as a CEM actor; offer the production
// tariffs only if the building has energy producing appliances, eventCB is optional
func NewTOUT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback, production bool) *TOUT {
	validActorTypes := []model.UseCaseActorType{
		model.UseCaseActorTypeEnergyBroker,
		model.UseCaseActorTypeTransmissionBroker,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{Scenario: model.UseCaseScenarioSupportType(1), Mandatory: true},
		{Scenario: model.UseCaseScenarioSupportType(2), Mandatory: true},
		{Scenario: model.UseCaseScenarioSupportType(3), Mandatory: true},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeCEM,
		model.UseCaseNameTypeTimeOfUseTariff,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		nil,
		true,
	)

	uc := &TOUT{UseCaseBase: usecase}
	for _, t := range allTariffs {
		if production || !t.production {
			uc.tariffs = append(uc.tariffs, t)
		}
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *TOUT) AddFeatures() error {
	f := e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)
	if f == nil {
		return errors.New("could not add feature: " + string(model.FeatureTypeTypeIncentiveTable))
	}

	f.AddFunctionType(model.FunctionTypeIncentiveTableDescriptionData, true, true)
	f.AddFunctionType(model.FunctionTypeIncentiveTableConstraintsData, true, false)
	f.AddFunctionType(model.FunctionTypeIncentiveTableData, true, true)
	if err := f.AddWriteApprovalCallback(e.writeCB); err != nil {
		return err
	}

	it, err := server.NewIncentiveTable(e.LocalEntity)
	if err != nil {
		return err
	}

	var descriptions []model.IncentiveTableDescriptionType
	var constraints []model.IncentiveTableConstraintsType
	for _, t := range e.tariffs {
		descriptions = append(descriptions, model.IncentiveTableDescriptionType{
			TariffDescription: &model.TariffDescriptionDataType{
				TariffId:        util.Ptr(t.id),
				TariffWriteable: util.Ptr(true),
				UpdateRequired:  util.Ptr(false),
				ScopeType:       util.Ptr(t.scope),
				SlotIdSupport:   util.Ptr(true),
			},
		})
		constraints = append(constraints, model.IncentiveTableConstraintsType{
			Tariff: &model.TariffDataType{TariffId: util.Ptr(t.id)},
			TariffConstraints: &model.TariffOverallConstraintsDataType{
				MaxTiersPerTariff:    util.Ptr(model.TierCountType(maxTiers)),
				MaxBoundariesPerTier: util.Ptr(model.TierBoundaryCountType(maxBoundaries)),
				MaxIncentivesPerTier: util.Ptr(model.IncentiveCountType(maxIncentives)),
			},
			IncentiveSlotConstraints: &model.TimeTableConstraintsDataType{
				SlotCountMax: util.Ptr(model.TimeSlotCountType(maxSlots)),
			},
		})
	}
	it.SetDescriptions(descriptions)
	it.SetConstraints(constraints)

	return nil
}

func (e *TOUT) tariffForId(id *model.TariffIdType) (tariff, bool) {
	for _, t := range e.tariffs {
		if id != nil && t.id == *id {
			return t, true
		}
	}
	return tariff{}, false
}

func indexOf(descriptions []model.IncentiveTableDescriptionType, id model.TariffIdType) int {
	return slices.IndexFunc(descriptions, func(d model.IncentiveTableDescriptionType) bool {
		return d.TariffDescription.TariffId != nil && *d.TariffDescription.TariffId == id
	})
}

// set updateRequired on a copy, the tariff description is shared with the feature data
func setUpdateRequired(description *model.IncentiveTableDescriptionType, value bool) {
	td := *description.TariffDescription
	td.UpdateRequired = util.Ptr(value)
	description.TariffDescription = &td
}

// only the first remote entity of each broker actor may write ([TOUT] 2.2.1),
// scenarios 1 and 2 belong to the Energy Broker, scenario 3 to the Transmission Broker
func (e *TOUT) isResponsible(entity spineapi.EntityRemoteInterface, scenario uint) bool {
	actorScenarios := []uint{1, 2}
	if scenario == 3 {
		actorScenarios = []uint{3}
	}

	for _, item := range e.RemoteEntitiesScenarios() {
		if !slices.ContainsFunc(item.Scenarios, func(s uint) bool { return slices.Contains(actorScenarios, s) }) {
			continue
		}
		return entity != nil && reflect.DeepEqual(item.Entity.Address(), entity.Address()) &&
			slices.Contains(item.Scenarios, scenario)
	}

	return false
}

// callback invoked on incoming write messages to the IncentiveTable server feature
func (e *TOUT) writeCB(msg *spineapi.Message) {
	// without a msg counter spine has no pending approval to answer
	if msg.RequestHeader == nil || msg.RequestHeader.MsgCounter == nil {
		return
	}

	e.mux.Lock()
	defer e.mux.Unlock()

	result := model.ErrorType{ErrorNumber: model.ErrorNumberType(0)}
	if err := e.mergeWrite(msg, time.Now()); err != nil {
		logging.Log().Debugf("TOUT writeCB: %s", err.Error())
		result.ErrorNumber = model.ErrorNumberType(7)
		result.Description = util.Ptr(model.DescriptionType(err.Error()))
	}

	f := e.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)
	f.ApproveOrDenyWrite(msg, result)
}

// validate the write and replace it with a full write of the merged function data: a broker only
// changes its own tariffs and the CEM owns the tariff descriptions. A full write only replaces the
// tariffs it names, like the delete-add pattern of spec 3.4.1.4.1.2
func (e *TOUT) mergeWrite(msg *spineapi.Message, now time.Time) error {
	it, err := server.NewIncentiveTable(e.LocalEntity)
	if err != nil {
		return err
	}

	descriptions, err := it.GetDescriptionsForFilter(model.TariffDescriptionDataType{})
	if err != nil {
		return err
	}

	partial := msg.FilterPartial != nil || msg.FilterDelete != nil

	var written []model.TariffIdType
	writes := func(id *model.TariffIdType) error {
		if _, ok := e.tariffForId(id); !ok {
			return errors.New("unknown tariff")
		}
		written = append(written, *id)
		return nil
	}

	// a tariff is changed if the write names it or the merged data differs, only its broker may do that
	changed := func(t tariff, differs bool) (bool, error) {
		if !differs && !slices.Contains(written, t.id) {
			return false, nil
		}
		if !e.isResponsible(msg.EntityRemote, t.scenario) {
			return false, errors.New("not the responsible broker for this tariff")
		}
		return true, nil
	}

	switch {
	case msg.Cmd.IncentiveTableDescriptionData != nil:
		data := msg.Cmd.IncentiveTableDescriptionData
		merged := data.IncentiveTableDescription
		for _, item := range merged {
			if item.TariffDescription == nil {
				return errors.New("missing tariffDescription")
			}
			if err := writes(item.TariffDescription.TariffId); err != nil {
				return err
			}
		}
		if partial {
			current := model.IncentiveTableDescriptionDataType{IncentiveTableDescription: descriptions}
			result, ok := current.UpdateList(true, false, data, msg.FilterPartial, msg.FilterDelete, nil)
			if !ok {
				return errors.New("unsupported partial write")
			}
			merged = result.([]model.IncentiveTableDescriptionType)
		}

		for i, d := range descriptions {
			t, _ := e.tariffForId(d.TariffDescription.TariffId)
			index := indexOf(merged, t.id)
			if index < 0 && !partial {
				continue
			}

			// a delete only removes the tiers
			var tiers []model.IncentiveTableDescriptionTierType
			if index >= 0 {
				tiers = merged[index].Tier
			}

			if ok, err := changed(t, !reflect.DeepEqual(tiers, d.Tier)); err != nil {
				return err
			} else if !ok {
				continue
			}
			if index >= 0 {
				if err := validateDescription(tiers); err != nil {
					return err
				}
			}
			descriptions[i].Tier = tiers
			setUpdateRequired(&descriptions[i], false)
		}
		data.IncentiveTableDescription = descriptions

	case msg.Cmd.IncentiveTableData != nil:
		data := msg.Cmd.IncentiveTableData
		merged := data.IncentiveTable
		for _, item := range merged {
			if item.Tariff == nil {
				return errors.New("missing tariff")
			}
			if err := writes(item.Tariff.TariffId); err != nil {
				return err
			}
		}
		tables, _ := it.GetData()
		if partial {
			current := model.IncentiveTableDataType{IncentiveTable: tables}
			result, ok := current.UpdateList(true, false, data, msg.FilterPartial, msg.FilterDelete, nil)
			if !ok {
				return errors.New("unsupported partial write")
			}
			merged = result.([]model.IncentiveTableType)
		}

		var result []model.IncentiveTableType
		for i, d := range descriptions {
			t, _ := e.tariffForId(d.TariffDescription.TariffId)
			old, table := tableFor(tables, t.id), tableFor(merged, t.id)
			if table == nil && !partial {
				table = old
			}

			ok, err := changed(t, !reflect.DeepEqual(old, table))
			if err != nil {
				return err
			}
			if ok {
				if table != nil {
					current := *table
					current.IncentiveSlot = currentSlots(table.IncentiveSlot, now)
					if err := validateTable(current, d.Tier, t.production, now); err != nil {
						return err
					}
					table = &current
				}
				setUpdateRequired(&descriptions[i], false)
			}
			if table != nil {
				result = append(result, *table)
			}
		}
		data.IncentiveTable = result
		it.SetDescriptions(descriptions)

	default:
		return errors.New("unsupported function")
	}

	msg.FilterPartial, msg.FilterDelete = nil, nil

	return nil
}

func tableFor(tables []model.IncentiveTableType, id model.TariffIdType) *model.IncentiveTableType {
	index := slices.IndexFunc(tables, func(table model.IncentiveTableType) bool {
		return table.Tariff != nil && table.Tariff.TariffId != nil && *table.Tariff.TariffId == id
	})
	if index < 0 {
		return nil
	}
	return &tables[index]
}

// sort the slots by start time and drop those which ended, spec 3.4.1.4.1.2 "past slots"
func currentSlots(slots []model.IncentiveTableIncentiveSlotType, now time.Time) []model.IncentiveTableIncentiveSlotType {
	start := func(slot model.IncentiveTableIncentiveSlotType) time.Time {
		if slot.TimeInterval == nil {
			return time.Time{}
		}
		t, _ := dateTime(slot.TimeInterval.StartTime)
		return t
	}

	slots = slices.Clone(slots)
	slices.SortStableFunc(slots, func(a, b model.IncentiveTableIncentiveSlotType) int { return start(a).Compare(start(b)) })
	// slots without start time are left for the validation to reject
	for len(slots) > 1 && !start(slots[0]).IsZero() && !start(slots[1]).After(now) {
		slots = slots[1:]
	}

	return slots
}
