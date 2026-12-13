package temperature

import (
	"fmt"
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	shipmocks "github.com/evcc-io/ship-go/mocks"
	spineapi "github.com/evcc-io/spine-go/api"
	spinemocks "github.com/evcc-io/spine-go/mocks"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/spine"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

func TestMonitoringSuite(t *testing.T) {
	t.Run("mdt", func(t *testing.T) {
		suite.Run(t, &MonitoringSuite{
			useCaseName: model.UseCaseNameTypeMonitoringOfDhwTemperature,
			actorType:   model.UseCaseActorTypeDHWCircuit,
			entityType:  model.EntityTypeTypeDHWCircuit,
			commodity:   model.CommodityTypeTypeDomestichotwater,
			scope:       model.ScopeTypeTypeDhwTemperature,
		})
	})
	t.Run("mot", func(t *testing.T) {
		suite.Run(t, &MonitoringSuite{
			useCaseName: model.UseCaseNameTypeMonitoringOfOutdoorTemperature,
			actorType:   model.UseCaseActorTypeOutdoorTemperatureSensor,
			entityType:  model.EntityTypeTypeTemperatureSensor,
			commodity:   model.CommodityTypeTypeAir,
			scope:       model.ScopeTypeTypeOutsideAirTemperature,
		})
	})
	t.Run("mrt", func(t *testing.T) {
		suite.Run(t, &MonitoringSuite{
			useCaseName: model.UseCaseNameTypeMonitoringOfRoomTemperature,
			actorType:   model.UseCaseActorTypeHVACRoom,
			entityType:  model.EntityTypeTypeHvacRoom,
			commodity:   model.CommodityTypeTypeAir,
			scope:       model.ScopeTypeTypeRoomAirTemperature,
		})
	})
}

type MonitoringSuite struct {
	suite.Suite

	useCaseName model.UseCaseNameType
	actorType   model.UseCaseActorType
	entityType  model.EntityTypeType
	commodity   model.CommodityTypeType
	scope       model.ScopeTypeType

	sut *Monitoring

	service api.ServiceInterface

	remoteDevice     spineapi.DeviceRemoteInterface
	mockRemoteEntity *spinemocks.EntityRemoteInterface
	monitoredEntity  spineapi.EntityRemoteInterface

	eventCalled bool
	lastEvent   api.EventType
}

func (s *MonitoringSuite) Event(ski string, device spineapi.DeviceRemoteInterface, entity spineapi.EntityRemoteInterface, event api.EventType) {
	s.eventCalled = true
	s.lastEvent = event
}

func (s *MonitoringSuite) BeforeTest(suiteName, testName string) {
	s.eventCalled = false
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

	mockRemoteDevice := spinemocks.NewDeviceRemoteInterface(s.T())
	s.mockRemoteEntity = spinemocks.NewEntityRemoteInterface(s.T())
	mockRemoteFeature := spinemocks.NewFeatureRemoteInterface(s.T())
	mockRemoteDevice.EXPECT().FeatureByEntityTypeAndRole(mock.Anything, mock.Anything, mock.Anything).Return(mockRemoteFeature).Maybe()
	mockRemoteDevice.EXPECT().Ski().Return(remoteSki).Maybe()
	s.mockRemoteEntity.EXPECT().Device().Return(mockRemoteDevice).Maybe()
	s.mockRemoteEntity.EXPECT().EntityType().Return(mock.Anything).Maybe()
	entityAddress := &model.EntityAddressType{}
	s.mockRemoteEntity.EXPECT().Address().Return(entityAddress).Maybe()
	mockRemoteFeature.EXPECT().DataCopy(mock.Anything).Return(mock.Anything).Maybe()
	mockRemoteFeature.EXPECT().Address().Return(&model.FeatureAddressType{}).Maybe()
	mockRemoteFeature.EXPECT().Operations().Return(nil).Maybe()

	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	s.sut = New(localEntity, s.Event, s.useCaseName, s.actorType, s.entityType, s.commodity, s.scope, "support", "temperature")
	s.sut.AddFeatures()
	s.sut.AddUseCase()

	s.remoteDevice, s.monitoredEntity = setupDevices(s.service, s.entityType, s.T())
}

const remoteSki string = "testremoteski"

func setupDevices(
	eebusService api.ServiceInterface, entityType model.EntityTypeType, t *testing.T) (
	spineapi.DeviceRemoteInterface,
	spineapi.EntityRemoteInterface) {
	localDevice := eebusService.LocalDevice()

	writeHandler := shipmocks.NewShipConnectionDataWriterInterface(t)
	writeHandler.EXPECT().WriteShipMessageWithPayload(mock.Anything).Return().Maybe()
	sender := spine.NewSender(writeHandler)
	remoteDevice := spine.NewDeviceRemote(localDevice, remoteSki, sender)

	remoteDeviceName := "remote"

	var remoteFeatures = []struct {
		featureType   model.FeatureTypeType
		supportedFcts []model.FunctionType
	}{
		{model.FeatureTypeTypeMeasurement,
			[]model.FunctionType{
				model.FunctionTypeMeasurementDescriptionListData,
				model.FunctionTypeMeasurementConstraintsListData,
				model.FunctionTypeMeasurementListData,
			},
		},
	}
	var featureInformations []model.NodeManagementDetailedDiscoveryFeatureInformationType
	for index, feature := range remoteFeatures {
		supportedFcts := []model.FunctionPropertyType{}
		for _, fct := range feature.supportedFcts {
			supportedFct := model.FunctionPropertyType{
				Function: util.Ptr(fct),
				PossibleOperations: &model.PossibleOperationsType{
					Read: &model.PossibleOperationsReadType{},
				},
			}
			supportedFcts = append(supportedFcts, supportedFct)
		}

		featureInformation := model.NodeManagementDetailedDiscoveryFeatureInformationType{
			Description: &model.NetworkManagementFeatureDescriptionDataType{
				FeatureAddress: &model.FeatureAddressType{
					Device:  util.Ptr(model.AddressDeviceType(remoteDeviceName)),
					Entity:  []model.AddressEntityType{1},
					Feature: util.Ptr(model.AddressFeatureType(index)),
				},
				FeatureType:       util.Ptr(feature.featureType),
				Role:              util.Ptr(model.RoleTypeServer),
				SupportedFunction: supportedFcts,
			},
		}
		featureInformations = append(featureInformations, featureInformation)
	}

	detailedData := &model.NodeManagementDetailedDiscoveryDataType{
		DeviceInformation: &model.NodeManagementDetailedDiscoveryDeviceInformationType{
			Description: &model.NetworkManagementDeviceDescriptionDataType{
				DeviceAddress: &model.DeviceAddressType{
					Device: util.Ptr(model.AddressDeviceType(remoteDeviceName)),
				},
			},
		},
		EntityInformation: []model.NodeManagementDetailedDiscoveryEntityInformationType{
			{
				Description: &model.NetworkManagementEntityDescriptionDataType{
					EntityAddress: &model.EntityAddressType{
						Device: util.Ptr(model.AddressDeviceType(remoteDeviceName)),
						Entity: []model.AddressEntityType{1},
					},
					EntityType: util.Ptr(entityType),
				},
			},
		},
		FeatureInformation: featureInformations,
	}

	entities, err := remoteDevice.AddEntityAndFeatures(true, detailedData, nil)
	if err != nil {
		fmt.Println(err)
	}
	remoteDevice.UpdateDevice(detailedData.DeviceInformation.Description)

	for _, entity := range entities {
		entity.UpdateDeviceAddress(*remoteDevice.Address())
	}

	localDevice.AddRemoteDeviceForSki(remoteSki, remoteDevice)

	return remoteDevice, entities[0]
}
