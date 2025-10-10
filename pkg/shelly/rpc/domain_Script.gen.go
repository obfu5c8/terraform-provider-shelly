// This file was auto-generated. Do not edit
package rpc

import "github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"

func NewScriptDomain(client Client) ScriptDomain {
	return ScriptDomain{client: client}
}

type ScriptDomain struct {
	client Client
}

/*
This method creates a new script.
*/
func (d ScriptDomain) Create(params types.ScriptCreateParams) (out types.ScriptCreateResult, err error) {
	err = InvokeMethod(d.client, "Script.Create", params, &out)
	return
}

/*
This method removes specified script.
*/
func (d ScriptDomain) Delete(params types.ScriptDeleteParams) (out types.ScriptDeleteResult, err error) {
	err = InvokeMethod(d.client, "Script.Delete", params, &out)
	return
}

/*
This method allows uploading code to an existing, but not currently running script.
If the script is running, it must be stopped before trying to overwrite, otherwise
an error is returned. Furthermore, the maximum size of a script is limited, see the
section on resource limits.

Uploading of code might need to happen in chunks. If the size of the file to be
uploaded is large, and there is a need to upload files in chunks use the append
parameter to add the next part of the content.
*/
func (d ScriptDomain) PutCode(params types.ScriptPutCodeParams) (out types.ScriptPutCodeResult, err error) {
	err = InvokeMethod(d.client, "Script.PutCode", params, &out)
	return
}

/*
This method downloads code from an existing script.
*/
func (d ScriptDomain) GetCode(params types.ScriptGetCodeParams) (out types.ScriptGetCodeResult, err error) {
	err = InvokeMethod(d.client, "Script.GetCode", params, &out)
	return
}

/*
This method runs a script.

Up to 3 scripts can be running at any given time.

If there is no code put in the script the method will return an error.
*/
func (d ScriptDomain) Start(params types.ScriptStartParams) (out types.ScriptStartResult, err error) {
	err = InvokeMethod(d.client, "Script.Start", params, &out)
	return
}

/*
This method stops the execution of a script.
*/
func (d ScriptDomain) Stop(params types.ScriptStopParams) (out types.ScriptStopResult, err error) {
	err = InvokeMethod(d.client, "Script.Stop", params, &out)
	return
}

/*
This method lists all scripts.
*/
func (d ScriptDomain) List() (out types.ScriptListResult, err error) {
	err = InvokeMethod[any](d.client, "Script.List", nil, &out)
	return
}

/*
This method updates to config for a given script.
*/
func (d ScriptDomain) SetConfig(params types.ScriptSetConfigParams) (out types.ScriptSetConfigResult, err error) {
	err = InvokeMethod(d.client, "Script.SetConfig", params, &out)
	return
}

/*
This method returns the config for a given script.
*/
func (d ScriptDomain) GetConfig(params types.ScriptGetConfigParams) (out types.ScriptGetConfigResult, err error) {
	err = InvokeMethod(d.client, "Script.GetConfig", params, &out)
	return
}

/*
Get the current status of a given script
*/
func (d ScriptDomain) GetStatus(params types.ScriptGetStatusParams) (out types.ScriptGetStatusResult, err error) {
	err = InvokeMethod(d.client, "Script.GetStatus", params, &out)
	return
}

/*
This method evaluates or executes some code inside of a specified script.

The specified script must be running.
*/
func (d ScriptDomain) Eval(params types.ScriptEvalParams) (out types.ScriptEvalResult, err error) {
	err = InvokeMethod(d.client, "Script.Eval", params, &out)
	return
}
