package lpp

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

func newTestLPP(t *testing.T) *LPP {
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

	return NewLPP(service.LocalDevice().EntityForType(model.EntityTypeTypeCEM), nil)
}

func TestIsCompatibleEntityType_BatterySystem(t *testing.T) {
	sut := newTestLPP(t)

	entity := spinemocks.NewEntityRemoteInterface(t)
	entity.EXPECT().EntityType().Return(model.EntityTypeTypeBatterySystem)

	assert.False(t, sut.IsCompatibleEntityType(entity))
}

// the shared implementation is tested in internal/powerlimit, only check the forwarding
func TestIncompatibleEntity(t *testing.T) {
	sut := newTestLPP(t)

	_, err := sut.ProductionLimit(nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.WriteProductionLimit(nil, ucapi.LoadLimit{}, nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.FailsafeProductionActivePowerLimit(nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.WriteFailsafeProductionActivePowerLimit(nil, 0, nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)

	_, err = sut.ProductionNominalMax(nil)
	assert.ErrorIs(t, err, api.ErrNoCompatibleEntity)
}
