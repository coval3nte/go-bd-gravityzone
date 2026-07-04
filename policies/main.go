package policies

import (
	"github.com/coval3nte/go-bd-gravityzone/jsonrpc"
)

const api = "/v%s/jsonrpc/policies"

func GetApi() string {
	return api
}

func NewAssignPolicy() jsonrpc.Request[AssignPolicy] {
	r := jsonrpc.NewRequest[AssignPolicy]("assignPolicy")
	r.Params.SetApiVersion("1.1")
	return r
}

func DecodeAssignPolicy(body []byte) (jsonrpc.Response[bool], error) {
	return jsonrpc.NewResponse[bool](body)
}
