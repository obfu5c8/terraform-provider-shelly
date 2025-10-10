package rpc

type RPCRequestFrame[T any] struct {
	Id     uint32 `json:"id"`
	Method string `json:"method"`
	Params T      `json:"params,omitempty"`
}

type RPCResponseFrame[T any] struct {
	Id     uint32    `json:"id"`
	Src    string    `json:"string"`
	Result *T        `json:"result"`
	Error  *RPCError `json:"error"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
