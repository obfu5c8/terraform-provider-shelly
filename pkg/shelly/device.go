package shelly

import (
	"fmt"
	"net/http"

	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc"
)

func NewDevice(hostname string) Device {

	return NewDeviceWithHttpClient(hostname, http.DefaultClient)
}

func NewDeviceWithHttpClient(hostname string, http *http.Client) Device {
	client := rpc.NewClient(fmt.Sprintf("http://%s/rpc", hostname), http)

	d := Device{
		Sys:    DeviceSys{rpc.NewSysDomain(client)},
		Script: DeviceScript{rpc.NewScriptDomain(client)},
		Mqtt:   DeviceMqtt{rpc.NewMQTTDomain(client)},
	}

	return d
}

type Device struct {
	Sys    DeviceSys
	Script DeviceScript
	Mqtt   DeviceMqtt
}
