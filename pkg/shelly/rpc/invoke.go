package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func InvokeMethod[P, R any](client Client, method string, params P, result *R) error {
	reqBody := &RPCRequestFrame[P]{
		Id:     1,
		Method: method,
		Params: params,
	}

	var buf bytes.Buffer
	err := json.NewEncoder(&buf).Encode(reqBody)
	if err != nil {
		return err
	}

	res, err := client.http.Post(client.endpoint, "application/json", &buf)
	if err != nil {
		return err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	response := RPCResponseFrame[R]{}
	response.Result = result

	err = json.Unmarshal(body, &response)
	if err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}

	if response.Error != nil {
		return newShellyError(*response.Error)
	}

	return nil
}
