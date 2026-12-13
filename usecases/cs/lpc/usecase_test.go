package lpc

import (
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// the use case logic is tested in internal/powerlimit, this covers the delegation
func TestLPC(t *testing.T) {
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(t)
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	s := service.NewService(configuration, serviceHandler)
	assert.Nil(t, s.Setup())

	sut := NewLPC(s.LocalDevice().EntityForType(model.EntityTypeTypeCEM), nil, true)
	assert.Nil(t, sut.AddFeatures())

	limit := ucapi.LoadLimit{Value: 1000, IsChangeable: true, IsActive: true}
	assert.Nil(t, sut.SetConsumptionLimit(limit))
	value, err := sut.ConsumptionLimit()
	assert.Nil(t, err)
	assert.Equal(t, limit, value)
	assert.Empty(t, sut.PendingConsumptionLimits())
	sut.ApproveOrDenyConsumptionLimit(0, true, "")

	assert.Nil(t, sut.SetFailsafeConsumptionActivePowerLimit(500, true))
	failsafe, changeable, err := sut.FailsafeConsumptionActivePowerLimit()
	assert.Nil(t, err)
	assert.Equal(t, 500.0, failsafe)
	assert.True(t, changeable)

	assert.Nil(t, sut.SetConsumptionNominalMax(10))
	nominalMax, err := sut.ConsumptionNominalMax()
	assert.Nil(t, err)
	assert.Equal(t, 10.0, nominalMax)
}

// scenario 4 is only recommended for a Controllable System
func TestLPCWithoutNominalMax(t *testing.T) {
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(t)
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	s := service.NewService(configuration, serviceHandler)
	assert.Nil(t, s.Setup())

	localEntity := s.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	sut := NewLPC(localEntity, nil, false)
	assert.Nil(t, sut.AddFeatures())
	sut.AddUseCase()

	data, ok := s.LocalDevice().NodeManagement().DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(t, ok)
	assert.Equal(t,
		[]model.UseCaseScenarioSupportType{1, 2, 3},
		data.UseCaseInformation[0].UseCaseSupport[0].ScenarioSupport)

	assert.Nil(t, localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer))

	assert.NotNil(t, sut.SetConsumptionNominalMax(10))
	_, err := sut.ConsumptionNominalMax()
	assert.NotNil(t, err)
}
