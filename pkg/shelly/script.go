package shelly

import (
	"fmt"
	"io"

	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc"
	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"
)

type DeviceScript struct {
	rpc.ScriptDomain
}

func (d DeviceScript) GetStatus(id int) (types.ScriptGetStatusResult, error) {
	return d.ScriptDomain.GetStatus(types.ScriptGetStatusParams{
		Id: id,
	})
}

func (d DeviceScript) GetConfig(id int) (types.ScriptGetConfigResult, error) {
	return d.ScriptDomain.GetConfig(types.ScriptGetConfigParams{
		Id: id,
	})
}

func (d DeviceScript) Start(id int) (types.ScriptStartResult, error) {
	return d.ScriptDomain.Start(types.ScriptStartParams{
		Id: id,
	})
}

func (d DeviceScript) Stop(id int) (types.ScriptStopResult, error) {
	return d.ScriptDomain.Stop(types.ScriptStopParams{
		Id: id,
	})
}

func (d DeviceScript) Create(name string) (types.ScriptCreateResult, error) {
	return d.ScriptDomain.Create(types.ScriptCreateParams{
		Name: name,
	})
}

func (d DeviceScript) Delete(id int) (types.ScriptDeleteResult, error) {
	return d.ScriptDomain.Delete(types.ScriptDeleteParams{
		Id: id,
	})
}

func (d DeviceScript) SetEnabled(id int, enabled bool) (types.ScriptSetConfigResult, error) {
	return d.SetConfig(types.ScriptSetConfigParams{
		Id: id,
		Config: types.ScriptSettableConfig{
			Enable: enabled,
		},
	})
}

// A wrapper around PutCode calls to simplify sending large chunks of code
// in a single call.
func (d DeviceScript) PutLongCode(id int, code io.Reader) (out types.ScriptPutCodeResult, err error) {
	const CodeChunkLength = 1024
	buf := make([]byte, CodeChunkLength)

	bytesRead := 0
	iterations := 0
	totalBytesSent := 0
	isEOF := false
	for {
		iterations += 1

		bytesRead, err = code.Read(buf)
		isEOF = err == io.EOF
		if err != nil && !isEOF {
			return out, fmt.Errorf("reading page %d of code: %w", iterations, err)
		}

		if bytesRead > 0 {

			out, err = d.PutCode(types.ScriptPutCodeParams{
				Id:     id,
				Code:   string(buf[:bytesRead]),
				Append: iterations > 1,
			})

			if err != nil {
				return out, fmt.Errorf("putting page %d of code: %w", iterations, err)
			}
			totalBytesSent += bytesRead
		}

		if isEOF {
			break
		}
	}

	return types.ScriptPutCodeResult{
		Len: totalBytesSent,
	}, nil

}
