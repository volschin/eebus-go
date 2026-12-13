package tout

import (
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// handle SPINE events
func (e *TOUT) HandleEvent(payload spineapi.EventPayload) {
	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate ||
		payload.CmdClassifier == nil ||
		*payload.CmdClassifier != model.CmdClassifierTypeWrite ||
		payload.LocalFeature == nil ||
		payload.LocalFeature != e.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer) ||
		e.EventCB == nil {
		return
	}

	switch payload.Data.(type) {
	case *model.IncentiveTableDescriptionDataType:
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateIncentiveTableDescription)
	case *model.IncentiveTableDataType:
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateIncentiveTable)
	}
}
