// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keelco/terraform-provider-vonage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &SubaccountResource{}
var _ resource.ResourceWithImportState = &SubaccountResource{}

func NewSubaccountResource() resource.Resource {
	return &SubaccountResource{}
}

// SubaccountResource defines the resource implementation.
type SubaccountResource struct {
	client *client.Client
}

// SubaccountResourceModel describes the resource data model.
type SubaccountResourceModel struct {
	APIKey                   types.String  `tfsdk:"api_key"`
	Name                     types.String  `tfsdk:"name"`
	Secret                   types.String  `tfsdk:"secret"`
	PrimaryAccountAPIKey     types.String  `tfsdk:"primary_account_api_key"`
	UsePrimaryAccountBalance types.Bool    `tfsdk:"use_primary_account_balance"`
	Suspended                types.Bool    `tfsdk:"suspended"`
	CreatedAt                types.String  `tfsdk:"created_at"`
	Balance                  types.Float64 `tfsdk:"balance"`
}

func (r *SubaccountResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subaccount"
}

func (r *SubaccountResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Manages a Vonage subaccount.

Subaccounts allow you to create separate accounts under your primary account for different business units, customers, or use cases. Each subaccount has its own API key and can have its own balance or share the primary account's balance.

~> **Note:** Subaccounts cannot be deleted, only suspended. When this resource is destroyed, the subaccount will be suspended.

~> **Note:** Access to the Subaccounts API requires special permissions. Contact your Vonage account manager to enable this feature.

## Example Usage

` + "```hcl" + `
resource "vonage_subaccount" "customer" {
  name                       = "customer-123"
  use_primary_account_balance = true
}

# Output the new subaccount's credentials
output "customer_api_key" {
  value = vonage_subaccount.customer.api_key
}

output "customer_secret" {
  value     = vonage_subaccount.customer.secret
  sensitive = true
}
` + "```",

		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "The API key of the subaccount.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the subaccount.",
				Required:            true,
			},
			"secret": schema.StringAttribute{
				MarkdownDescription: "The API secret of the subaccount. Only returned on creation.",
				Computed:            true,
				Sensitive:           true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"primary_account_api_key": schema.StringAttribute{
				MarkdownDescription: "The API key of the primary account.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"use_primary_account_balance": schema.BoolAttribute{
				MarkdownDescription: "Whether to use the primary account's balance.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"suspended": schema.BoolAttribute{
				MarkdownDescription: "Whether the subaccount is suspended.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "The date and time the subaccount was created.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"balance": schema.Float64Attribute{
				MarkdownDescription: "The current balance of the subaccount.",
				Computed:            true,
			},
		},
	}
}

func (r *SubaccountResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *SubaccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SubaccountResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating subaccount", map[string]any{
		"name": data.Name.ValueString(),
	})

	createReq := &client.CreateSubaccountRequest{
		Name:                     data.Name.ValueString(),
		UsePrimaryAccountBalance: data.UsePrimaryAccountBalance.ValueBool(),
	}

	if !data.Secret.IsNull() && data.Secret.ValueString() != "" {
		createReq.Secret = data.Secret.ValueString()
	}

	result, err := r.client.CreateSubaccount(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create subaccount, got error: %s", err))
		return
	}

	r.updateModelFromSubaccount(&data, result)

	tflog.Trace(ctx, "Created subaccount", map[string]any{
		"api_key": result.APIKey,
		"name":    result.Name,
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SubaccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SubaccountResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := data.APIKey.ValueString()

	tflog.Debug(ctx, "Reading subaccount", map[string]any{
		"api_key": apiKey,
	})

	result, err := r.client.GetSubaccount(ctx, apiKey)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read subaccount, got error: %s", err))
		return
	}

	// Preserve secret from state (not returned by API after creation)
	secret := data.Secret
	r.updateModelFromSubaccount(&data, result)
	data.Secret = secret

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SubaccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data SubaccountResourceModel
	var state SubaccountResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := state.APIKey.ValueString()

	tflog.Debug(ctx, "Updating subaccount", map[string]any{
		"api_key": apiKey,
	})

	updateReq := &client.UpdateSubaccountRequest{}

	if !data.Name.Equal(state.Name) {
		updateReq.Name = data.Name.ValueString()
	}

	if !data.UsePrimaryAccountBalance.Equal(state.UsePrimaryAccountBalance) {
		usePrimary := data.UsePrimaryAccountBalance.ValueBool()
		updateReq.UsePrimaryAccountBalance = &usePrimary
	}

	if !data.Suspended.Equal(state.Suspended) {
		suspended := data.Suspended.ValueBool()
		updateReq.Suspended = &suspended
	}

	result, err := r.client.UpdateSubaccount(ctx, apiKey, updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update subaccount, got error: %s", err))
		return
	}

	// Preserve secret from state
	secret := state.Secret
	r.updateModelFromSubaccount(&data, result)
	data.Secret = secret

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SubaccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data SubaccountResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := data.APIKey.ValueString()

	tflog.Debug(ctx, "Suspending subaccount (cannot be deleted)", map[string]any{
		"api_key": apiKey,
	})

	// Subaccounts cannot be deleted, only suspended
	suspended := true
	_, err := r.client.UpdateSubaccount(ctx, apiKey, &client.UpdateSubaccountRequest{
		Suspended: &suspended,
	})
	if err != nil {
		if !client.IsNotFoundError(err) {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to suspend subaccount, got error: %s", err))
			return
		}
	}
}

func (r *SubaccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("api_key"), req, resp)
}

func (r *SubaccountResource) updateModelFromSubaccount(data *SubaccountResourceModel, subaccount *client.Subaccount) {
	data.APIKey = types.StringValue(subaccount.APIKey)
	data.Name = types.StringValue(subaccount.Name)
	data.PrimaryAccountAPIKey = types.StringValue(subaccount.PrimaryAccountAPIKey)
	data.UsePrimaryAccountBalance = types.BoolValue(subaccount.UsePrimaryAccountBalance)
	data.Suspended = types.BoolValue(subaccount.Suspended)

	if subaccount.CreatedAt != "" {
		data.CreatedAt = types.StringValue(subaccount.CreatedAt)
	}

	if subaccount.Secret != "" {
		data.Secret = types.StringValue(subaccount.Secret)
	}

	if subaccount.Balance != nil {
		data.Balance = types.Float64Value(subaccount.Balance.Value)
	}
}
