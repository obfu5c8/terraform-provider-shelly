package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly"
	shtypes "github.com/obfu5c8/terraform-provider-shelly/pkg/shelly/rpc/types"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &MqttResource{}
var _ resource.ResourceWithImportState = &MqttResource{}

func NewMqttResource() resource.Resource {
	return &MqttResource{}
}

// MqttResource defines the resource implementation.
type MqttResource struct {
	client *http.Client
}

// MqttResourceModel describes the resource data model.
type MqttResourceModel struct {
	Id     types.String `tfsdk:"id"`
	Device types.Object `tfsdk:"device"`

	Enabled       types.Bool   `tfsdk:"enabled"`
	Server        types.String `tfsdk:"server"`
	ClientId      types.String `tfsdk:"client_id"`
	User          types.String `tfsdk:"user"`
	Password      types.String `tfsdk:"password"`
	SslCa         types.String `tfsdk:"ssl_ca"`
	TopicPrefix   types.String `tfsdk:"topic_prefix"`
	RpcNtf        types.Bool   `tfsdk:"rpc_ntf"`
	StatusNtf     types.Bool   `tfsdk:"status_ntf"`
	UseClientCert types.Bool   `tfsdk:"use_client_cert"`
	EnableRpc     types.Bool   `tfsdk:"enable_rpc"`
	EnableControl types.Bool   `tfsdk:"enable_control"`
}

func (r *MqttResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mqtt"
}

func (r *MqttResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "MQTT resource",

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
				MarkdownDescription: "Resource Id",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},

			"enabled": schema.BoolAttribute{
				Required: true,
			},

			"server": schema.StringAttribute{
				MarkdownDescription: "MQTT Server address",
				Optional:            true,
			},

			"client_id": schema.StringAttribute{
				MarkdownDescription: "Client Id for connections",
				Optional:            true,
			},

			"user": schema.StringAttribute{
				MarkdownDescription: "Username",
				Optional:            true,
			},

			"password": schema.StringAttribute{
				MarkdownDescription: "Password",
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
			},

			"ssl_ca": schema.StringAttribute{
				MarkdownDescription: "SSL CA type",
				Optional:            true,
			},

			"topic_prefix": schema.StringAttribute{
				MarkdownDescription: "Topic Prefix",
				Optional:            true,
			},

			"rpc_ntf": schema.BoolAttribute{
				MarkdownDescription: "",
				Optional:            true,
			},

			"status_ntf": schema.BoolAttribute{
				MarkdownDescription: "",
				Optional:            true,
			},

			"use_client_cert": schema.BoolAttribute{
				MarkdownDescription: "",
				Optional:            true,
			},

			"enable_rpc": schema.BoolAttribute{
				MarkdownDescription: "",
				Optional:            true,
			},

			"enable_control": schema.BoolAttribute{
				MarkdownDescription: "",
				Optional:            true,
			},
		},
	}
}

func (r *MqttResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *MqttResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data MqttResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(data.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{})...)
	// device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)

	data.Id = types.StringValue(fmt.Sprintf("shelly:device:%s:mqtt", deviceConf.Mac))

	// // Create the script
	// res, err := device.Mqtt.Create(data.Name.ValueString())
	// if err != nil {
	// 	resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create script, got error: %s", err))
	// 	return
	// }

	// // Store the Id
	// data.Id = types.StringValue(fmt.Sprintf("%s/scripts/%d", deviceConf.Hostname, res.Id))
	// data.MqttId = types.Int32Value(int32(res.Id))

	// // Put the script content
	// _, err = device.Mqtt.PutLongCode(res.Id, strings.NewReader(data.Code.ValueString()))
	// if err != nil {
	// 	resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to write code, got error: %s", err))
	// 	return
	// }

	// // Enable the script if required
	// if data.Enabled.ValueBool() {
	// 	_, err = device.Mqtt.SetEnabled(res.Id, true)
	// 	if err != nil {
	// 		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to enable script, got error: %s", err))
	// 		return
	// 	}
	// }

	// // Start the script if required
	// if data.Started.ValueBool() {
	// 	_, err = device.Mqtt.Start(res.Id)
	// 	if err != nil {
	// 		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to start script, got error: %s", err))
	// 		return
	// 	}
	// }

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MqttResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MqttResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Device.IsNull() {
		resp.Diagnostics.AddError("UNKNOWN DEVICE", "Device is null")
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(data.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{
		UnhandledNullAsEmpty: true,
	})...)
	device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Device created", map[string]interface{}{"conf": deviceConf})
	// Read the code
	cfg, err := device.Mqtt.GetConfig()
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read script code: %s", err))
		return
	}
	data.Id = types.StringValue(fmt.Sprintf("shelly:device:%s:mqtt", deviceConf.Mac))
	data.ClientId = types.StringValue(cfg.ClientId)
	data.EnableControl = types.BoolValue(cfg.EnableControl)
	data.EnableRpc = types.BoolValue(cfg.EnableRpc)
	data.Enabled = types.BoolValue(cfg.Enable)
	data.RpcNtf = types.BoolValue(cfg.RpcNtf)
	data.Server = types.StringValue(cfg.Server)
	data.SslCa = types.StringValue(cfg.SslCa)
	data.StatusNtf = types.BoolValue(cfg.StatusNtf)
	data.TopicPrefix = types.StringValue(cfg.TopicPrefix)
	data.UseClientCert = types.BoolValue(cfg.UseClientCert)
	data.User = types.StringValue(cfg.User)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MqttResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan MqttResourceModel
	var current MqttResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &current)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(plan.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{})...)
	device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)

	device.Mqtt.SetConfig(shtypes.MQTTSetConfigParams{
		Enable:        plan.Enabled.ValueBool(),
		Server:        plan.Server.ValueString(),
		ClientId:      plan.ClientId.ValueString(),
		User:          plan.User.ValueString(),
		Password:      plan.Password.ValueString(),
		SslCa:         plan.SslCa.ValueString(),
		TopicPrefix:   plan.TopicPrefix.ValueString(),
		RpcNtf:        plan.RpcNtf.ValueBool(),
		StatusNtf:     plan.StatusNtf.ValueBool(),
		UseClientCert: plan.UseClientCert.ValueBool(),
		EnableRpc:     plan.EnableRpc.ValueBool(),
		EnableControl: plan.EnableRpc.ValueBool(),
	})

	// // If Name has changed...
	// if !plan.Name.Equal(current.Name) {
	// 	tflog.Info(ctx, fmt.Sprintf("Updating script %d name to '%s'", scriptId, plan.Name.ValueString()))
	// 	_, err := device.Mqtt.SetConfig(shtypes.MqttSetConfigParams{
	// 		Id: scriptId,
	// 		Config: shtypes.MqttSettableConfig{
	// 			Name: plan.Name.ValueString(),
	// 		},
	// 	})
	// 	if err != nil {
	// 		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update script name: %s", err))
	// 		return
	// 	}
	// 	tflog.Info(ctx, "Updated name")
	// }

	// // If Started has changed...
	// if !plan.Started.Equal(current.Started) {
	// 	tflog.Info(ctx, fmt.Sprintf("Setting started from %t to %t", current.Started.ValueBool(), plan.Started.ValueBool()))
	// 	var err error
	// 	if plan.Started.ValueBool() {
	// 		_, err = device.Mqtt.Start(scriptId)
	// 	} else {
	// 		_, err = device.Mqtt.Stop(scriptId)
	// 	}
	// 	if err != nil {
	// 		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update script running state: %s", err))
	// 		return
	// 	}
	// }

	// // If Enabled has changed...
	// if !plan.Enabled.Equal(current.Enabled) {
	// 	_, err := device.Mqtt.SetEnabled(scriptId, plan.Enabled.ValueBool())
	// 	if err != nil {
	// 		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update script enabled state: %s", err))
	// 		return
	// 	}
	// }

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *MqttResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data MqttResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var deviceConf DeviceConnectionConfig
	resp.Diagnostics.Append(data.Device.As(ctx, &deviceConf, basetypes.ObjectAsOptions{})...)
	// device := shelly.NewDeviceWithHttpClient(deviceConf.Hostname, r.client)

	// TODO: Disable MQTT on the device is all we need to do

	tflog.Info(ctx, "Mqtt deleted")

}

func (r *MqttResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Info(ctx, "!!! IMPORT !!!")

	device := shelly.NewDeviceWithHttpClient(req.ID, r.client)
	cfg, err := device.Sys.GetConfig()
	if err != nil {
		return
	}

	deviceConf := DeviceConnectionConfig{
		Hostname: req.ID,
		Mac:      cfg.Device.Mac,
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("device"), deviceConf)...)

	// resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("endpoint"), parts[0])...)

	// resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
