// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keelco/terraform-provider-vonage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &NumbersDataSource{}

func NewNumbersDataSource() datasource.DataSource {
	return &NumbersDataSource{}
}

// NumbersDataSource defines the data source implementation.
type NumbersDataSource struct {
	client *client.Client
}

// NumbersDataSourceModel describes the data source data model.
type NumbersDataSourceModel struct {
	ID             types.String          `tfsdk:"id"`
	HasApplication types.Bool            `tfsdk:"has_application"`
	ApplicationID  types.String          `tfsdk:"application_id"`
	Pattern        types.String          `tfsdk:"pattern"`
	Numbers        []NumberDataModel     `tfsdk:"numbers"`
}

// NumberDataModel describes an individual number.
type NumberDataModel struct {
	Country  types.String `tfsdk:"country"`
	MSISDN   types.String `tfsdk:"msisdn"`
	Type     types.String `tfsdk:"type"`
	Features types.List   `tfsdk:"features"`
	AppID    types.String `tfsdk:"app_id"`
}

func (d *NumbersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_numbers"
}

func (d *NumbersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Retrieves a list of phone numbers owned by your Vonage account.

## Example Usage

` + "```hcl" + `
# List all numbers
data "vonage_numbers" "all" {}

# List numbers without an application
data "vonage_numbers" "unassigned" {
  has_application = false
}

# List numbers for a specific application
data "vonage_numbers" "app_numbers" {
  application_id = vonage_application.example.id
}

# List numbers matching a pattern
data "vonage_numbers" "us_numbers" {
  pattern = "1415*"
}
` + "```",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Placeholder identifier.",
				Computed:            true,
			},
			"has_application": schema.BoolAttribute{
				MarkdownDescription: "Filter by whether the number has an application linked.",
				Optional:            true,
			},
			"application_id": schema.StringAttribute{
				MarkdownDescription: "Filter by application ID.",
				Optional:            true,
			},
			"pattern": schema.StringAttribute{
				MarkdownDescription: "Filter by number pattern (e.g., '1415*').",
				Optional:            true,
			},
			"numbers": schema.ListNestedAttribute{
				MarkdownDescription: "The list of numbers.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"country": schema.StringAttribute{
							MarkdownDescription: "The two-letter country code.",
							Computed:            true,
						},
						"msisdn": schema.StringAttribute{
							MarkdownDescription: "The phone number in E.164 format.",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "The type of number.",
							Computed:            true,
						},
						"features": schema.ListAttribute{
							MarkdownDescription: "The features supported by this number.",
							Computed:            true,
							ElementType:         types.StringType,
						},
						"app_id": schema.StringAttribute{
							MarkdownDescription: "The linked application ID.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *NumbersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *NumbersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data NumbersDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading numbers data source")

	var hasApplication *bool
	if !data.HasApplication.IsNull() {
		hasApp := data.HasApplication.ValueBool()
		hasApplication = &hasApp
	}

	result, err := d.client.ListNumbers(ctx, hasApplication, data.ApplicationID.ValueString(), data.Pattern.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list numbers, got error: %s", err))
		return
	}

	data.ID = types.StringValue("numbers")
	data.Numbers = make([]NumberDataModel, len(result.Numbers))

	for i, num := range result.Numbers {
		features, _ := types.ListValueFrom(ctx, types.StringType, num.Features)
		data.Numbers[i] = NumberDataModel{
			Country:  types.StringValue(num.Country),
			MSISDN:   types.StringValue(num.MSISDN),
			Type:     types.StringValue(num.Type),
			Features: features,
		}
		if num.AppID != "" {
			data.Numbers[i].AppID = types.StringValue(num.AppID)
		} else {
			data.Numbers[i].AppID = types.StringNull()
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
