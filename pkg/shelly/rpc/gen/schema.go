package main

var Domains = []Domain{
	SysDomain,
	ScriptDomain,
	MqttDomain,
}

var ScriptDomain = Domain{
	Name: "Script",
	Comment: `
		The Script component handles management of scripts on the device.`,
	Methods: []Method{
		{
			Name: "Create",
			Comment: `
				This method creates a new script.`,
		},
		{
			Name: "Delete",
			Comment: `
				This method removes specified script.`,
		},
		{
			Name: "PutCode",
			Comment: `
				This method allows uploading code to an existing, but not currently running script. 
				If the script is running, it must be stopped before trying to overwrite, otherwise 
				an error is returned. Furthermore, the maximum size of a script is limited, see the 
				section on resource limits.
				
				Uploading of code might need to happen in chunks. If the size of the file to be 
				uploaded is large, and there is a need to upload files in chunks use the append 
				parameter to add the next part of the content.`,
		},
		{
			Name: "GetCode",
			Comment: `
				This method downloads code from an existing script.`,
		},
		{
			Name: "Start",
			Comment: `
				This method runs a script.

				Up to 3 scripts can be running at any given time.

				If there is no code put in the script the method will return an error.`,
		},
		{
			Name: "Stop",
			Comment: `
				This method stops the execution of a script.`,
		},
		{
			Name:     "List",
			NoParams: true,
			Comment: `
				This method lists all scripts.`,
		},
		{
			Name: "SetConfig",
			Comment: `
				This method updates to config for a given script.`,
		},
		{
			Name: "GetConfig",
			Comment: `
				This method returns the config for a given script.`,
		},
		{
			Name: "GetStatus",
			Comment: `
				Get the current status of a given script`,
		},
		{
			Name: "Eval",
			Comment: `
				This method evaluates or executes some code inside of a specified script.

				The specified script must be running.`,
		},
	},
}

var SysDomain = Domain{
	Name: "Sys",
	Comment: `
		The system component provides information about general device status, resource usage, availability of firmware updates, etc.

		The system component can be used to configure aspects of the device behavior:

		log streaming over websocket, UDP or serial port. Logs can provide valuable insight about firmware behavior and enable debugging;
		UDP RPC channel availability, useful in some integration scenarios;
		Local timezone and geolocation, used for scheduling and sunrise/sunset event time calculation;
		Experimental ECO Mode, which, when enabled throttles CPU speed and enables low-power mode for the WiFi radio when possible. This can signifficantly decrease power consumption, but may increase latency.`,

	Methods: []Method{
		{
			Name:     "GetConfig",
			NoParams: true,
			Comment: `
				Returns system configuration`,
		},
	},
}

var MqttDomain = Domain{
	Name: "MQTT",
	Comment: `
		The MQTT component handles configuration and status of the outbound MQTT connection. The supported Quality of service level is 1, which guarantees that a message is delivered at least one time to the receiver. Here, you can find how to configure your device to connect to an MQTT server.

		A number of features are supported over the MQTT connection:

		an RPC channel. It can be disabled via the enable_rpc config flag.
		RPC notifications, identical to notifications emitted over other persistent RPC channels like websocket, controlled with the rpc_ntf configuration flag.
		Status updates: the entire status payload of components is published on <topic_prefix>/status/<component:id>, controlled with the status_ntf configuration flag.
		MQTT control interface for components, enabled with the enable_control configuration flag.
		MQTT supports the minimal component interface:

		MQTT.SetConfig to update the component's configuration
		MQTT.GetConfig to obtain the component's configuration
		MQTT.GetStatus to obtain the component's status
	`,

	Methods: []Method{
		{
			Name:     "GetConfig",
			NoParams: true,
			Comment: `
				`,
		},
		{
			Name: "SetConfig",
			Comment: `
				`,
		},
		{
			Name:     "GetStatus",
			NoParams: true,
			Comment: `
				`,
		},
	},
}
