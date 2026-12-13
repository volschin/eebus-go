package tout

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemTOUTSuite) Test_HandleEvent() {
	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.energyBroker,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       &model.IncentiveTableDataType{},
	}

	// no write to the local server feature
	s.sut.HandleEvent(payload)
	payload.CmdClassifier = util.Ptr(model.CmdClassifierTypeWrite)
	s.sut.HandleEvent(payload)
	assert.Empty(s.T(), s.receivedEvents())

	payload.LocalFeature = s.localFeature
	s.sut.HandleEvent(payload)
	payload.Data = &model.IncentiveTableDescriptionDataType{}
	s.sut.HandleEvent(payload)
	payload.Data = &model.IncentiveTableConstraintsDataType{}
	s.sut.HandleEvent(payload)
	assert.Equal(s.T(), []api.EventType{DataUpdateIncentiveTable, DataUpdateIncentiveTableDescription}, s.receivedEvents())
}
