package provider

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly"
	shtypes "github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &ScriptResource{}
var _ resource.ResourceWithImportState = &ScriptResource{}

func NewScriptResource() resource.Resource {
	return &ScriptResource{}
}

// ScriptResource defines the resource implementation.
type ScriptResource struct {
	client *http.Client
}

// ScriptResourceModel describes the resource data model.
type ScriptResourceModel struct {
	Device   types.Object `tfsdk:"device"`
	Id       types.String `tfsdk:"id"`
	ScriptId types.Int32  `tfsdk:"script_id"`
	Name     types.String `tfsdk:"name"`
	Enabled  types.Bool   `tfsdk:"enabled"`
	Started  types.Bool   `tfsdk:"started"`
	Code     types.String `tfsdk:"code"`
}

func (r *ScriptResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_script"
}

func (r *ScriptResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Script resource",

		Attributes: map[string]schema.Attribute{
			"device": schema.ObjectAttribute{
				MarkdownDescription: "Device Id",
				Required:            true,
				Sensitive:           true,
				AttributeTypes: map[string]attr.Type{
					"hostname": basetypes.StringType{},
					"password": basetypes.StringType{},
					"mac":      basetypes.StringType{},
				},
			},

			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Script Id",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},

			"script_id": schema.Int32Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},

			"name": schema.StringAttribute{
				MarkdownDescription: "Script name",
				Required:            true,
			},

			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Run script at device startup",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},

			"started": schema.BoolAttribute{
				MarkdownDescription: "Script should be started",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},

			"code": schema.StringAttribute{
				MarkdownDescription: "Script source code",
				Required:            true,
			},
		},
	}
}

func (r *ScriptResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*http.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *ScriptResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ScriptResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(data.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{})...)
	device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)

	// Create the script
	res, err := device.Script.Create(data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create script, got error: %s", err))
		return
	}

	// Store the Id
	data.Id = types.StringValue(fmt.Sprintf("shelly:device:%s:scripts:%d", deviceConf.Mac, res.Id))
	data.ScriptId = types.Int32Value(int32(res.Id))

	// Put the script content
	_, err = device.Script.PutLongCode(res.Id, strings.NewReader(data.Code.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to write code, got error: %s", err))
		return
	}

	// Enable the script if required
	if data.Enabled.ValueBool() {
		_, err = device.Script.SetEnabled(res.Id, true)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to enable script, got error: %s", err))
			return
		}
	}

	// Start the script if required
	if data.Started.ValueBool() {
		_, err = device.Script.Start(res.Id)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to start script, got error: %s", err))
			return
		}
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ScriptResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ScriptResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(data.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{})...)
	device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)
	scriptId := int(data.ScriptId.ValueInt32())

	tflog.Info(ctx, "Reading state", map[string]interface{}{
		"scriptId": scriptId,
		"data":     data.ScriptId,
	})

	// Read the code
	codeRes, err := device.Script.GetCode(shtypes.ScriptGetCodeParams{
		Id: scriptId,
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read script code: %s", err))
		return
	}
	data.Code = types.StringValue(codeRes.Data)
	tflog.Info(ctx, "Read code")

	// Read name & enabled state
	configRes, err := device.Script.GetConfig(scriptId)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read script code: %s", err))
		return
	}
	tflog.Info(ctx, "Read config", map[string]interface{}{
		"name":    configRes.Name,
		"enabled": configRes.Enable,
	})
	data.Name = types.StringValue(configRes.Name)
	data.Enabled = types.BoolValue(configRes.Enable)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ScriptResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ScriptResourceModel
	var current ScriptResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &current)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(plan.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{})...)
	device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)
	scriptId := int(current.ScriptId.ValueInt32())

	// If Name has changed...
	if !plan.Name.Equal(current.Name) {
		tflog.Info(ctx, fmt.Sprintf("Updating script %d name to '%s'", scriptId, plan.Name.ValueString()))
		_, err := device.Script.SetConfig(shtypes.ScriptSetConfigParams{
			Id: scriptId,
			Config: shtypes.ScriptSettableConfig{
				Name: plan.Name.ValueString(),
			},
		})
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update script name: %s", err))
			return
		}
		tflog.Info(ctx, "Updated name")
	}

	// If Started has changed...
	if !plan.Started.Equal(current.Started) {
		tflog.Info(ctx, fmt.Sprintf("Setting started from %t to %t", current.Started.ValueBool(), plan.Started.ValueBool()))
		var err error
		if plan.Started.ValueBool() {
			_, err = device.Script.Start(scriptId)
		} else {
			_, err = device.Script.Stop(scriptId)
		}
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update script running state: %s", err))
			return
		}
	}

	// If Enabled has changed...
	if !plan.Enabled.Equal(current.Enabled) {
		_, err := device.Script.SetEnabled(scriptId, plan.Enabled.ValueBool())
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update script enabled state: %s", err))
			return
		}
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ScriptResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ScriptResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(data.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{})...)
	device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)

	stopRes, err := device.Script.Stop(int(data.ScriptId.ValueInt32()))
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to stop script: %s", err))
		return
	}

	if stopRes.WasRunning {
		tflog.Info(ctx, "Script stopped")
	}

	_, err = device.Script.Delete(int(data.ScriptId.ValueInt32()))
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete script: %s", err))
		return
	}

	tflog.Info(ctx, "Script deleted")

}

func (r *ScriptResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
