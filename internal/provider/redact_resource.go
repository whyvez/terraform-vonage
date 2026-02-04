// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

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
var _ resource.Resource = &RedactResource{}
var _ resource.ResourceWithImportState = &RedactResource{}

func NewRedactResource() resource.Resource {
	return &RedactResource{}
}

// RedactResource defines the resource implementation.
type RedactResource struct {
	client *client.Client
}

// RedactResourceModel describes the resource data model.
type RedactResourceModel struct {
	ID        types.String `tfsdk:"id"`
	TransactionID types.String `tfsdk:"transaction_id"`
	Product   types.String `tfsdk:"product"`
	Type      types.String `tfsdk:"type"`
	Redacted  types.Bool   `tfsdk:"redacted"`
}

func (r *RedactResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_redact"
}

func (r *RedactResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Redacts personally identifiable information (PII) from a Vonage transaction record.

~> **Warning:** This operation is **irreversible**. Once a transaction is redacted, the PII cannot be recovered.

The Redact API allows you to remove phone numbers and message bodies from transaction records to comply
with data protection regulations like GDPR.

## Supported Products

- **sms**: SMS message records
- **voice**: Voice call records
- **number-insight**: Number Insight records
- **verify**: Verify API records
- **verify-sdk**: Verify SDK records
- **messages**: Messages API records
- **workflows**: Workflows API records

## Example Usage

` + "```hcl" + `
# Redact an outbound SMS message
resource "vonage_redact" "sms_message" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "sms"
  type           = "outbound"
}

# Redact a voice call
resource "vonage_redact" "voice_call" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "voice"
  type           = "outbound"
}

# Redact a Verify transaction (type not required)
resource "vonage_redact" "verify_request" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "verify"
}
` + "```",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier for this redaction record (combination of product and transaction_id).",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"transaction_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the transaction to redact. This is the message-id for SMS, call-uuid for Voice, request-id for Verify, etc.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"product": schema.StringAttribute{
				MarkdownDescription: "The product the transaction belongs to. Valid values: sms, voice, number-insight, verify, verify-sdk, messages, workflows.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("sms", "voice", "number-insight", "verify", "verify-sdk", "messages", "workflows"),
				},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The type of transaction (required for sms, voice, and messages products). Valid values: inbound, outbound.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("inbound", "outbound"),
				},
			},
			"redacted": schema.BoolAttribute{
				MarkdownDescription: "Whether the transaction has been successfully redacted.",
				Computed:            true,
			},
		},
	}
}

func (r *RedactResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *RedactResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data RedactResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	product := client.RedactProduct(data.Product.ValueString())
	transactionID := data.TransactionID.ValueString()

	// Validate that type is provided for products that require it
	requiresType := product == client.RedactProductSMS ||
		product == client.RedactProductVoice ||
		product == client.RedactProductMessages
	if requiresType && data.Type.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("type"),
			"Missing Required Attribute",
			fmt.Sprintf("The 'type' attribute is required for the '%s' product. Please specify 'inbound' or 'outbound'.", product),
		)
		return
	}

	tflog.Debug(ctx, "Redacting transaction", map[string]any{
		"product":        product,
		"transaction_id": transactionID,
	})

	redactReq := &client.RedactRequest{
		ID:      transactionID,
		Product: product,
	}

	if !data.Type.IsNull() {
		redactReq.Type = client.RedactType(data.Type.ValueString())
	}

	err := r.client.RedactTransaction(ctx, redactReq)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to redact transaction, got error: %s", err))
		return
	}

	// Set computed values
	data.ID = types.StringValue(fmt.Sprintf("%s/%s", product, transactionID))
	data.Redacted = types.BoolValue(true)

	tflog.Info(ctx, "Redacted transaction", map[string]any{
		"product":        product,
		"transaction_id": transactionID,
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RedactResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data RedactResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Redaction is a one-way operation - there's no API to check if a transaction
	// has been redacted. We simply maintain the state as-is.
	// If the resource exists in state, it means it was successfully redacted.

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RedactResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Redaction cannot be updated - all attributes require replacement
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"Redaction records cannot be updated. Any changes require destroying and recreating the resource.",
	)
}

func (r *RedactResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data RedactResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Redaction is permanent and cannot be undone. On delete, we simply
	// remove the resource from state. The transaction remains redacted.
	tflog.Info(ctx, "Removing redact resource from state (redaction is permanent)", map[string]any{
		"id": data.ID.ValueString(),
	})
}

func (r *RedactResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: product/transaction_id
	// Example: sms/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
