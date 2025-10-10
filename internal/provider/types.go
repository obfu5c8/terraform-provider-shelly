package provider

type DeviceConnectionConfig struct {
	Hostname string  `tfsdk:"hostname"`
	Password *string `tfsdk:"password"`
	Mac      string  `tfsdk:"mac"`
}
