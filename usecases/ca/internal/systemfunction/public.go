package systemfunction

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// set the operation mode of the remote entity,
// returns ErrNotSupported if the operation mode is not changeable or not supported.
//
// The returned message counter and the resultCB let the caller observe the
// device result: a non-zero ResultData.ErrorNumber signals a rejected write.
func (e *SystemFunction) WriteOperationMode(
	entity spineapi.EntityRemoteInterface,
	mode ucapi.HvacOperationModeType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	systemFunctionId, err := e.SystemFunctionId(entity)
	if err != nil {
		return nil, err
	}

	data, err := hvac.GetHvacSystemFunctionForId(systemFunctionId)
	if err != nil {
		return nil, api.ErrDataNotAvailable
	}

	// Heating and DHW gateways may omit the flag despite accepting writes.
	// Keep the stricter evcc rule for cooling.
	if (data.IsOperationModeIdChangeable == nil && e.UseCaseName == model.UseCaseNameTypeConfigurationOfRoomCoolingSystemFunction) ||
		(data.IsOperationModeIdChangeable != nil && !*data.IsOperationModeIdChangeable) {
		return nil, api.ErrNotSupported
	}

	// resolve the requested mode through the system-function
	// relation, so a mode that exists globally but is not related is rejected
	relationFilter := model.HvacSystemFunctionOperationModeRelationDataType{
		SystemFunctionId: &systemFunctionId,
	}
	relations, err := hvac.GetHvacSystemFunctionOperationModeRelationsForFilter(relationFilter)
	if err != nil || len(relations) == 0 {
		return nil, api.ErrDataNotAvailable
	}

	var modeId *model.HvacOperationModeIdType
	for _, relation := range relations {
		for _, id := range relation.OperationModeId {
			description, err := hvac.GetHvacOperationModeDescriptionForId(id)
			if err != nil || description.OperationModeType == nil {
				continue
			}
			if ucapi.HvacOperationModeType(*description.OperationModeType) == mode {
				if modeId != nil && *modeId != id {
					return nil, api.ErrDataNotAvailable
				}
				modeId = util.Ptr(id)
			}
		}
	}
	if modeId == nil {
		return nil, api.ErrNotSupported
	}

	writeData := []model.HvacSystemFunctionDataType{
		{
			SystemFunctionId:       &systemFunctionId,
			CurrentOperationModeId: modeId,
		},
	}

	msgCounter, err := hvac.WriteHvacSystemFunctionListData(writeData)
	if err != nil {
		return msgCounter, err
	}
	return msgCounter, RegisterResultCallback(hvac, msgCounter, resultCB, func() {
		_, _ = hvac.RequestHvacSystemFunctions(nil, nil)
	})
}

type responseCallbackRegistrar interface {
	AddResponseCallback(model.MsgCounterType, func(spineapi.ResponseMessage)) error
}

// register a response callback that surfaces the device result of a write to
// the caller, so a non-zero ResultData.ErrorNumber can be treated as a rejection
func RegisterResultCallback(
	registrar responseCallbackRegistrar,
	msgCounter *model.MsgCounterType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
	refresh func(),
) error {
	if msgCounter == nil {
		return nil
	}

	cb := func(msg spineapi.ResponseMessage) {
		if response, ok := msg.Data.(*model.ResultDataType); ok {
			if (response.ErrorNumber == nil || *response.ErrorNumber == model.ErrorNumberTypeNoError) && refresh != nil {
				refresh()
			}
			if resultCB != nil {
				resultCB(*response, *msgCounter)
			}
		}
	}
	return registrar.AddResponseCallback(*msgCounter, cb)
}
