package podf

import (
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

func TestCemPODFSuite(t *testing.T) {
	suite.Run(t, new(CemPODFSuite))
}

type CemPODFSuite struct {
	suite.Suite

	sut *PODF

	service     api.ServiceInterface
	localEntity spineapi.EntityLocalInterface
}

func (s *CemPODFSuite) Event(ski string, device spineapi.DeviceRemoteInterface, entity spineapi.EntityRemoteInterface, event api.EventType) {
}

func (s *CemPODFSuite) BeforeTest(suiteName, testName string) {
	s.service = s.newService()
	s.localEntity = s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	s.sut = NewPODF(s.localEntity, s.Event)
	assert.Nil(s.T(), s.sut.AddFeatures())
	s.sut.AddUseCase()
}

func (s *CemPODFSuite) newService() api.ServiceInterface {
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(s.T())
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	eebusService := service.NewService(configuration, serviceHandler)
	_ = eebusService.Setup()

	return eebusService
}
