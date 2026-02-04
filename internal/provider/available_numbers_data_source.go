// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keelco/terraform-provider-vonage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &AvailableNumbersDataSource{}

func NewAvailableNumbersDataSource() datasource.DataSource {
	return &AvailableNumbersDataSource{}
}

// AvailableNumbersDataSource defines the data source implementation.
type AvailableNumbersDataSource struct {
	client *client.Client
}

// AvailableNumbersDataSourceModel describes the data source data model.
type AvailableNumbersDataSourceModel struct {
	ID            types.String               `tfsdk:"id"`
	Country       types.String               `tfsdk:"country"`
	Type          types.String               `tfsdk:"type"`
	Pattern       types.String               `tfsdk:"pattern"`
	SearchPattern types.Int64                `tfsdk:"search_pattern"`
	Features      types.List                 `tfsdk:"features"`
	Size          types.Int64                `tfsdk:"size"`
	Numbers       []AvailableNumberDataModel `tfsdk:"numbers"`
}

// AvailableNumberDataModel describes an available number.
type AvailableNumberDataModel struct {
	Country  types.String `tfsdk:"country"`
	MSISDN   types.String `tfsdk:"msisdn"`
	Type     types.String `tfsdk:"type"`
	Cost     types.String `tfsdk:"cost"`
	Features types.List   `tfsdk:"features"`
}

func (d *AvailableNumbersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_available_numbers"
}

func (d *AvailableNumbersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Searches for available phone numbers to purchase.

## Example Usage

` + "```hcl" + `
# Search for US mobile numbers with SMS and Voice
data "vonage_available_numbers" "us_mobile" {
  country  = "US"
  type     = "mobile-lvn"
  features = ["SMS", "VOICE"]
  size     = 10
}

# Search for toll-free numbers
data "vonage_available_numbers" "toll_free" {
  country = "US"
  type    = "landline-toll-free"
  size    = 5
}

# Search for numbers with a specific pattern
data "vonage_available_numbers" "vanity" {
  country        = "US"
  pattern        = "1234"
  search_pattern = 1  # Contains
  size           = 5
}

# Use the first available number
resource "vonage_number" "main" {
  country = "US"
  msisdn  = data.vonage_available_numbers.us_mobile.numbers[0].msisdn
}
` + "```",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Placeholder identifier.",
				Computed:            true,
			},
			"country": schema.StringAttribute{
				MarkdownDescription: "The two-letter country code (ISO 3166-1 alpha-2).",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The type of number to search for: 'mobile-lvn', 'landline', or 'landline-toll-free'.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("mobile-lvn", "landline", "landline-toll-free"),
				},
			},
			"pattern": schema.StringAttribute{
				MarkdownDescription: "A number pattern to search for (e.g., '1234').",
				Optional:            true,
			},
			"search_pattern": schema.Int64Attribute{
				MarkdownDescription: "How to search for the pattern: 0 = starts with, 1 = contains (anywhere), 2 = ends with.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 2),
				},
			},
			"features": schema.ListAttribute{
				MarkdownDescription: "Filter by features: 'SMS', 'VOICE', 'MMS'.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"size": schema.Int64Attribute{
				MarkdownDescription: "The number of results to return (1-100). Default is 10.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"numbers": schema.ListNestedAttribute{
				MarkdownDescription: "The list of available numbers.",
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
						"cost": schema.StringAttribute{
							MarkdownDescription: "The monthly rental cost.",
							Computed:            true,
						},
						"features": schema.ListAttribute{
							MarkdownDescription: "The features supported by this number.",
							Computed:            true,
							ElementType:         types.StringType,
						},
					},
				},
			},
		},
	}
}

func (d *AvailableNumbersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *AvailableNumbersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data AvailableNumbersDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Searching for available numbers", map[string]any{
		"country": data.Country.ValueString(),
	})

	opts := client.SearchNumbersOptions{
		Type:    data.Type.ValueString(),
		Pattern: data.Pattern.ValueString(),
	}

	if !data.SearchPattern.IsNull() {
		opts.SearchPattern = int(data.SearchPattern.ValueInt64())
	}

	if !data.Size.IsNull() {
		opts.Size = int(data.Size.ValueInt64())
	} else {
		opts.Size = 10
	}

	// Convert features list to comma-separated string
	if !data.Features.IsNull() {
		var features []string
		resp.Diagnostics.Append(data.Features.ElementsAs(ctx, &features, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		opts.Features = strings.Join(features, ",")
	}

	result, err := d.client.SearchAvailableNumbers(ctx, data.Country.ValueString(), opts)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to search available numbers, got error: %s", err))
		return
	}

	data.ID = types.StringValue(fmt.Sprintf("available-%s", data.Country.ValueString()))
	data.Numbers = make([]AvailableNumberDataModel, len(result.Numbers))

	for i, num := range result.Numbers {
		features, _ := types.ListValueFrom(ctx, types.StringType, num.Features)
		data.Numbers[i] = AvailableNumberDataModel{
			Country:  types.StringValue(num.Country),
			MSISDN:   types.StringValue(num.MSISDN),
			Type:     types.StringValue(num.Type),
			Cost:     types.StringValue(num.Cost),
			Features: features,
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
