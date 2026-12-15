package itpcm

import (
	"github.com/evcc-io/eebus-go/features/client"
	"github.com/evcc-io/eebus-go/usecases/internal"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

var negotiationOptionKeys = []model.DeviceConfigurationKeyNameType{
	model.DeviceConfigurationKeyNameTypeIncentivesSimulationCyclesMax,
	model.DeviceConfigurationKeyNameTypeIncentivesSimulationConcurrent,
	model.DeviceConfigurationKeyNameTypeIncentivesTimeoutIncentiveRequest,
	model.DeviceConfigurationKeyNameTypeIncentivesWaitIncentiveWriteable,
}

// handle SPINE events
func (e *ITPCM) HandleEvent(payload spineapi.EventPayload) {
	// A device disconnect arrives without an entity, so it is handled before
	// the entity type check; its pending writes will never be answered.
	if internal.IsDeviceDisconnected(payload) {
		e.clearPendingDevice(payload.Device)
		return
	}

	if !e.IsCompatibleEntityType(payload.Entity) {
		return
	}

	if internal.IsEntityAdded(payload) {
		e.connected(payload.Entity)
		return
	}

	if internal.IsEntityRemoved(payload) {
		e.clearPending(payload.Entity)
		return
	}

	if payload.EventType != spineapi.EventTypeDataChange ||
		payload.ChangeType != spineapi.ElementChangeUpdate {
		return
	}

	switch payload.Data.(type) {
	case *model.DeviceConfigurationKeyValueDescriptionListDataType:
		e.configurationDescriptionDataUpdate(payload.Entity)

	case *model.DeviceConfigurationKeyValueListDataType:
		e.configurationDataUpdate(payload)

	case *model.IncentiveTableDescriptionDataType:
		e.incentiveTableDescriptionDataUpdate(payload)

	case *model.IncentiveTableConstraintsDataType, *model.IncentiveTableDataType:
		if e.EventCB != nil {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateIncentiveTable)
		}

	case *model.TimeSeriesDescriptionListDataType:
		e.timeSeriesDescriptionDataUpdate(payload.Entity)

	case *model.TimeSeriesListDataType:
		e.timeSeriesDataUpdate(payload)
	}
}

// an energy consumer was connected
func (e *ITPCM) connected(entity spineapi.EntityRemoteInterface) {
	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		if !deviceConfiguration.HasSubscription() {
			if _, err := deviceConfiguration.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := deviceConfiguration.RequestKeyValueDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}

	if incentiveTable, err := client.NewIncentiveTable(e.LocalEntity, entity); err == nil {
		if !incentiveTable.HasSubscription() {
			if _, err := incentiveTable.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		// the incentive tables are written in Scenarios 2, 3 and 4
		if !incentiveTable.HasBinding() {
			if _, err := incentiveTable.Bind(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := incentiveTable.RequestDescriptions(); err != nil {
			logging.Log().Debug(err)
		}

		if _, err := incentiveTable.RequestConstraints(); err != nil {
			logging.Log().Debug(err)
		}

		if _, err := incentiveTable.RequestValues(); err != nil {
			logging.Log().Debug(err)
		}
	}

	if timeSeries, err := client.NewTimeSeries(e.LocalEntity, entity); err == nil {
		if !timeSeries.HasSubscription() {
			if _, err := timeSeries.Subscribe(); err != nil {
				logging.Log().Debug(err)
			}
		}

		if _, err := timeSeries.RequestDescriptions(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the configuration key descriptions were updated
func (e *ITPCM) configurationDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	if deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, entity); err == nil {
		if _, err := deviceConfiguration.RequestKeyValues(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the configuration key values were updated
func (e *ITPCM) configurationDataUpdate(payload spineapi.EventPayload) {
	deviceConfiguration, err := client.NewDeviceConfiguration(e.LocalEntity, payload.Entity)
	if err != nil || e.EventCB == nil {
		return
	}

	for _, key := range negotiationOptionKeys {
		filter := model.DeviceConfigurationKeyValueDescriptionDataType{KeyName: util.Ptr(key)}
		if deviceConfiguration.CheckEventPayloadDataForFilter(payload.Data, filter) {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateNegotiationOptions)
			return
		}
	}
}

// the incentive table descriptions were updated
func (e *ITPCM) incentiveTableDescriptionDataUpdate(payload spineapi.EventPayload) {
	if incentiveTable, err := client.NewIncentiveTable(e.LocalEntity, payload.Entity); err == nil {
		// constraints and slots relate to the tariff ids of the descriptions
		if _, err := incentiveTable.RequestConstraints(); err != nil {
			logging.Log().Debug(err)
		}
		if _, err := incentiveTable.RequestValues(); err != nil {
			logging.Log().Debug(err)
		}
	}

	if e.EventCB == nil {
		return
	}

	e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateIncentiveTable)

	// the client has to ignore updateRequired until its write succeeded
	if !e.isPending(payload.Entity, model.ScopeTypeTypeSimpleCommittedIncentiveTable) {
		if requested, err := e.CommittedIncentiveTableRequested(payload.Entity); err == nil && requested {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataRequestedCommittedIncentiveTable)
		}
	}

	if !e.isPending(payload.Entity, model.ScopeTypeTypeSimplePreliminaryIncentiveTable) {
		if writeable, err := e.PreliminaryIncentiveTableWriteable(payload.Entity); err == nil && writeable {
			e.EventCB(payload.Ski, payload.Device, payload.Entity, DataRequestedPreliminaryIncentiveTable)
		}
	}
}

// the time series descriptions were updated
func (e *ITPCM) timeSeriesDescriptionDataUpdate(entity spineapi.EntityRemoteInterface) {
	if timeSeries, err := client.NewTimeSeries(e.LocalEntity, entity); err == nil {
		if _, err := timeSeries.RequestData(nil, nil); err != nil {
			logging.Log().Debug(err)
		}
	}
}

// the time series data was updated
func (e *ITPCM) timeSeriesDataUpdate(payload spineapi.EventPayload) {
	if e.EventCB == nil {
		return
	}

	if e.timeSeriesInPayload(payload, model.ScopeTypeTypeCommittedPowerPlan) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdateCommittedPowerPlan)
	}

	if e.timeSeriesInPayload(payload, model.ScopeTypeTypePreliminaryPowerPlan) {
		e.EventCB(payload.Ski, payload.Device, payload.Entity, DataUpdatePreliminaryPowerPlan)
	}
}

// check if the payload contains data of the time series with the given scope
func (e *ITPCM) timeSeriesInPayload(payload spineapi.EventPayload, scope model.ScopeTypeType) bool {
	data, ok := payload.Data.(*model.TimeSeriesListDataType)
	if !ok {
		return false
	}

	timeSeries, err := client.NewTimeSeries(e.LocalEntity, payload.Entity)
	if err != nil {
		return false
	}

	descriptions, err := timeSeries.GetDescriptionsForFilter(model.TimeSeriesDescriptionDataType{ScopeType: util.Ptr(scope)})
	if err != nil || len(descriptions) == 0 || descriptions[0].TimeSeriesId == nil {
		return false
	}

	for _, item := range data.TimeSeriesData {
		if item.TimeSeriesId != nil && *item.TimeSeriesId == *descriptions[0].TimeSeriesId {
			return true
		}
	}

	return false
}
