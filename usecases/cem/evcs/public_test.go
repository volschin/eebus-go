package evcs

import (
	"encoding/json"
	"time"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemEVCSSuite) Test_WriteChargingSummary() {
	data := ucapi.ChargingSummary{
		Start:    time.Now().Add(-2 * time.Hour),
		End:      time.Now().Add(-time.Hour),
		Energy:   11000,
		Cost:     2.5,
		Currency: model.CurrencyTypeEur,
		Positions: []ucapi.ChargingSummaryPosition{
			{Type: model.BillPositionTypeTypeGridElectricEnergy, EnergyPercentage: 40, CostPercentage: 70},
			{Type: model.BillPositionTypeTypeSelfProducedElectricEnergy, EnergyPercentage: 60, CostPercentage: 30},
		},
	}

	_, err := s.sut.WriteChargingSummary(s.mockRemoteEntity, data)
	assert.ErrorIs(s.T(), err, api.ErrNoCompatibleEntity)

	_, err = s.sut.WriteChargingSummary(s.evseEntity, data)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.evseEntity, model.FeatureTypeTypeBill, model.RoleTypeServer)

	descData := &model.BillDescriptionListDataType{
		BillDescriptionData: []model.BillDescriptionDataType{
			{
				BillId:            util.Ptr(model.BillIdType(0)),
				SupportedBillType: []model.BillTypeType{"other"},
			},
			{
				BillId:            util.Ptr(model.BillIdType(3)),
				SupportedBillType: []model.BillTypeType{model.BillTypeTypeChargingSummary},
			},
		},
	}
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeBillDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	// billWriteable omitted
	_, err = s.sut.WriteChargingSummary(s.evseEntity, data)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	descData.BillDescriptionData[1].BillWriteable = util.Ptr(true)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeBillDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	noCurrency := data
	noCurrency.Currency = ""
	_, err = s.sut.WriteChargingSummary(s.evseEntity, noCurrency)
	assert.ErrorIs(s.T(), err, api.ErrMissingData)

	constData := &model.BillConstraintsListDataType{
		BillConstraintsData: []model.BillConstraintsDataType{
			{
				BillId:           util.Ptr(model.BillIdType(0)),
				PositionCountMax: util.Ptr(model.BillPositionCountType(0)),
			},
			{
				BillId:           util.Ptr(model.BillIdType(3)),
				PositionCountMin: util.Ptr(model.BillPositionCountType(1)),
				PositionCountMax: util.Ptr(model.BillPositionCountType(2)),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeBillConstraintsListData, constData, nil, nil)
	assert.Nil(s.T(), fErr)

	tooFew := data
	tooFew.Positions = nil
	_, err = s.sut.WriteChargingSummary(s.evseEntity, tooFew)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	tooMany := data
	tooMany.Positions = append(tooMany.Positions, data.Positions[0])
	_, err = s.sut.WriteChargingSummary(s.evseEntity, tooMany)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	invalidType := data
	invalidType.Positions = []ucapi.ChargingSummaryPosition{{Type: "other"}}
	_, err = s.sut.WriteChargingSummary(s.evseEntity, invalidType)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)

	s.sentMessages = nil
	counter, err := s.sut.WriteChargingSummary(s.evseEntity, data)
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), counter)
	assert.Len(s.T(), s.sentMessages, 1)

	var datagram model.Datagram
	assert.Nil(s.T(), json.Unmarshal(s.sentMessages[0], &datagram))
	cmd := datagram.Datagram.Payload.Cmd[0]
	assert.Equal(s.T(), model.CmdClassifierTypeWrite, *datagram.Datagram.Header.CmdClassifier)
	assert.NotNil(s.T(), cmd.Filter[0].CmdControl.Partial)

	bill := cmd.BillListData.BillData[0]
	assert.Equal(s.T(), model.BillIdType(3), *bill.BillId)
	assert.Equal(s.T(), model.BillTypeTypeChargingSummary, *bill.BillType)
	assert.Equal(s.T(), model.UnitOfMeasurementTypeWh, *bill.Total.Value.Unit)
	assert.Equal(s.T(), 11000.0, bill.Total.Value.Value.GetValue())
	assert.Equal(s.T(), model.BillCostTypeTypeAbsolutePrice, *bill.Total.Cost.CostType)
	assert.Equal(s.T(), model.CurrencyTypeEur, *bill.Total.Cost.Currency)
	assert.Equal(s.T(), 2.5, bill.Total.Cost.Cost.GetValue())

	assert.True(s.T(), bill.Total.TimePeriod.StartTime.IsRelativeTime())
	startDuration, err := bill.Total.TimePeriod.StartTime.GetTimeDuration()
	assert.Nil(s.T(), err)
	assert.InDelta(s.T(), -2*time.Hour, startDuration, float64(2*time.Second))
	endDuration, err := bill.Total.TimePeriod.EndTime.GetTimeDuration()
	assert.Nil(s.T(), err)
	assert.InDelta(s.T(), -time.Hour, endDuration, float64(2*time.Second))

	assert.Len(s.T(), bill.Position, 2)
	assert.Equal(s.T(), model.BillPositionIdType(1), *bill.Position[0].PositionId)
	assert.Equal(s.T(), model.BillPositionTypeTypeGridElectricEnergy, *bill.Position[0].PositionType)
	assert.Equal(s.T(), 40.0, bill.Position[0].Value.ValuePercentage.GetValue())
	assert.Equal(s.T(), 70.0, bill.Position[0].Cost.CostPercentage.GetValue())
	assert.Equal(s.T(), model.BillPositionIdType(2), *bill.Position[1].PositionId)
	assert.Equal(s.T(), model.BillPositionTypeTypeSelfProducedElectricEnergy, *bill.Position[1].PositionType)

	// the time period is omitted without a start time
	s.sentMessages = nil
	noPeriod := data
	noPeriod.Start = time.Time{}
	_, err = s.sut.WriteChargingSummary(s.evseEntity, noPeriod)
	assert.Nil(s.T(), err)
	var noPeriodDatagram model.Datagram
	assert.Nil(s.T(), json.Unmarshal(s.sentMessages[0], &noPeriodDatagram))
	assert.Nil(s.T(), noPeriodDatagram.Datagram.Payload.Cmd[0].BillListData.BillData[0].Total.TimePeriod)
}
