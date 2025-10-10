package rpc

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidArgument = errors.New(preamble(-103))
var ErrNotFound = errors.New(preamble(-105))

func newShellyError(e RPCError) error {
	return ShellyError{code: e.Code, msg: e.Message}
}

func preamble(code int) string {
	return fmt.Sprintf("shelly error %d", code)
}

type ShellyError struct {
	code int
	msg  string
}

func (s ShellyError) preamble() string {
	return preamble(s.code)
}

// Error implements error.
func (s ShellyError) Error() string {
	return fmt.Sprintf("%s %s", s.preamble(), s.msg)
}

func (s ShellyError) Is(target error) bool {
	if err, ok := target.(ShellyError); ok {
		return err.code == s.code
	}
	if strings.HasPrefix(target.Error(), s.preamble()) {
		return true
	}
	return false
}

var _ error = ShellyError{}
