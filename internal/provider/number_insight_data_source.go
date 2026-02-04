// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keelco/terraform-provider-vonage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &NumberInsightDataSource{}

func NewNumberInsightDataSource() datasource.DataSource {
	return &NumberInsightDataSource{}
}

// NumberInsightDataSource defines the data source implementation.
type NumberInsightDataSource struct {
	client *client.Client
}

// NumberInsightDataSourceModel describes the data source data model.
type NumberInsightDataSourceModel struct {
	ID                        types.String           `tfsdk:"id"`
	Number                    types.String           `tfsdk:"number"`
	Country                   types.String           `tfsdk:"country"`
	Level                     types.String           `tfsdk:"level"`
	Cnam                      types.Bool             `tfsdk:"cnam"`
	IP                        types.String           `tfsdk:"ip"`
	InternationalFormatNumber types.String           `tfsdk:"international_format_number"`
	NationalFormatNumber      types.String           `tfsdk:"national_format_number"`
	CountryCode               types.String           `tfsdk:"country_code"`
	CountryCodeISO3           types.String           `tfsdk:"country_code_iso3"`
	CountryName               types.String           `tfsdk:"country_name"`
	CountryPrefix             types.String           `tfsdk:"country_prefix"`
	CurrentCarrier            *CarrierModel          `tfsdk:"current_carrier"`
	OriginalCarrier           *CarrierModel          `tfsdk:"original_carrier"`
	Ported                    types.String           `tfsdk:"ported"`
	CallerName                types.String           `tfsdk:"caller_name"`
	CallerType                types.String           `tfsdk:"caller_type"`
	ValidNumber               types.String           `tfsdk:"valid_number"`
	Reachable                 types.String           `tfsdk:"reachable"`
	Roaming                   *RoamingModel          `tfsdk:"roaming"`
}

// CarrierModel describes carrier information.
type CarrierModel struct {
	NetworkCode types.String `tfsdk:"network_code"`
	Name        types.String `tfsdk:"name"`
	Country     types.String `tfsdk:"country"`
	NetworkType types.String `tfsdk:"network_type"`
}

// RoamingModel describes roaming information.
type RoamingModel struct {
	Status             types.String `tfsdk:"status"`
	RoamingCountryCode types.String `tfsdk:"roaming_country_code"`
	RoamingNetworkCode types.String `tfsdk:"roaming_network_code"`
	RoamingNetworkName types.String `tfsdk:"roaming_network_name"`
}

func (d *NumberInsightDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_number_insight"
}

func (d *NumberInsightDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Performs a Number Insight lookup to retrieve information about a phone number.

~> **Note:** Number Insight lookups incur charges. The cost varies by level (basic is free, standard and advanced are charged per lookup).

## Levels

- **basic**: Free. Returns number format, country, and carrier information.
- **standard**: Returns additional carrier and porting information.
- **advanced**: Returns all available information including reachability and roaming status.

## Example Usage

` + "```hcl" + `
# Basic lookup (free)
data "vonage_number_insight" "basic" {
  number = "14155550100"
  level  = "basic"
}

# Standard lookup with CNAM
data "vonage_number_insight" "standard" {
  number  = "14155550100"
  level   = "standard"
  cnam    = true
}

# Advanced lookup
data "vonage_number_insight" "advanced" {
  number = "14155550100"
  level  = "advanced"
}

output "carrier" {
  value = data.vonage_number_insight.basic.current_carrier.name
}
` + "```",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Placeholder identifier.",
				Computed:            true,
			},
			"number": schema.StringAttribute{
				MarkdownDescription: "The phone number to look up in E.164 format (without the leading +).",
				Required:            true,
			},
			"country": schema.StringAttribute{
				MarkdownDescription: "The two-letter country code to help with number parsing.",
				Optional:            true,
			},
			"level": schema.StringAttribute{
				MarkdownDescription: "The level of insight to retrieve: 'basic', 'standard', or 'advanced'.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("basic", "standard", "advanced"),
				},
			},
			"cnam": schema.BoolAttribute{
				MarkdownDescription: "Whether to include CNAM (Caller Name) information (standard and advanced only).",
				Optional:            true,
			},
			"ip": schema.StringAttribute{
				MarkdownDescription: "An IP address to check against the number location (advanced only).",
				Optional:            true,
			},
			"international_format_number": schema.StringAttribute{
				MarkdownDescription: "The number in international format.",
				Computed:            true,
			},
			"national_format_number": schema.StringAttribute{
				MarkdownDescription: "The number in national format.",
				Computed:            true,
			},
			"country_code": schema.StringAttribute{
				MarkdownDescription: "The two-letter country code.",
				Computed:            true,
			},
			"country_code_iso3": schema.StringAttribute{
				MarkdownDescription: "The three-letter country code (ISO 3166-1 alpha-3).",
				Computed:            true,
			},
			"country_name": schema.StringAttribute{
				MarkdownDescription: "The country name.",
				Computed:            true,
			},
			"country_prefix": schema.StringAttribute{
				MarkdownDescription: "The country dialing prefix.",
				Computed:            true,
			},
			"ported": schema.StringAttribute{
				MarkdownDescription: "Whether the number has been ported.",
				Computed:            true,
			},
			"caller_name": schema.StringAttribute{
				MarkdownDescription: "The caller name (CNAM).",
				Computed:            true,
			},
			"caller_type": schema.StringAttribute{
				MarkdownDescription: "The type of caller (business, consumer, etc.).",
				Computed:            true,
			},
			"valid_number": schema.StringAttribute{
				MarkdownDescription: "Whether the number is valid.",
				Computed:            true,
			},
			"reachable": schema.StringAttribute{
				MarkdownDescription: "Whether the number is reachable.",
				Computed:            true,
			},
		},

		Blocks: map[string]schema.Block{
			"current_carrier": schema.SingleNestedBlock{
				MarkdownDescription: "The current carrier information.",
				Attributes: map[string]schema.Attribute{
					"network_code": schema.StringAttribute{
						MarkdownDescription: "The carrier network code.",
						Computed:            true,
					},
					"name": schema.StringAttribute{
						MarkdownDescription: "The carrier name.",
						Computed:            true,
					},
					"country": schema.StringAttribute{
						MarkdownDescription: "The carrier country.",
						Computed:            true,
					},
					"network_type": schema.StringAttribute{
						MarkdownDescription: "The network type (mobile, landline, etc.).",
						Computed:            true,
					},
				},
			},
			"original_carrier": schema.SingleNestedBlock{
				MarkdownDescription: "The original carrier information (before porting).",
				Attributes: map[string]schema.Attribute{
					"network_code": schema.StringAttribute{
						MarkdownDescription: "The carrier network code.",
						Computed:            true,
					},
					"name": schema.StringAttribute{
						MarkdownDescription: "The carrier name.",
						Computed:            true,
					},
					"country": schema.StringAttribute{
						MarkdownDescription: "The carrier country.",
						Computed:            true,
					},
					"network_type": schema.StringAttribute{
						MarkdownDescription: "The network type (mobile, landline, etc.).",
						Computed:            true,
					},
				},
			},
			"roaming": schema.SingleNestedBlock{
				MarkdownDescription: "Roaming information (advanced only).",
				Attributes: map[string]schema.Attribute{
					"status": schema.StringAttribute{
						MarkdownDescription: "The roaming status.",
						Computed:            true,
					},
					"roaming_country_code": schema.StringAttribute{
						MarkdownDescription: "The roaming country code.",
						Computed:            true,
					},
					"roaming_network_code": schema.StringAttribute{
						MarkdownDescription: "The roaming network code.",
						Computed:            true,
					},
					"roaming_network_name": schema.StringAttribute{
						MarkdownDescription: "The roaming network name.",
						Computed:            true,
					},
				},
			},
		},
	}
}

func (d *NumberInsightDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *NumberInsightDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data NumberInsightDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	number := data.Number.ValueString()
	country := data.Country.ValueString()
	level := data.Level.ValueString()
	if level == "" {
		level = "basic"
	}

	tflog.Debug(ctx, "Performing number insight lookup", map[string]any{
		"number": number,
		"level":  level,
	})

	data.ID = types.StringValue(fmt.Sprintf("insight-%s", number))

	switch level {
	case "basic":
		result, err := d.client.GetNumberInsightBasic(ctx, number, country)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to perform number insight lookup, got error: %s", err))
			return
		}
		d.updateFromBasic(&data, result)

	case "standard":
		cnam := data.Cnam.ValueBool()
		result, err := d.client.GetNumberInsightStandard(ctx, number, country, cnam)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to perform number insight lookup, got error: %s", err))
			return
		}
		d.updateFromStandard(&data, result)

	case "advanced":
		cnam := data.Cnam.ValueBool()
		ip := data.IP.ValueString()
		result, err := d.client.GetNumberInsightAdvanced(ctx, number, country, cnam, ip)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to perform number insight lookup, got error: %s", err))
			return
		}
		d.updateFromAdvanced(&data, result)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *NumberInsightDataSource) updateFromBasic(data *NumberInsightDataSourceModel, result *client.NumberInsightBasicResponse) {
	data.InternationalFormatNumber = types.StringValue(result.InternationalFormatNumber)
	data.NationalFormatNumber = types.StringValue(result.NationalFormatNumber)
	data.CountryCode = types.StringValue(result.CountryCode)
	data.CountryCodeISO3 = types.StringValue(result.CountryCodeISO3)
	data.CountryName = types.StringValue(result.CountryName)
	data.CountryPrefix = types.StringValue(result.CountryPrefix)
}

func (d *NumberInsightDataSource) updateFromStandard(data *NumberInsightDataSourceModel, result *client.NumberInsightStandardResponse) {
	d.updateFromBasic(data, &result.NumberInsightBasicResponse)

	if result.CurrentCarrier != nil {
		data.CurrentCarrier = &CarrierModel{
			NetworkCode: types.StringValue(result.CurrentCarrier.NetworkCode),
			Name:        types.StringValue(result.CurrentCarrier.Name),
			Country:     types.StringValue(result.CurrentCarrier.Country),
			NetworkType: types.StringValue(result.CurrentCarrier.NetworkType),
		}
	}

	if result.OriginalCarrier != nil {
		data.OriginalCarrier = &CarrierModel{
			NetworkCode: types.StringValue(result.OriginalCarrier.NetworkCode),
			Name:        types.StringValue(result.OriginalCarrier.Name),
			Country:     types.StringValue(result.OriginalCarrier.Country),
			NetworkType: types.StringValue(result.OriginalCarrier.NetworkType),
		}
	}

	if result.Ported != "" {
		data.Ported = types.StringValue(result.Ported)
	}
	if result.CallerName != "" {
		data.CallerName = types.StringValue(result.CallerName)
	}
	if result.CallerType != "" {
		data.CallerType = types.StringValue(result.CallerType)
	}
}

func (d *NumberInsightDataSource) updateFromAdvanced(data *NumberInsightDataSourceModel, result *client.NumberInsightAdvancedResponse) {
	d.updateFromStandard(data, &result.NumberInsightStandardResponse)

	if result.ValidNumber != "" {
		data.ValidNumber = types.StringValue(result.ValidNumber)
	}
	if result.Reachable != "" {
		data.Reachable = types.StringValue(result.Reachable)
	}

	if result.Roaming != nil {
		data.Roaming = &RoamingModel{
			Status: types.StringValue(result.Roaming.Status),
		}
		if result.Roaming.RoamingCountryCode != "" {
			data.Roaming.RoamingCountryCode = types.StringValue(result.Roaming.RoamingCountryCode)
		}
		if result.Roaming.RoamingNetworkCode != "" {
			data.Roaming.RoamingNetworkCode = types.StringValue(result.Roaming.RoamingNetworkCode)
		}
		if result.Roaming.RoamingNetworkName != "" {
			data.Roaming.RoamingNetworkName = types.StringValue(result.Roaming.RoamingNetworkName)
		}
	}
}
