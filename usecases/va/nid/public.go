package nid

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/internal"
	spineapi "github.com/evcc-io/spine-go/api"
)

// Scenario 1: return the manufacturer data of an identifiable node.
// Errors: ErrNoCompatibleEntity, ErrDataNotAvailable and others
func (e *NID) ManufacturerData(entity spineapi.EntityRemoteInterface) (ucapi.ManufacturerData, error) {
	if !e.IsCompatibleEntityType(entity) {
		return ucapi.ManufacturerData{}, api.ErrNoCompatibleEntity
	}

	return internal.ManufacturerData(e.LocalEntity, entity)
}
