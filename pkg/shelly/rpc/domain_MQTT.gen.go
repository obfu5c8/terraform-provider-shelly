// This file was auto-generated. Do not edit
package rpc

import "github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"

func NewMQTTDomain(client Client) MQTTDomain {
	return MQTTDomain{client: client}
}

type MQTTDomain struct {
	client Client
}

/*
 */
func (d MQTTDomain) GetConfig() (out types.MQTTGetConfigResult, err error) {
	err = InvokeMethod[any](d.client, "MQTT.GetConfig", nil, &out)
	return
}

/*
 */
func (d MQTTDomain) SetConfig(params types.MQTTSetConfigParams) (out types.MQTTSetConfigResult, err error) {
	err = InvokeMethod(d.client, "MQTT.SetConfig", params, &out)
	return
}

/*
 */
func (d MQTTDomain) GetStatus() (out types.MQTTGetStatusResult, err error) {
	err = InvokeMethod[any](d.client, "MQTT.GetStatus", nil, &out)
	return
}
