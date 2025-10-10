package types

type SysGetConfigResult = SysConfig

type SysConfig struct {
	// Configuration revision. This number will be incremented for
	// every configuration change of a device component. If the new
	// config value is the same as the old one there will be no change
	// of this property.
	//
	// Can not be modified explicitly by a call to Sys.SetConfig
	CfgRev int `json:"cfg_rev"`

	// Information about the device
	Device SysDeviceConfig `json:"device"`

	// Information about the current location of the device
	Location SysLocationConfig `json:"location"`
}

type SysDeviceConfig struct {
	// Name of the device
	Name string `json:"name"`
	// Experimental. Decreases power consumption when set to true, at the cost of reduced execution speed and increased network latency
	EcoMode bool `json:"eco_mode"`
	// Read-only base MAC address of the device
	Mac string `json:"mac"`
	// Read-only build identifier of the current firmware image
	FwId string `json:"fw_id"`
	// Name of the device profile (only applicable for multi-profile devices)
	Profile string `json:"profile"`
	// If true, device is shown in 'Discovered devices'. If false, the device is hidden.
	Discoverable bool `json:"discoverable"`
	// Enable/disable addon board (if supported). Range of values: `sensor`, `prooutput`, `LoRa`; `null` to disable.
	AddonType string `json:"addon_type,omitempty"`
	// Enable/disable outputs toggle when the system (reset) button is pressed (shown if applicable).
	SysBtnToggle bool `json:"sys_btn_toggle,omitempty"`
}

type SysLocationConfig struct {
	// Timezone (null if unavailable)
	Tz string `json:"tz"`

	// Latitude in degrees (null if unavailable)
	Lat float32 `json:"lat,omitempty"`

	// Longitude in degrees (null if unavailable)
	Lon float32 `json:"lon,omitempty"`
}
