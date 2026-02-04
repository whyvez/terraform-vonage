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
var _ datasource.DataSource = &ReportDataSource{}

func NewReportDataSource() datasource.DataSource {
	return &ReportDataSource{}
}

// ReportDataSource defines the data source implementation.
type ReportDataSource struct {
	client *client.Client
}

// ReportDataSourceModel describes the data source data model.
type ReportDataSourceModel struct {
	ID            types.String        `tfsdk:"id"`
	Product       types.String        `tfsdk:"product"`
	AccountID     types.String        `tfsdk:"account_id"`
	Direction     types.String        `tfsdk:"direction"`
	DateStart     types.String        `tfsdk:"date_start"`
	DateEnd       types.String        `tfsdk:"date_end"`
	Status        types.String        `tfsdk:"status"`
	RequestStatus types.String        `tfsdk:"request_status"`
	ItemsCount    types.Int64         `tfsdk:"items_count"`
	Records       []ReportRecordModel `tfsdk:"records"`
}

// ReportRecordModel represents a single record in a report.
type ReportRecordModel struct {
	AccountID     types.String `tfsdk:"account_id"`
	MessageID     types.String `tfsdk:"message_id"`
	ClientRef     types.String `tfsdk:"client_ref"`
	Direction     types.String `tfsdk:"direction"`
	From          types.String `tfsdk:"from"`
	To            types.String `tfsdk:"to"`
	Network       types.String `tfsdk:"network"`
	NetworkName   types.String `tfsdk:"network_name"`
	Country       types.String `tfsdk:"country"`
	CountryName   types.String `tfsdk:"country_name"`
	DateReceived  types.String `tfsdk:"date_received"`
	DateFinalized types.String `tfsdk:"date_finalized"`
	Latency       types.Int64  `tfsdk:"latency"`
	Status        types.String `tfsdk:"status"`
	ErrorCode     types.String `tfsdk:"error_code"`
	TotalPrice    types.String `tfsdk:"total_price"`
	Currency      types.String `tfsdk:"currency"`
	MessageBody   types.String `tfsdk:"message_body"`
}

func (d *ReportDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_report"
}

func (d *ReportDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Retrieves a synchronous SMS report from the Vonage Reports API.

This data source queries the Vonage Reports API to retrieve SMS transaction records.

~> **Note:** Synchronous reports are limited to 1000 records and do not support subaccount inclusion.

## Example Usage

` + "```hcl" + `
# Get outbound SMS report for a specific date range
data "vonage_report" "sms_outbound" {
  product    = "SMS"
  date_start = "2024-01-01T00:00:00Z"
  date_end   = "2024-01-02T00:00:00Z"
  direction  = "outbound"
}

# Get inbound SMS report
data "vonage_report" "sms_inbound" {
  product    = "SMS"
  date_start = "2024-01-01T00:00:00Z"
  date_end   = "2024-01-02T00:00:00Z"
  direction  = "inbound"
}

output "total_records" {
  value = data.vonage_report.sms_outbound.items_count
}
` + "```",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The request ID of the report.",
				Computed:            true,
			},
			"product": schema.StringAttribute{
				MarkdownDescription: "The product to generate the report for. Currently only SMS is supported for synchronous reports.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("SMS"),
				},
			},
			"account_id": schema.StringAttribute{
				MarkdownDescription: "The account ID to generate the report for. Defaults to the API key if not specified.",
				Optional:            true,
				Computed:            true,
			},
			"direction": schema.StringAttribute{
				MarkdownDescription: "The direction of messages to include. Required. Valid values: inbound, outbound.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("inbound", "outbound"),
				},
			},
			"date_start": schema.StringAttribute{
				MarkdownDescription: "The start date for the report in ISO 8601 format (e.g., 2024-01-01T00:00:00Z).",
				Required:            true,
			},
			"date_end": schema.StringAttribute{
				MarkdownDescription: "The end date for the report in ISO 8601 format (e.g., 2024-01-02T00:00:00Z).",
				Required:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Filter by message/call status.",
				Optional:            true,
			},
			"request_status": schema.StringAttribute{
				MarkdownDescription: "The status of the report request.",
				Computed:            true,
			},
			"items_count": schema.Int64Attribute{
				MarkdownDescription: "The total number of records returned.",
				Computed:            true,
			},
			"records": schema.ListNestedAttribute{
				MarkdownDescription: "The list of records in the report.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"account_id": schema.StringAttribute{
							MarkdownDescription: "The account ID that sent/received the message or call.",
							Computed:            true,
						},
						"message_id": schema.StringAttribute{
							MarkdownDescription: "The unique message or call ID.",
							Computed:            true,
						},
						"client_ref": schema.StringAttribute{
							MarkdownDescription: "The client reference if provided.",
							Computed:            true,
						},
						"direction": schema.StringAttribute{
							MarkdownDescription: "The direction of the message or call.",
							Computed:            true,
						},
						"from": schema.StringAttribute{
							MarkdownDescription: "The sender of the message or call.",
							Computed:            true,
						},
						"to": schema.StringAttribute{
							MarkdownDescription: "The recipient of the message or call.",
							Computed:            true,
						},
						"network": schema.StringAttribute{
							MarkdownDescription: "The network code.",
							Computed:            true,
						},
						"network_name": schema.StringAttribute{
							MarkdownDescription: "The network name.",
							Computed:            true,
						},
						"country": schema.StringAttribute{
							MarkdownDescription: "The country code.",
							Computed:            true,
						},
						"country_name": schema.StringAttribute{
							MarkdownDescription: "The country name.",
							Computed:            true,
						},
						"date_received": schema.StringAttribute{
							MarkdownDescription: "The date the message or call was received.",
							Computed:            true,
						},
						"date_finalized": schema.StringAttribute{
							MarkdownDescription: "The date the message or call was finalized.",
							Computed:            true,
						},
						"latency": schema.Int64Attribute{
							MarkdownDescription: "The latency in milliseconds.",
							Computed:            true,
						},
						"status": schema.StringAttribute{
							MarkdownDescription: "The status of the message or call.",
							Computed:            true,
						},
						"error_code": schema.StringAttribute{
							MarkdownDescription: "The error code if applicable.",
							Computed:            true,
						},
						"total_price": schema.StringAttribute{
							MarkdownDescription: "The total price charged.",
							Computed:            true,
						},
						"currency": schema.StringAttribute{
							MarkdownDescription: "The currency of the price.",
							Computed:            true,
						},
						"message_body": schema.StringAttribute{
							MarkdownDescription: "The message body (if include_message is true).",
							Computed:            true,
							Sensitive:           true,
						},
					},
				},
			},
		},
	}
}

func (d *ReportDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ReportDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ReportDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Fetching report", map[string]any{
		"product":    data.Product.ValueString(),
		"date_start": data.DateStart.ValueString(),
		"date_end":   data.DateEnd.ValueString(),
		"direction":  data.Direction.ValueString(),
	})

	reportReq := &client.ReportRequest{
		Product:   client.ReportProduct(data.Product.ValueString()),
		AccountID: data.AccountID.ValueString(),
		Direction: client.ReportDirection(data.Direction.ValueString()),
		DateStart: data.DateStart.ValueString(),
		DateEnd:   data.DateEnd.ValueString(),
		Status:    data.Status.ValueString(),
	}

	result, err := d.client.GetSyncReport(ctx, reportReq)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to fetch report, got error: %s", err))
		return
	}

	// Update model with response
	data.ID = types.StringValue(result.RequestID)
	data.RequestStatus = types.StringValue(result.RequestStatus)
	data.AccountID = types.StringValue(result.AccountID)
	data.ItemsCount = types.Int64Value(int64(result.ItemsCount))

	// Convert records
	records := make([]ReportRecordModel, len(result.Records))
	for i, record := range result.Records {
		records[i] = ReportRecordModel{
			AccountID:     types.StringValue(record.AccountID),
			MessageID:     types.StringValue(record.MessageID),
			ClientRef:     types.StringValue(record.ClientRef),
			Direction:     types.StringValue(record.Direction),
			From:          types.StringValue(record.From),
			To:            types.StringValue(record.To),
			Network:       types.StringValue(record.Network),
			NetworkName:   types.StringValue(record.NetworkName),
			Country:       types.StringValue(record.Country),
			CountryName:   types.StringValue(record.CountryName),
			DateReceived:  types.StringValue(record.DateReceived),
			DateFinalized: types.StringValue(record.DateFinalized),
			Latency:       types.Int64Value(int64(record.Latency)),
			Status:        types.StringValue(record.Status),
			ErrorCode:     types.StringValue(record.ErrorCode),
			TotalPrice:    types.StringValue(record.TotalPrice),
			Currency:      types.StringValue(record.Currency),
			MessageBody:   types.StringValue(record.MessageBody),
		}
	}
	data.Records = records

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
