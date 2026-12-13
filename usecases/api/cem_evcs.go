package api

import (
	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// Actor: Energy Broker
// UseCase: EV Charging Summary
type CemEVCSInterface interface {
	api.UseCaseInterface

	// Scenario 1

	// write the charging summary of the current or last charging session to the EVSE entity;
	// fails with ErrDataNotAvailable, ErrNotSupported (not writeable) or ErrDataInvalid (constraints)
	WriteChargingSummary(entity spineapi.EntityRemoteInterface, data ChargingSummary) (*model.MsgCounterType, error)
}
