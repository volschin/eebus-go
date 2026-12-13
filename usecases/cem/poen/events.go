package poen

import (
	"github.com/evcc-io/eebus-go/features/server"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// handle SPINE events
func (e *POEN) HandleEvent(payload spineapi.EventPayload) {
	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate ||
		payload.CmdClassifier == nil ||
		*payload.CmdClassifier != model.CmdClassifierTypeWrite ||
		payload.Function != model.FunctionTypeTimeSeriesListData ||
		payload.LocalFeature != e.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer) {
		return
	}

	data, ok := payload.Data.(*model.TimeSeriesListDataType)
	if !ok || data == nil {
		return
	}

	ts, err := server.NewTimeSeries(e.LocalEntity)
	if err != nil {
		return
	}

	for _, c := range e.curves() {
		id, _, err := e.curveIdAndConstraints(ts, c)
		if err != nil {
			continue
		}

		for _, item := range data.TimeSeriesData {
			if item.TimeSeriesId == nil || *item.TimeSeriesId != id || e.EventCB == nil {
				continue
			}

			event := c.dataUpdate
			if c.fallback && len(item.TimeSeriesSlot) == 0 {
				event = c.removed
			}
			e.EventCB(payload.Ski, payload.Device, payload.Entity, event)
		}
	}
}
