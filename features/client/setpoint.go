package client

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

type Setpoint struct {
	*Feature

	*internal.SetpointCommon
}

// Get a new Setpoint features helper
//
// - The feature on the local entity has to be of role client
// - The feature on the remote entity has to be of role server
func NewSetpoint(
	localEntity spineapi.EntityLocalInterface,
	remoteEntity spineapi.EntityRemoteInterface,
) (*Setpoint, error) {
	feature, err := NewFeature(model.FeatureTypeTypeSetpoint, localEntity, remoteEntity)
	if err != nil {
		return nil, err
	}

	sp := &Setpoint{
		Feature:        feature,
		SetpointCommon: internal.NewRemoteSetpoint(feature.featureRemote),
	}

	return sp, nil
}

var _ api.SetpointClientInterface = (*Setpoint)(nil)

// request FunctionTypeSetpointDescriptionListData from a remote device
func (s *Setpoint) RequestSetpointDescriptions(
	selector *model.SetpointDescriptionListDataSelectorsType,
	elements *model.SetpointDescriptionDataElementsType,
) (*model.MsgCounterType, error) {
	return s.requestData(model.FunctionTypeSetpointDescriptionListData, selector, elements)
}

// request FunctionTypeSetpointConstraintsListData from a remote device
func (s *Setpoint) RequestSetpointConstraints(
	selector *model.SetpointConstraintsListDataSelectorsType,
	elements *model.SetpointConstraintsDataElementsType,
) (*model.MsgCounterType, error) {
	return s.requestData(model.FunctionTypeSetpointConstraintsListData, selector, elements)
}

// request FunctionTypeSetpointListData from a remote device
func (s *Setpoint) RequestSetpoints(
	selector *model.SetpointListDataSelectorsType,
	elements *model.SetpointDataElementsType,
) (*model.MsgCounterType, error) {
	return s.requestData(model.FunctionTypeSetpointListData, selector, elements)
}

// write the given setpoint data to the remote device, optionally deleting elements first,
// returns the message counter of the sent message
func (s *Setpoint) WriteSetpointListData(
	data []model.SetpointDataType,
	deleteSelectors *model.SetpointListDataSelectorsType,
	deleteElements *model.SetpointDataElementsType,
) (*model.MsgCounterType, error) {
	return s.WriteSetpointListDataWithResult(data, deleteSelectors, deleteElements, nil)
}

// WriteSetpointListDataWithResult writes setpoints and optionally reports the
// device result. If a full write is rejected, any cache rollback precedes the callback.
func (s *Setpoint) WriteSetpointListDataWithResult(
	data []model.SetpointDataType,
	deleteSelectors *model.SetpointListDataSelectorsType,
	deleteElements *model.SetpointDataElementsType,
	resultCB func(model.ResultDataType, model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if len(data) == 0 {
		return nil, api.ErrMissingData
	}

	// the remote server has to advertise the write operation for this function
	operation := s.featureRemote.Operations()[model.FunctionTypeSetpointListData]
	if operation == nil || !operation.Write() {
		return nil, api.ErrOperationOnFunctionNotSupported
	}

	var filters []model.FilterType
	var delFilter *model.FilterType
	if deleteSelectors != nil && deleteElements != nil {
		delFilter = &model.FilterType{
			CmdControl:                &model.CmdControlType{Delete: &model.ElementTagType{}},
			SetpointListDataSelectors: deleteSelectors,
			SetpointDataElements:      deleteElements,
		}
		filters = append(filters, *delFilter)
	}
	filters = append(filters, *model.NewFilterTypePartial())

	// use a partial write when the server supports it, otherwise merge the
	// modified entries into the cached list and write the complete list, so
	// unrelated setpoints are not dropped by a full replacement
	if !operation.WritePartial() {
		filters = nil
		updateData := &model.SetpointListDataType{
			SetpointData: data,
		}
		mergedData, err := s.mergeFullList(model.FunctionTypeSetpointListData, updateData, nil, delFilter)
		if err != nil {
			return nil, err
		}
		merged, ok := mergedData.([]model.SetpointDataType)
		if !ok {
			return nil, api.ErrDataInvalid
		}
		data = merged
	}

	cmd := model.CmdType{
		SetpointListData: &model.SetpointListDataType{
			SetpointData: data,
		},
	}
	var responseCB func(spineapi.ResponseMessage)
	if resultCB != nil {
		responseCB = func(msg spineapi.ResponseMessage) {
			if result, ok := msg.Data.(*model.ResultDataType); ok {
				resultCB(*result, msg.MsgCounterReference)
			}
		}
	}

	if filters != nil {
		cmd.Filter = filters
		cmd.Function = util.Ptr(model.FunctionTypeSetpointListData)
		msgCounter, err := s.remoteDevice.Sender().Write(s.featureLocal.Address(), s.featureRemote.Address(), cmd)
		if err == nil && msgCounter != nil && responseCB != nil {
			s.addWriteResponseCallback(*msgCounter, responseCB)
		}
		return msgCounter, err
	}

	return s.writeFullListWithResponse(model.FunctionTypeSetpointListData, cmd.SetpointListData, cmd, responseCB)
}
