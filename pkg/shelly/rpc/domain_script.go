package rpc

import (
	"fmt"
	"io"

	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"
)

// Additional methods for the Script domain

// A wrapper around PutCode calls to simplify sending large chunks of code
// in a single call.
func (d ScriptDomain) PutLongCode(id int, code io.Reader) (out types.ScriptPutCodeResult, err error) {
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
