package types

type MQTTConfig struct {
}

type MQTTSetConfigParams = struct {
	// True if MQTT connection is enabled, false otherwise
	Enable bool `json:"enable"`

	// Host name of the MQTT server. Can be followed by port number - host:port
	Server string `json:"server"`

	// Identifies each MQTT client that connects to an MQTT brokers
	ClientId string `json:"client_id"`

	// Username
	User string `json:"user,omitempty"`

	// Password
	Password string `json:"pass,omitempty"`

	// Type of the TCP sockets
	//
	// 		`null`        - Plain TCP connection
	// 		`*`           - TLS with disabled certificate validation
	// 		`user_ca.pem` - TLS connection verified by the user-provided CA
	// 		`ca.pem`.     - TLS connection verified by the built-in CA bundle
	SslCa string `json:"ssl_ca"`

	// Prefix of the topics on which device publish/subscribe.
	//
	// Limited to 300 characters.
	// Could not start with $ and [#, +, %, ?] are not allowed.
	//
	// Null means deviceId is used as topic prefix
	TopicPrefix string `json:"topic_prefix"`

	// Enables RPC notifications (NotifyStatus and NotifyEvent) to be published
	// on <device_id|topic_prefix>/events/rpc (<topic_prefix> when a custom prefix
	// is set, <device_id> otherwise).
	//
	// Default value: true.
	RpcNtf bool `json:"rpc_ntf"`

	// Enables publishing the complete component status on <device_id|topic_prefix>/status/<component>:<id>
	// (<topic_prefix> when a custom prefix is set, <device_id> otherwise).
	// The complete status will be published if a signifficant change occurred.
	//
	// Default value: false
	StatusNtf bool `json:"status_ntf"`

	// Enable or diable usage of client certifactes to use MQTT with encription.
	//
	// Default: false
	UseClientCert bool `json:"use_client_cert"`

	// Enable MQTT RPC feature.
	//
	// Default value: false
	EnableRpc bool `json:"enable_rpc"`

	// Enable the MQTT control feature.
	//
	// Default value: true
	EnableControl bool `json:"enable_control"`
}

type MQTTSetConfigResult struct {
	RestartRequired bool `json:"restart_required"`
}

type MQTTGetConfigResult struct {
	// True if MQTT connection is enabled, false otherwise
	Enable bool `json:"enable"`

	// Host name of the MQTT server. Can be followed by port number - host:port
	Server string `json:"server"`

	// Identifies each MQTT client that connects to an MQTT brokers
	ClientId string `json:"client_id"`

	// Username
	User string `json:"user"`

	// Type of the TCP sockets
	//
	// 		`null`        - Plain TCP connection
	// 		`*`           - TLS with disabled certificate validation
	// 		`user_ca.pem` - TLS connection verified by the user-provided CA
	// 		`ca.pem`.     - TLS connection verified by the built-in CA bundle
	SslCa string `json:"ssl_ca"`

	// Prefix of the topics on which device publish/subscribe.
	//
	// Limited to 300 characters.
	// Could not start with $ and [#, +, %, ?] are not allowed.
	//
	// Null means deviceId is used as topic prefix
	TopicPrefix string `json:"topic_prefix"`

	// Enables RPC notifications (NotifyStatus and NotifyEvent) to be published
	// on <device_id|topic_prefix>/events/rpc (<topic_prefix> when a custom prefix
	// is set, <device_id> otherwise).
	//
	// Default value: true.
	RpcNtf bool `json:"rpc_ntf"`

	// Enables publishing the complete component status on <device_id|topic_prefix>/status/<component>:<id>
	// (<topic_prefix> when a custom prefix is set, <device_id> otherwise).
	// The complete status will be published if a signifficant change occurred.
	//
	// Default value: false
	StatusNtf bool `json:"status_ntf"`

	// Enable or diable usage of client certifactes to use MQTT with encription.
	//
	// Default: false
	UseClientCert bool `json:"use_client_cert"`

	// Enable MQTT RPC feature.
	//
	// Default value: false
	EnableRpc bool `json:"enable_rpc"`

	// Enable the MQTT control feature.
	//
	// Default value: true
	EnableControl bool `json:"enable_control"`
}

type MQTTGetStatusResult struct {
	// True if the device is MQTT connected, false otherwise
	Connected bool `json:"connected"`
}
