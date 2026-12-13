package roomtemperature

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

func TestRoomTemperatureSuite(t *testing.T) {
	t.Run("cooling", func(t *testing.T) {
		suite.Run(t, &RoomTemperatureSuite{
			systemFunction: model.HvacSystemFunctionTypeTypeCooling,
			entityType:     model.EntityTypeTypeHvacRoom,
			scopeType:      model.ScopeTypeTypeRoomAirTemperature,
		})
	})
	t.Run("heating", func(t *testing.T) {
		suite.Run(t, &RoomTemperatureSuite{
			systemFunction: model.HvacSystemFunctionTypeTypeHeating,
			entityType:     model.EntityTypeTypeHvacRoom,
			scopeType:      model.ScopeTypeTypeRoomAirTemperature,
		})
	})
	t.Run("dhw", func(t *testing.T) {
		suite.Run(t, &RoomTemperatureSuite{
			systemFunction: model.HvacSystemFunctionTypeTypeDhw,
			entityType:     model.EntityTypeTypeDHWCircuit,
			scopeType:      model.ScopeTypeTypeDhwTemperature,
		})
	})
}

type RoomTemperatureSuite struct {
	suite.Suite

	systemFunction model.HvacSystemFunctionTypeType
	entityType     model.EntityTypeType
	scopeType      model.ScopeTypeType
	sut            *RoomTemperature

	service api.ServiceInterface

	remoteDevice     spineapi.DeviceRemoteInterface
	mockRemoteEntity *spinemocks.EntityRemoteInterface
	hvacRoomEntity   spineapi.EntityRemoteInterface

	eventCalled  bool
	sentMessages [][]byte
}

func (s *RoomTemperatureSuite) Event(ski string, device spineapi.DeviceRemoteInterface, entity spineapi.EntityRemoteInterface, event api.EventType) {
	s.eventCalled = true
}

func (s *RoomTemperatureSuite) BeforeTest(suiteName, testName string) {
	s.eventCalled = false
	s.sentMessages = nil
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
	// the actor and entity type names are identical for HVACRoom and DHWCircuit
	actor := model.UseCaseActorType(s.entityType)
	s.sut = New(localEntity, s.Event, model.UseCaseNameTypeConfigurationOfRoomCoolingTemperature,
		actor, s.entityType, s.systemFunction, s.scopeType, "support", "setpoints", "constraints")
	_ = s.sut.AddFeatures()
	s.sut.AddUseCase()

	s.remoteDevice, s.hvacRoomEntity = setupDevices(s.service, s.T(), &s.sentMessages, s.entityType)
}

const remoteSki string = "testremoteski"

func setupDevices(
	eebusService api.ServiceInterface, t *testing.T, sentMessages *[][]byte, entityType model.EntityTypeType) (
	spineapi.DeviceRemoteInterface,
	spineapi.EntityRemoteInterface) {
	localDevice := eebusService.LocalDevice()

	writeHandler := shipmocks.NewShipConnectionDataWriterInterface(t)
	writeHandler.EXPECT().WriteShipMessageWithPayload(mock.Anything).Run(func(message []byte) {
		*sentMessages = append(*sentMessages, message)
	}).Return().Maybe()
	sender := spine.NewSender(writeHandler)
	remoteDevice := spine.NewDeviceRemote(localDevice, remoteSki, sender)

	remoteDeviceName := "remote"

	var remoteFeatures = []struct {
		featureType   model.FeatureTypeType
		supportedFcts []model.FunctionType
	}{
		{model.FeatureTypeTypeSetpoint,
			[]model.FunctionType{
				model.FunctionTypeSetpointDescriptionListData,
				model.FunctionTypeSetpointConstraintsListData,
				model.FunctionTypeSetpointListData,
			},
		},
		{model.FeatureTypeTypeHvac,
			[]model.FunctionType{
				model.FunctionTypeHvacSystemFunctionDescriptionListData,
				model.FunctionTypeHvacOperationModeDescriptionListData,
				model.FunctionTypeHvacSystemFunctionSetPointRelationListData,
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
					Read:  &model.PossibleOperationsReadType{},
					Write: &model.PossibleOperationsWriteType{},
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
