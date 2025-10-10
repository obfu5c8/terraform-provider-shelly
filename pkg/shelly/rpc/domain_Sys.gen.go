// This file was auto-generated. Do not edit
package rpc

import "github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"

func NewSysDomain(client Client) SysDomain {
	return SysDomain{client: client}
}

type SysDomain struct {
	client Client
}

/*
Returns system configuration
*/
func (d SysDomain) GetConfig() (out types.SysGetConfigResult, err error) {
	err = InvokeMethod[any](d.client, "Sys.GetConfig", nil, &out)
	return
}
