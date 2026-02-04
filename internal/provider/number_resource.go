// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keelco/terraform-provider-vonage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &NumberResource{}
var _ resource.ResourceWithImportState = &NumberResource{}

func NewNumberResource() resource.Resource {
	return &NumberResource{}
}

// NumberResource defines the resource implementation.
type NumberResource struct {
	client *client.Client
}

// NumberResourceModel describes the resource data model.
type NumberResourceModel struct {
	ID                    types.String `tfsdk:"id"`
	Country               types.String `tfsdk:"country"`
	MSISDN                types.String `tfsdk:"msisdn"`
	MoHTTPURL             types.String `tfsdk:"mo_http_url"`
	MoSMPPSysType         types.String `tfsdk:"mo_smpp_sys_type"`
	ApplicationID         types.String `tfsdk:"application_id"`
	VoiceCallbackType     types.String `tfsdk:"voice_callback_type"`
	VoiceCallbackValue    types.String `tfsdk:"voice_callback_value"`
	VoiceStatusCallback   types.String `tfsdk:"voice_status_callback"`
	MessagesCallbackType  types.String `tfsdk:"messages_callback_type"`
	MessagesCallbackValue types.String `tfsdk:"messages_callback_value"`
	Type                  types.String `tfsdk:"type"`
	Features              types.List   `tfsdk:"features"`
}

func (r *NumberResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_number"
}

func (r *NumberResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Manages a Vonage virtual phone number.

This resource purchases and configures a virtual phone number. When the resource is destroyed, the number is cancelled (released).

~> **Note:** Purchasing a number incurs charges on your Vonage account. Ensure you understand the pricing before creating this resource.

## Example Usage

` + "```hcl" + `
# First, search for available numbers
data "vonage_available_numbers" "us" {
  country  = "US"
  type     = "mobile"
  features = ["SMS", "VOICE"]
  size     = 1
}

# Then purchase and configure the number
resource "vonage_number" "main" {
  country = "US"
  msisdn  = data.vonage_available_numbers.us.numbers[0].msisdn

  # Link to an application
  application_id = vonage_application.example.id
}
` + "```",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier for the number (country:msisdn).",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"country": schema.StringAttribute{
				MarkdownDescription: "The two-letter country code (ISO 3166-1 alpha-2).",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"msisdn": schema.StringAttribute{
				MarkdownDescription: "The phone number in E.164 format (without the leading +).",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"mo_http_url": schema.StringAttribute{
				MarkdownDescription: "The URL for incoming SMS webhooks.",
				Optional:            true,
			},
			"mo_smpp_sys_type": schema.StringAttribute{
				MarkdownDescription: "The SMPP system type for incoming SMS.",
				Optional:            true,
			},
			"application_id": schema.StringAttribute{
				MarkdownDescription: "The Vonage application ID to link this number to.",
				Optional:            true,
			},
			"voice_callback_type": schema.StringAttribute{
				MarkdownDescription: "The type of voice callback: 'app', 'sip', 'tel', or 'vxml'.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("app", "sip", "tel", "vxml"),
				},
			},
			"voice_callback_value": schema.StringAttribute{
				MarkdownDescription: "The value for the voice callback (app ID, SIP URI, phone number, or VXML URL).",
				Optional:            true,
			},
			"voice_status_callback": schema.StringAttribute{
				MarkdownDescription: "The URL for voice status callbacks.",
				Optional:            true,
			},
			"messages_callback_type": schema.StringAttribute{
				MarkdownDescription: "The type of messages callback (typically 'app').",
				Optional:            true,
			},
			"messages_callback_value": schema.StringAttribute{
				MarkdownDescription: "The value for the messages callback.",
				Optional:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The type of number (mobile, landline, landline-toll-free).",
				Computed:            true,
			},
			"features": schema.ListAttribute{
				MarkdownDescription: "The features supported by this number (SMS, VOICE, MMS).",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (r *NumberResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *NumberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data NumberResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	country := data.Country.ValueString()
	msisdn := data.MSISDN.ValueString()

	tflog.Debug(ctx, "Buying number", map[string]any{
		"country": country,
		"msisdn":  msisdn,
	})

	// Buy the number
	err := r.client.BuyNumber(ctx, country, msisdn, "")
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to buy number, got error: %s", err))
		return
	}

	// Update number configuration if any options are set
	if r.hasUpdateOptions(&data) {
		opts := r.buildUpdateOptions(&data)
		err = r.client.UpdateNumber(ctx, country, msisdn, opts)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update number configuration, got error: %s", err))
			return
		}
	}

	// Read the number details
	number, err := r.client.GetNumber(ctx, msisdn)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read number after purchase, got error: %s", err))
		return
	}

	// Update model
	data.ID = types.StringValue(fmt.Sprintf("%s:%s", country, msisdn))
	r.updateModelFromNumber(&data, number)

	tflog.Trace(ctx, "Created number", map[string]any{
		"id":     data.ID.ValueString(),
		"msisdn": msisdn,
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NumberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data NumberResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	msisdn := data.MSISDN.ValueString()

	tflog.Debug(ctx, "Reading number", map[string]any{
		"msisdn": msisdn,
	})

	number, err := r.client.GetNumber(ctx, msisdn)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read number, got error: %s", err))
		return
	}

	r.updateModelFromNumber(&data, number)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NumberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data NumberResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	country := data.Country.ValueString()
	msisdn := data.MSISDN.ValueString()

	tflog.Debug(ctx, "Updating number", map[string]any{
		"country": country,
		"msisdn":  msisdn,
	})

	opts := r.buildUpdateOptions(&data)
	err := r.client.UpdateNumber(ctx, country, msisdn, opts)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update number, got error: %s", err))
		return
	}

	// Read the updated number
	number, err := r.client.GetNumber(ctx, msisdn)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read number after update, got error: %s", err))
		return
	}

	r.updateModelFromNumber(&data, number)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NumberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data NumberResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	country := data.Country.ValueString()
	msisdn := data.MSISDN.ValueString()

	tflog.Debug(ctx, "Cancelling number", map[string]any{
		"country": country,
		"msisdn":  msisdn,
	})

	err := r.client.CancelNumber(ctx, country, msisdn, "")
	if err != nil {
		if !client.IsNotFoundError(err) {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to cancel number, got error: %s", err))
			return
		}
	}
}

func (r *NumberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: country:msisdn (e.g., "US:14155550100")
	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("Expected import ID in format 'country:msisdn', got: %s", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("country"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("msisdn"), parts[1])...)
}

func (r *NumberResource) hasUpdateOptions(data *NumberResourceModel) bool {
	return !data.MoHTTPURL.IsNull() ||
		!data.MoSMPPSysType.IsNull() ||
		!data.ApplicationID.IsNull() ||
		!data.VoiceCallbackType.IsNull() ||
		!data.VoiceCallbackValue.IsNull() ||
		!data.VoiceStatusCallback.IsNull() ||
		!data.MessagesCallbackType.IsNull() ||
		!data.MessagesCallbackValue.IsNull()
}

func (r *NumberResource) buildUpdateOptions(data *NumberResourceModel) client.UpdateNumberOptions {
	return client.UpdateNumberOptions{
		MoHTTPURL:             data.MoHTTPURL.ValueString(),
		MoSMPPSysType:         data.MoSMPPSysType.ValueString(),
		AppID:                 data.ApplicationID.ValueString(),
		VoiceCallbackType:     data.VoiceCallbackType.ValueString(),
		VoiceCallbackValue:    data.VoiceCallbackValue.ValueString(),
		VoiceStatusCallback:   data.VoiceStatusCallback.ValueString(),
		MessagesCallbackType:  data.MessagesCallbackType.ValueString(),
		MessagesCallbackValue: data.MessagesCallbackValue.ValueString(),
	}
}

func (r *NumberResource) updateModelFromNumber(data *NumberResourceModel, number *client.Number) {
	data.Country = types.StringValue(number.Country)
	data.MSISDN = types.StringValue(number.MSISDN)
	data.ID = types.StringValue(fmt.Sprintf("%s:%s", number.Country, number.MSISDN))

	if number.MoHTTPURL != "" {
		data.MoHTTPURL = types.StringValue(number.MoHTTPURL)
	}
	if number.AppID != "" {
		data.ApplicationID = types.StringValue(number.AppID)
	}
	if number.VoiceCallbackType != "" {
		data.VoiceCallbackType = types.StringValue(number.VoiceCallbackType)
	}
	if number.VoiceCallbackValue != "" {
		data.VoiceCallbackValue = types.StringValue(number.VoiceCallbackValue)
	}
	if number.MessagesCallbackType != "" {
		data.MessagesCallbackType = types.StringValue(number.MessagesCallbackType)
	}
	if number.MessagesCallbackValue != "" {
		data.MessagesCallbackValue = types.StringValue(number.MessagesCallbackValue)
	}
	if number.Type != "" {
		data.Type = types.StringValue(number.Type)
	}
	if len(number.Features) > 0 {
		features := make([]types.String, len(number.Features))
		for i, f := range number.Features {
			features[i] = types.StringValue(f)
		}
		data.Features, _ = types.ListValueFrom(context.Background(), types.StringType, number.Features)
	}
}
