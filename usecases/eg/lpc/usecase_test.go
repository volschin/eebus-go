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
	spinemocks "github.com/evcc-io/spine-go/mocks"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newTestLPC(t *testing.T) *LPC {
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(t)
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	service := service.NewService(configuration, serviceHandler)
	_ = service.Setup()

	return NewLPC(service.LocalDevice().EntityForType(model.EntityTypeTypeCEM), nil)
}

func TestIsCompatibleEntityType_BatterySystem(t *testing.T) {
	sut := newTestLPC(t)

	entity := spinemocks.NewEntityRemoteInterface(t)
	entity.EXPECT().EntityType().Return(model.EntityTypeTypeBatterySystem)

	assert.True(t, sut.IsCompatibleEntityType(entity))
}

// the shared implementation is tested in internal/powerlimit, only check the forwarding
func TestIncompatibleEntity(t *testing.T) {
	sut := newTestLPC(t)

	_, err := sut.ConsumptionLimit(nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.WriteConsumptionLimit(nil, ucapi.LoadLimit{}, nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.FailsafeConsumptionActivePowerLimit(nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.WriteFailsafeConsumptionActivePowerLimit(nil, 0, nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.ConsumptionNominalMax(nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)
}
