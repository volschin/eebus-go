package nid

import (
	"github.com/evcc-io/eebus-go/api"
)

const (
	// Update of the list of remote entities supporting the Use Case.
	// Use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "va-nid-UseCaseSupportUpdate"

	// Manufacturer data of an identifiable node updated (Scenario 1).
	// Use `ManufacturerData` to get the current data
	DataUpdateManufacturerData api.EventType = "va-nid-DataUpdateManufacturerData"
)
