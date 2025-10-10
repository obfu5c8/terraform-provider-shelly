package types

type ScriptCreateParams struct {
	// Name to give the new script
	Name string `json:"name"`
}

type ScriptCreateResult struct {
	// Id of the newly created script
	Id int `json:"id"`
}

type ScriptDeleteParams struct {
	// Id of the script to delete
	Id int `json:"id"`
}

type ScriptDeleteResult struct {
	// null?
}

type ScriptStartParams struct {
	// Id of the script to stop
	Id int `json:"id"`
}

type ScriptStartResult struct {
	// True if the script was already running
	WasRunning bool `json:"was_running"`
}

type ScriptStopParams struct {
	// Id of the script to stop
	Id int `json:"id"`
}

type ScriptStopResult struct {
	// False if the script was already stopped
	WasRunning bool `json:"was_running"`
}

type ScriptPutCodeParams struct {
	// Id of the script to put code to
	Id int `json:"id"`
	// The code to put
	Code string `json:"code"`
	// True to append rather than overwrite
	Append bool `json:"append"`
}

type ScriptPutCodeResult struct {
	// Length of code written
	Len int `json:"len"`
}

type ScriptSettableConfig struct {
	// Name of the script
	Name string `json:"name,omitempty"`
	// true if the script runs by default on boot, false otherwise
	Enable bool `json:"enable"`
}

type ScriptConfig struct {
	// Id of the script
	Id int `json:"id"`
	// Name of the script
	Name string `json:"name,omitempty"`
	// true if the script runs by default on boot, false otherwise
	Enable bool `json:"enable"`
}

type ScriptSetConfigParams struct {
	// Id of the script
	Id int `json:"id"`
	// Configuration that the method takes
	Config ScriptSettableConfig `json:"config"`
}

type ScriptSetConfigResult struct {
	RestartRequired bool `json:"restart_required"`
}

type ScriptGetConfigParams struct {
	Id int `json:"id"`
}

type ScriptGetConfigResult = ScriptConfig

type ScriptGetCodeParams struct {
	// Id of the script
	Id int `json:"id"`
	// Byte offset from the beginning. Default value: 0. Optional
	Offset int `json:"offset,omitempty"`
	//Bytes to read. Default value: maximum possible number of bytes till the end is reached. Optional
	Len int `json:"len,omitempty"`
}

type ScriptGetCodeResult struct {
	// The requested data chunk
	Data string `json:"data"`
	// Number of bytes remaining till the end of the code
	Left int `json:"left"`
}

type ScriptListResult struct {
	Scripts []ScriptListResultScript `json:"scripts"`
}

type ScriptListResultScript struct {
	// Id of the script
	Id int `json:"id"`
	// Name of the script
	Name string `json:"name"`
	// true if the script runs by default on boot, false otherwise
	Enable bool `json:"enable"`
	// true if currently running, false otherwise
	Running bool `json:"running"`
}

type ScriptGetStatusParams struct {
	// Id of the script
	Id int `json:"id"`
}

type ScriptGetStatusResult struct {
	Running bool `json:"running"`
}

type ScriptEvalParams struct {
	// Id of the script
	Id int `json:"id"`
	// Code to evaluate inside the script. Required
	Code string `json:"code"`
}

type ScriptEvalResult struct {
	Result string `json:"result"`
}
