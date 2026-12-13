package client

import (
	"testing"

	"github.com/evcc-io/eebus-go/api"
	shipapi "github.com/evcc-io/ship-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

func TestBillSuite(t *testing.T) {
	suite.Run(t, new(BillSuite))
}

type BillSuite struct {
	suite.Suite

	localEntity  spineapi.EntityLocalInterface
	remoteEntity spineapi.EntityRemoteInterface

	bill        *Bill
	sentMessage []byte
}

var _ shipapi.ShipConnectionDataWriterInterface = (*BillSuite)(nil)

func (s *BillSuite) WriteShipMessageWithPayload(message []byte) {
	s.sentMessage = message
}

var billFunctions = []model.FunctionType{
	model.FunctionTypeBillDescriptionListData,
	model.FunctionTypeBillConstraintsListData,
	model.FunctionTypeBillListData,
}

func (s *BillSuite) BeforeTest(suiteName, testName string) {
	s.localEntity, s.remoteEntity = setupFeatures(
		s.T(),
		s,
		[]featureFunctions{
			{
				featureType: model.FeatureTypeTypeBill,
				functions:   billFunctions,
				partial:     true,
			},
		},
	)

	var err error
	s.bill, err = NewBill(s.localEntity, nil)
	assert.NotNil(s.T(), err)
	assert.Nil(s.T(), s.bill)

	s.bill, err = NewBill(s.localEntity, s.remoteEntity)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), s.bill)
}

func (s *BillSuite) Test_RequestBillDescriptions() {
	counter, err := s.bill.RequestBillDescriptions(nil, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
}

func (s *BillSuite) Test_RequestBillConstraints() {
	selector := &model.BillConstraintsListDataSelectorsType{BillId: util.Ptr(model.BillIdType(1))}
	counter, err := s.bill.RequestBillConstraints(selector, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"billConstraintsListDataSelectors":{"billId":1}`)
}

func (s *BillSuite) Test_RequestBillData() {
	selector := &model.BillListDataSelectorsType{BillId: util.Ptr(model.BillIdType(1))}
	counter, err := s.bill.RequestBillData(selector, nil)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"billListDataSelectors":{"billId":1}`)
}

func (s *BillSuite) Test_WriteBillData() {
	counter, err := s.bill.WriteBillData(nil)
	assert.ErrorIs(s.T(), err, api.ErrMissingData)
	assert.Nil(s.T(), counter)

	data := []model.BillDataType{
		{
			BillId:   util.Ptr(model.BillIdType(1)),
			BillType: util.Ptr(model.BillTypeTypeChargingSummary),
		},
	}

	counter, err = s.bill.WriteBillData(data)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"filter":[{"cmdControl":{"partial":{}}}]`)

	// remote advertises write without partial: the write stays partial
	localWO, remoteWO := setupFeatures(s.T(), s, []featureFunctions{
		{
			featureType: model.FeatureTypeTypeBill,
			functions:   billFunctions,
		},
	})
	woBill, err := NewBill(localWO, remoteWO)
	assert.Nil(s.T(), err)
	s.sentMessage = nil
	counter, err = woBill.WriteBillData(data)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Contains(s.T(), string(s.sentMessage), `"filter":[{"cmdControl":{"partial":{}}}]`)

	// remote does not advertise write support
	localRO, remoteRO := setupFeatures(s.T(), s, []featureFunctions{
		{
			featureType: model.FeatureTypeTypeBill,
			functions:   billFunctions,
			readOnly:    true,
		},
	})
	roBill, err := NewBill(localRO, remoteRO)
	assert.Nil(s.T(), err)
	counter, err = roBill.WriteBillData(data)
	assert.ErrorIs(s.T(), err, api.ErrOperationOnFunctionNotSupported)
	assert.Nil(s.T(), counter)
}

func (s *BillSuite) Test_GetBillDescriptions() {
	data, err := s.bill.GetBillDescriptions()
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Nil(s.T(), data)

	descData := &model.BillDescriptionListDataType{
		BillDescriptionData: []model.BillDescriptionDataType{
			{
				BillId:            util.Ptr(model.BillIdType(1)),
				BillWriteable:     util.Ptr(true),
				SupportedBillType: []model.BillTypeType{model.BillTypeTypeChargingSummary},
			},
		},
	}
	rFeature := s.remoteEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeBill, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeBillDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.bill.GetBillDescriptions()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), descData.BillDescriptionData, data)
}

func (s *BillSuite) Test_GetBillConstraints() {
	data, err := s.bill.GetBillConstraints()
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
	assert.Nil(s.T(), data)

	constData := &model.BillConstraintsListDataType{
		BillConstraintsData: []model.BillConstraintsDataType{
			{
				BillId:           util.Ptr(model.BillIdType(1)),
				PositionCountMax: util.Ptr(model.BillPositionCountType(2)),
			},
		},
	}
	rFeature := s.remoteEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeBill, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeBillConstraintsListData, constData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.bill.GetBillConstraints()
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), constData.BillConstraintsData, data)
}
