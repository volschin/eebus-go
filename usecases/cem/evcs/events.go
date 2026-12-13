package evcs

import (
	"github.com/evcc-io/eebus-go/features/client"
	"github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// handle SPINE events
func (e *EVCS) HandleEvent(payload spineapi.EventPayload) {
	// only about events from an EVSE entity or device changes for this remote device

	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.evseConnected(payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	if _, ok := payload.Data.(*model.BillDescriptionListDataType); ok {
		e.evseBillDescriptionDataUpdate(payload)
	}
}

// an EVSE was connected
func (e *EVCS) evseConnected(entity spineapi.EntityRemoteInterface) {
	evseBill, err := client.NewBill(e.LocalEntity, entity)
	if err != nil {
		return
	}

	if !evseBill.HasSubscription() {
		if _, err := evseBill.Subscribe(); err != nil {
			logging.Log().Debug(err)
		}
	}

	// the bill data is writeable, so a binding is required
	if !evseBill.HasBinding() {
		if _, err := evseBill.Bind(); err != nil {
			logging.Log().Debug(err)
		}
	}

	if _, err := evseBill.RequestBillDescriptions(nil, nil); err != nil {
		logging.Log().Debug(err)
	}
}

// the bill description data of an EVSE was updated
func (e *EVCS) evseBillDescriptionDataUpdate(payload spineapi.EventPayload) {
	evseBill, err := client.NewBill(e.LocalEntity, payload.Entity)
	if err != nil {
		return
	}

	desc, err := chargingSummaryDescription(evseBill)
	if err != nil {
		return
	}

	// constraints and data are read for the bill id from the description
	if _, err := evseBill.RequestBillConstraints(&model.BillConstraintsListDataSelectorsType{BillId: desc.BillId}, nil); err != nil {
		logging.Log().Debug(err)
	}

	if _, err := evseBill.RequestBillData(&model.BillListDataSelectorsType{BillId: desc.BillId}, nil); err != nil {
		logging.Log().Debug(err)
	}

	if desc.UpdateRequired != nil && *desc.UpdateRequired && e.EventCB != nil {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataRequestedChargingSummary)
	}
}
