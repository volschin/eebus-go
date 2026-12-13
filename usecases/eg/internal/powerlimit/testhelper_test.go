package powerlimit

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

func TestPowerLimitSuite(t *testing.T) {
	t.Run("consumption", func(t *testing.T) {
		suite.Run(t, &PowerLimitSuite{
			useCaseName:           model.UseCaseNameTypeLimitationOfPowerConsumption,
			direction:             model.EnergyDirectionTypeConsume,
			sign:                  1,
			failsafeLimitKey:      model.DeviceConfigurationKeyNameTypeFailsafeConsumptionActivePowerLimit,
			nominalMax:            model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax,
			contractualNominalMax: model.ElectricalConnectionCharacteristicTypeTypeContractualConsumptionNominalMax,
		})
	})
	t.Run("production", func(t *testing.T) {
		suite.Run(t, &PowerLimitSuite{
			useCaseName:           model.UseCaseNameTypeLimitationOfPowerProduction,
			direction:             model.EnergyDirectionTypeProduce,
			sign:                  -1,
			failsafeLimitKey:      model.DeviceConfigurationKeyNameTypeFailsafeProductionActivePowerLimit,
			nominalMax:            model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax,
			contractualNominalMax: model.ElectricalConnectionCharacteristicTypeTypeContractualProductionNominalMax,
		})
	})
}

type PowerLimitSuite struct {
	suite.Suite

	useCaseName           model.UseCaseNameType
	direction             model.EnergyDirectionType
	sign                  float64 // sign of a valid limit value
	failsafeLimitKey      model.DeviceConfigurationKeyNameType
	nominalMax            model.ElectricalConnectionCharacteristicTypeType
	contractualNominalMax model.ElectricalConnectionCharacteristicTypeType

	sut *PowerLimit

	service api.ServiceInterface

	remoteDevice     spineapi.DeviceRemoteInterface
	mockRemoteEntity *spinemocks.EntityRemoteInterface
	monitoredEntity  spineapi.EntityRemoteInterface

	eventCalled bool
}

func (s *PowerLimitSuite) Event(ski string, device spineapi.DeviceRemoteInterface, entity spineapi.EntityRemoteInterface, event api.EventType) {
	s.eventCalled = true
}

func (s *PowerLimitSuite) BeforeTest(suiteName, testName string) {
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
	mockRemoteDevice.EXPECT().DeviceType().Return(util.Ptr(model.DeviceTypeTypeChargingStation)).Maybe()
	s.mockRemoteEntity.EXPECT().Device().Return(mockRemoteDevice).Maybe()
	s.mockRemoteEntity.EXPECT().EntityType().Return(mock.Anything).Maybe()
	entityAddress := &model.EntityAddressType{}
	s.mockRemoteEntity.EXPECT().Address().Return(entityAddress).Maybe()
	mockRemoteFeature.EXPECT().DataCopy(mock.Anything).Return(mock.Anything).Maybe()
	mockRemoteFeature.EXPECT().Address().Return(&model.FeatureAddressType{}).Maybe()
	mockRemoteFeature.EXPECT().Operations().Return(nil).Maybe()

	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	validEntityTypes := []model.EntityTypeType{model.EntityTypeTypeCEM, model.EntityTypeTypeEVSE}
	s.sut = New(localEntity, s.Event, s.useCaseName, s.direction, validEntityTypes, Events{})
	_ = s.sut.AddFeatures()
	s.sut.AddUseCase()

	s.remoteDevice, s.monitoredEntity = setupDevices(s.service, s.T())
}

const remoteSki string = "testremoteski"

func setupDevices(
	eebusService api.ServiceInterface, t *testing.T) (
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
		role          model.RoleType
		supportedFcts []model.FunctionType
	}{
		{model.FeatureTypeTypeLoadControl,
			model.RoleTypeServer,
			[]model.FunctionType{
				model.FunctionTypeLoadControlLimitDescriptionListData,
				model.FunctionTypeLoadControlLimitListData,
			},
		},
		{model.FeatureTypeTypeDeviceConfiguration,
			model.RoleTypeServer,
			[]model.FunctionType{
				model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData,
				model.FunctionTypeDeviceConfigurationKeyValueListData,
			},
		},
		{model.FeatureTypeTypeDeviceDiagnosis,
			model.RoleTypeServer,
			[]model.FunctionType{
				model.FunctionTypeDeviceDiagnosisHeartbeatData,
			},
		},
		{model.FeatureTypeTypeElectricalConnection,
			model.RoleTypeServer,
			[]model.FunctionType{
				model.FunctionTypeElectricalConnectionCharacteristicListData,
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
				Role:              util.Ptr(feature.role),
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
				DeviceType: util.Ptr(model.DeviceTypeTypeChargingStation),
			},
		},
		EntityInformation: []model.NodeManagementDetailedDiscoveryEntityInformationType{
			{
				Description: &model.NetworkManagementEntityDescriptionDataType{
					EntityAddress: &model.EntityAddressType{
						Device: util.Ptr(model.AddressDeviceType(remoteDeviceName)),
						Entity: []model.AddressEntityType{1},
					},
					EntityType: util.Ptr(model.EntityTypeTypeEVSE),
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
