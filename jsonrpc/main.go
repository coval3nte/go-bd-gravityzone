package jsonrpc

import (
	"encoding/json"
	"errors"
	"strconv"
)

type Request[params interface{}] struct {
	Jsonrpc string `json:"jsonrpc"`
	Method  string `json:"method"`
	Id      any    `json:"id"`
	Params  params `json:"params,omitempty"`
}

func NewRequest[params interface{}](method string) Request[params] {
	return Request[params]{
		Jsonrpc: "2.0",
		Method:  method,
		Id:      1,
		Params:  *new(params),
	}
}

type Response[result any] struct {
	Jsonrpc string  `json:"jsonrpc"`
	Id      any     `json:"id"`
	Result  *result `json:"result,omitempty"`
	Error   *struct {
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	} `json:"error,omitempty"`
}

func NewResponse[T any](body []byte) (Response[T], error) {
	response := *new(Response[T])
	if err := json.Unmarshal(body, &response); err != nil {
		return Response[T]{}, err
	}

	if response.Error != nil {
		return Response[T]{}, errors.New(strconv.Itoa(response.Error.Code))
	}

	return response, nil
}
