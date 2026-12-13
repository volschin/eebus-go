package mgcp

import (
	spineapi "github.com/evcc-io/spine-go/api"
)

// handle SPINE events
func (m *MGCP) HandleEvent(payload spineapi.EventPayload) {
	// No event handling for MGCP
}
