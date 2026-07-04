package network

import (
	"github.com/coval3nte/go-bd-gravityzone/jsonrpc"
)

const api = "/v%s/jsonrpc/network"

func GetApi() string {
	return api
}

func NewEndpointsList() jsonrpc.Request[GetEndpointsList] {
	r := jsonrpc.NewRequest[GetEndpointsList]("getEndpointsList")
	r.Params.SetApiVersion("1.1")
	return r
}

func NewCustomGroupsList() jsonrpc.Request[GetCustomGroupsList] {
	r := jsonrpc.NewRequest[GetCustomGroupsList]("getCustomGroupsList")
	r.Params.SetApiVersion("1.0")
	return r
}

func NewManagedEndpointDetails() jsonrpc.Request[GetManagedEndpointDetails] {
	r := jsonrpc.NewRequest[GetManagedEndpointDetails]("getManagedEndpointDetails")
	r.Params.SetApiVersion("1.0")
	return r
}

func NewCreateReconfigureClientTask() jsonrpc.Request[createReconfigureClientTask] {
	r := jsonrpc.NewRequest[createReconfigureClientTask]("createReconfigureClientTask")
	r.Params.SetApiVersion("1.1")
	return r
}

func NewSetEndpointLabel() jsonrpc.Request[SetEndpointLabel] {
	r := jsonrpc.NewRequest[SetEndpointLabel]("setEndpointLabel")
	r.Params.SetApiVersion("1.0")
	return r
}

func NewCreateCustomGroup() jsonrpc.Request[CreateCustomGroup] {
	r := jsonrpc.NewRequest[CreateCustomGroup]("createCustomGroup")
	r.Params.SetApiVersion("1.1")
	return r
}

func NewDeleteCustomGroup() jsonrpc.Request[DeleteCustomGroup] {
	r := jsonrpc.NewRequest[DeleteCustomGroup]("deleteCustomGroup")
	r.Params.SetApiVersion("1.1")
	return r
}

func NewMoveEndpoints() jsonrpc.Request[MoveEndpoints] {
	r := jsonrpc.NewRequest[MoveEndpoints]("moveEndpoints")
	r.Params.SetApiVersion("1.1")
	return r
}

func NewDeleteEndpoint() jsonrpc.Request[DeleteEndpoint] {
	r := jsonrpc.NewRequest[DeleteEndpoint]("deleteEndpoint")
	r.Params.SetApiVersion("1.1")
	return r
}

func NewCreateScanTask() jsonrpc.Request[CreateScanTask] {
	r := jsonrpc.NewRequest[CreateScanTask]("createScanTask")
	r.Params.SetApiVersion("1.1")
	return r
}

func DecodeEndpointsList(body []byte) (jsonrpc.Response[EndpointList], error) {
	return jsonrpc.NewResponse[EndpointList](body)
}

func DecodeCustomGroupsList(body []byte) (jsonrpc.Response[CustomGroupsList], error) {
	return jsonrpc.NewResponse[CustomGroupsList](body)
}

func DecodeManagedEndpointDetails(body []byte) (jsonrpc.Response[ManagedEndpointDetails], error) {
	return jsonrpc.NewResponse[ManagedEndpointDetails](body)
}

func DecodeReconfigureClientTask(body []byte) (jsonrpc.Response[ReconfigureClientTask], error) {
	return jsonrpc.NewResponse[ReconfigureClientTask](body)
}

func DecodeEndpointLabel(body []byte) (jsonrpc.Response[bool], error) {
	return jsonrpc.NewResponse[bool](body)
}

func DecodeCreateCustomGroup(body []byte) (jsonrpc.Response[CreatedCustomGroup], error) {
	return jsonrpc.NewResponse[CreatedCustomGroup](body)
}

func DecodeDeleteCustomGroup(body []byte) (jsonrpc.Response[bool], error) {
	return jsonrpc.NewResponse[bool](body)
}

func DecodeMoveEndpoints(body []byte) (jsonrpc.Response[bool], error) {
	return jsonrpc.NewResponse[bool](body)
}

func DecodeDeleteEndpoint(body []byte) (jsonrpc.Response[bool], error) {
	return jsonrpc.NewResponse[bool](body)
}

func DecodeCreateScanTask(body []byte) (jsonrpc.Response[CreatedScanTask], error) {
	return jsonrpc.NewResponse[CreatedScanTask](body)
}
