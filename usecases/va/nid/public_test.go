package nid

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *VaNIDSuite) Test_ManufacturerData() {
	_, err := s.sut.ManufacturerData(nil)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.ManufacturerData(s.mockRemoteEntity)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.ManufacturerData(s.nodeEntity)
	assert.NotNil(s.T(), err)

	descData := &model.DeviceClassificationManufacturerDataType{
		DeviceName:                     util.Ptr(model.DeviceClassificationStringType("Heat Pump")),
		DeviceCode:                     util.Ptr(model.DeviceClassificationStringType("HP-1")),
		SerialNumber:                   util.Ptr(model.DeviceClassificationStringType("12345")),
		VendorName:                     util.Ptr(model.DeviceClassificationStringType("Vendor")),
		BrandName:                      util.Ptr(model.DeviceClassificationStringType("Brand")),
		ManufacturerNodeIdentification: util.Ptr(model.DeviceClassificationStringType("node-1")),
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.nodeEntity, model.FeatureTypeTypeDeviceClassification, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeDeviceClassificationManufacturerData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.ManufacturerData(s.nodeEntity)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "Heat Pump", data.DeviceName)
	assert.Equal(s.T(), "HP-1", data.DeviceCode)
	assert.Equal(s.T(), "12345", data.SerialNumber)
	assert.Equal(s.T(), "Vendor", data.VendorName)
	assert.Equal(s.T(), "Brand", data.BrandName)
	assert.Equal(s.T(), "node-1", data.ManufacturerNodeIdentification)
}
