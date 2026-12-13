package server_test

import (
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestIncentiveTable(t *testing.T) {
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

	_, err := server.NewIncentiveTable(nil)
	assert.NotNil(t, err)

	_, err = server.NewIncentiveTable(localEntity)
	assert.NotNil(t, err)

	localEntity.GetOrAddFeature(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)
	sut, err := server.NewIncentiveTable(localEntity)
	assert.Nil(t, err)

	descriptions := []model.IncentiveTableDescriptionType{{
		TariffDescription: &model.TariffDescriptionDataType{
			TariffId:  util.Ptr(model.TariffIdType(1)),
			ScopeType: util.Ptr(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF),
		},
	}}
	sut.SetDescriptions(descriptions)
	result, err := sut.GetDescriptionsForFilter(model.TariffDescriptionDataType{TariffId: util.Ptr(model.TariffIdType(1))})
	assert.Nil(t, err)
	assert.Equal(t, descriptions, result)

	constraints := []model.IncentiveTableConstraintsType{{
		Tariff: &model.TariffDataType{TariffId: util.Ptr(model.TariffIdType(1))},
	}}
	sut.SetConstraints(constraints)
	resultConstraints, err := sut.GetConstraints()
	assert.Nil(t, err)
	assert.Equal(t, constraints, resultConstraints)
}
