package tout

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	shipmocks "github.com/evcc-io/ship-go/mocks"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/spine"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

const remoteSki string = "testremoteski"

func TestCemTOUTSuite(t *testing.T) {
	suite.Run(t, new(CemTOUTSuite))
}

type CemTOUTSuite struct {
	suite.Suite

	sut *TOUT

	service api.ServiceInterface

	localFeature spineapi.FeatureLocalInterface
	remoteDevice spineapi.DeviceRemoteInterface

	// remote entities of the Energy Broker and the Transmission Broker
	energyBroker, transmissionBroker spineapi.EntityRemoteInterface

	eventsMux sync.Mutex
	events    []api.EventType
}

func (s *CemTOUTSuite) Event(ski string, device spineapi.DeviceRemoteInterface, entity spineapi.EntityRemoteInterface, event api.EventType) {
	s.eventsMux.Lock()
	defer s.eventsMux.Unlock()
	s.events = append(s.events, event)
}

func (s *CemTOUTSuite) receivedEvents() []api.EventType {
	s.eventsMux.Lock()
	defer s.eventsMux.Unlock()
	return slices.Clone(s.events)
}

func (s *CemTOUTSuite) BeforeTest(suiteName, testName string) {
	// an event of the previous test may still be delivered
	s.eventsMux.Lock()
	s.events = nil
	s.eventsMux.Unlock()
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(s.T())
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	s.service = service.NewService(configuration, serviceHandler)
	_ = s.service.Setup()

	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	s.sut = NewTOUT(localEntity, s.Event, true)
	assert.Nil(s.T(), s.sut.AddFeatures())
	s.sut.AddUseCase()
	s.localFeature = localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)

	s.remoteDevice = setupRemoteDevice(s.service, s.T())
	s.energyBroker = s.remoteDevice.Entity([]model.AddressEntityType{1})
	s.transmissionBroker = s.remoteDevice.Entity([]model.AddressEntityType{2})
}

// remote device with two entities, each with an IncentiveTable client feature
func setupRemoteDevice(eebusService api.ServiceInterface, t *testing.T) spineapi.DeviceRemoteInterface {
	localDevice := eebusService.LocalDevice()

	writeHandler := shipmocks.NewShipConnectionDataWriterInterface(t)
	writeHandler.EXPECT().WriteShipMessageWithPayload(mock.Anything).Return().Maybe()
	sender := spine.NewSender(writeHandler)
	remoteDevice := spine.NewDeviceRemote(localDevice, remoteSki, sender)

	deviceAddress := util.Ptr(model.AddressDeviceType("remote"))
	detailedData := &model.NodeManagementDetailedDiscoveryDataType{
		DeviceInformation: &model.NodeManagementDetailedDiscoveryDeviceInformationType{
			Description: &model.NetworkManagementDeviceDescriptionDataType{
				DeviceAddress: &model.DeviceAddressType{Device: deviceAddress},
			},
		},
	}
	for _, id := range []model.AddressEntityType{1, 2} {
		detailedData.EntityInformation = append(detailedData.EntityInformation, model.NodeManagementDetailedDiscoveryEntityInformationType{
			Description: &model.NetworkManagementEntityDescriptionDataType{
				EntityAddress: &model.EntityAddressType{Device: deviceAddress, Entity: []model.AddressEntityType{id}},
				EntityType:    util.Ptr(model.EntityTypeTypeGeneric),
			},
		})
		detailedData.FeatureInformation = append(detailedData.FeatureInformation, model.NodeManagementDetailedDiscoveryFeatureInformationType{
			Description: &model.NetworkManagementFeatureDescriptionDataType{
				FeatureAddress: &model.FeatureAddressType{
					Device:  deviceAddress,
					Entity:  []model.AddressEntityType{id},
					Feature: util.Ptr(model.AddressFeatureType(1)),
				},
				FeatureType: util.Ptr(model.FeatureTypeTypeIncentiveTable),
				Role:        util.Ptr(model.RoleTypeClient),
			},
		})
	}

	_, err := remoteDevice.AddEntityAndFeatures(true, detailedData, nil)
	assert.Nil(t, err)
	remoteDevice.UpdateDevice(detailedData.DeviceInformation.Description)
	localDevice.AddRemoteDeviceForSki(remoteSki, remoteDevice)

	return remoteDevice
}

// announce the use case support of the remote brokers
func (s *CemTOUTSuite) announce(energyBrokerScenarios, transmissionBrokerScenarios []model.UseCaseScenarioSupportType) {
	data := &model.NodeManagementUseCaseDataType{}
	for _, uc := range []struct {
		entity    spineapi.EntityRemoteInterface
		actor     model.UseCaseActorType
		scenarios []model.UseCaseScenarioSupportType
	}{
		{s.energyBroker, model.UseCaseActorTypeEnergyBroker, energyBrokerScenarios},
		{s.transmissionBroker, model.UseCaseActorTypeTransmissionBroker, transmissionBrokerScenarios},
	} {
		if len(uc.scenarios) > 0 {
			address := uc.entity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeClient).Address()
			data.AddUseCaseSupport(*address, uc.actor, model.UseCaseNameTypeTimeOfUseTariff, "1.0.0", "release", true, uc.scenarios)
		}
	}

	nodeFeature := s.remoteDevice.FeatureByAddress(&model.FeatureAddressType{
		Device:  s.remoteDevice.Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.sut.UseCaseBase.HandleEvent(spineapi.EventPayload{
		Device:     s.remoteDevice,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       data,
	})
}

// write message of a remote broker entity to the local IncentiveTable server
func (s *CemTOUTSuite) writeMsg(entity spineapi.EntityRemoteInterface, counter model.MsgCounterType, cmd model.CmdType) *spineapi.Message {
	remoteFeature := entity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeClient)
	return &spineapi.Message{
		RequestHeader: &model.HeaderType{
			AddressSource:      remoteFeature.Address(),
			AddressDestination: s.localFeature.Address(),
			MsgCounter:         util.Ptr(counter),
		},
		CmdClassifier: model.CmdClassifierTypeWrite,
		Cmd:           cmd,
		FeatureRemote: remoteFeature,
		EntityRemote:  entity,
		DeviceRemote:  s.remoteDevice,
	}
}

func descriptionTier(id uint) model.IncentiveTableDescriptionTierType {
	return model.IncentiveTableDescriptionTierType{
		TierDescription: &model.TierDescriptionDataType{
			TierId:   util.Ptr(model.TierIdType(id)),
			TierType: util.Ptr(model.TierTypeTypeDynamicCost),
		},
		BoundaryDescription: []model.TierBoundaryDescriptionDataType{{
			BoundaryId:   util.Ptr(model.TierBoundaryIdType(1)),
			BoundaryType: util.Ptr(model.TierBoundaryTypeTypePowerBoundary),
			BoundaryUnit: util.Ptr(model.UnitOfMeasurementTypeW),
		}},
		IncentiveDescription: []model.IncentiveDescriptionDataType{{
			IncentiveId:   util.Ptr(model.IncentiveIdType(1)),
			IncentiveType: util.Ptr(model.IncentiveTypeTypeAbsoluteCost),
			Currency:      util.Ptr(model.CurrencyTypeEur),
			Unit:          util.Ptr(model.UnitOfMeasurementTypeWh),
		}},
	}
}

func description(id model.TariffIdType) model.IncentiveTableDescriptionType {
	return model.IncentiveTableDescriptionType{
		TariffDescription: &model.TariffDescriptionDataType{TariffId: util.Ptr(id)},
		Tier:              []model.IncentiveTableDescriptionTierType{descriptionTier(1), descriptionTier(2)},
	}
}

func slotTier(id uint, lower, upper, price float64) model.IncentiveTableTierType {
	return model.IncentiveTableTierType{
		Tier: &model.TierDataType{TierId: util.Ptr(model.TierIdType(id))},
		Boundary: []model.TierBoundaryDataType{{
			BoundaryId:         util.Ptr(model.TierBoundaryIdType(1)),
			LowerBoundaryValue: model.NewScaledNumberType(lower),
			UpperBoundaryValue: model.NewScaledNumberType(upper),
		}},
		Incentive: []model.IncentiveDataType{{
			IncentiveId: util.Ptr(model.IncentiveIdType(1)),
			Value:       model.NewScaledNumberType(price),
		}},
	}
}

// table with two slots covering now-1h to now+25h, consumption tiers 0..1kW and 1kW..1e10W
func table(id model.TariffIdType, now time.Time, production bool) model.IncentiveTableType {
	tiers := []model.IncentiveTableTierType{slotTier(1, 0, 1000, 0.0003), slotTier(2, 1000, 1e10, 0.0004)}
	if production {
		tiers = []model.IncentiveTableTierType{slotTier(1, -1e10, -1000, -0.0001), slotTier(2, -1000, 0, -0.00008)}
	}

	at := func(d time.Duration) *model.AbsoluteOrRecurringTimeType {
		return &model.AbsoluteOrRecurringTimeType{DateTime: model.NewDateTimeTypeFromTime(now.Add(d))}
	}

	return model.IncentiveTableType{
		Tariff: &model.TariffDataType{TariffId: util.Ptr(id)},
		IncentiveSlot: []model.IncentiveTableIncentiveSlotType{
			{TimeInterval: &model.TimeTableDataType{TimeSlotId: util.Ptr(model.TimeSlotIdType(1)), StartTime: at(-time.Hour)}, Tier: tiers},
			{TimeInterval: &model.TimeTableDataType{TimeSlotId: util.Ptr(model.TimeSlotIdType(2)), StartTime: at(12 * time.Hour), EndTime: at(25 * time.Hour)}, Tier: tiers},
		},
	}
}
