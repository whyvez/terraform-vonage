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
var _ datasource.DataSource = &ApplicationDataSource{}

func NewApplicationDataSource() datasource.DataSource {
	return &ApplicationDataSource{}
}

// ApplicationDataSource defines the data source implementation.
type ApplicationDataSource struct {
	client *client.Client
}

// ApplicationDataSourceModel describes the data source data model.
type ApplicationDataSourceModel struct {
	ID           types.String                       `tfsdk:"id"`
	Name         types.String                       `tfsdk:"name"`
	Capabilities *ApplicationCapabilitiesModel      `tfsdk:"capabilities"`
	Keys         *ApplicationKeysDataSourceModel    `tfsdk:"keys"`
}

// ApplicationKeysDataSourceModel describes the keys block for data source
type ApplicationKeysDataSourceModel struct {
	PublicKey types.String `tfsdk:"public_key"`
}

func (d *ApplicationDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application"
}

func (d *ApplicationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves information about an existing Vonage application.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the application (UUID).",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the application.",
				Computed:            true,
			},
		},

		Blocks: map[string]schema.Block{
			"capabilities": schema.SingleNestedBlock{
				MarkdownDescription: "The capabilities enabled for this application.",
				Blocks: map[string]schema.Block{
					"voice": schema.SingleNestedBlock{
						MarkdownDescription: "Voice capability configuration.",
						Attributes: map[string]schema.Attribute{
							"signed_callbacks": schema.BoolAttribute{
								MarkdownDescription: "Whether to sign callback requests.",
								Computed:            true,
							},
							"conversations_ttl": schema.Int64Attribute{
								MarkdownDescription: "The TTL for conversations in seconds.",
								Computed:            true,
							},
							"region": schema.StringAttribute{
								MarkdownDescription: "The region for voice processing.",
								Computed:            true,
							},
						},
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for voice events.",
								Blocks: map[string]schema.Block{
									"answer_url":          webhookDataSourceBlock(),
									"fallback_answer_url": webhookDataSourceBlock(),
									"event_url":           webhookDataSourceBlock(),
								},
							},
						},
					},
					"messages": schema.SingleNestedBlock{
						MarkdownDescription: "Messages capability configuration.",
						Attributes: map[string]schema.Attribute{
							"authenticate_inbound_media": schema.BoolAttribute{
								MarkdownDescription: "Whether to authenticate inbound media.",
								Computed:            true,
							},
						},
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for messages events.",
								Blocks: map[string]schema.Block{
									"inbound_url": webhookDataSourceBlock(),
									"status_url":  webhookDataSourceBlock(),
								},
							},
						},
					},
					"rtc": schema.SingleNestedBlock{
						MarkdownDescription: "RTC capability configuration.",
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for RTC events.",
								Blocks: map[string]schema.Block{
									"event_url": webhookDataSourceBlock(),
								},
							},
						},
					},
					"vbc": schema.SingleNestedBlock{
						MarkdownDescription: "VBC capability configuration.",
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								MarkdownDescription: "Whether VBC is enabled.",
								Computed:            true,
							},
						},
					},
					"verify": schema.SingleNestedBlock{
						MarkdownDescription: "Verify capability configuration.",
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for verify events.",
								Blocks: map[string]schema.Block{
									"status_url": webhookDataSourceBlock(),
								},
							},
						},
					},
				},
			},
			"keys": schema.SingleNestedBlock{
				MarkdownDescription: "The public key for the application.",
				Attributes: map[string]schema.Attribute{
					"public_key": schema.StringAttribute{
						MarkdownDescription: "The public key (PEM format).",
						Computed:            true,
					},
				},
			},
		},
	}
}

func webhookDataSourceBlock() schema.SingleNestedBlock {
	return schema.SingleNestedBlock{
		Attributes: map[string]schema.Attribute{
			"address": schema.StringAttribute{
				MarkdownDescription: "The webhook URL.",
				Computed:            true,
			},
			"http_method": schema.StringAttribute{
				MarkdownDescription: "The HTTP method to use.",
				Computed:            true,
			},
			"connection_timeout": schema.Int64Attribute{
				MarkdownDescription: "Connection timeout in milliseconds.",
				Computed:            true,
			},
			"socket_timeout": schema.Int64Attribute{
				MarkdownDescription: "Socket timeout in milliseconds.",
				Computed:            true,
			},
		},
	}
}

func (d *ApplicationDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ApplicationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ApplicationDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading application data source", map[string]any{
		"id": data.ID.ValueString(),
	})

	result, err := d.client.GetApplication(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read application, got error: %s", err))
		return
	}

	// Update model from result
	data.Name = types.StringValue(result.Name)

	if result.Capabilities != nil {
		data.Capabilities = &ApplicationCapabilitiesModel{}

		if result.Capabilities.Voice != nil {
			data.Capabilities.Voice = &VoiceCapabilityModel{
				SignedCallbacks: types.BoolValue(result.Capabilities.Voice.SignedCallbacks),
			}
			if result.Capabilities.Voice.ConversationsTTL > 0 {
				data.Capabilities.Voice.ConversationsTTL = types.Int64Value(int64(result.Capabilities.Voice.ConversationsTTL))
			}
			if result.Capabilities.Voice.Region != "" {
				data.Capabilities.Voice.Region = types.StringValue(result.Capabilities.Voice.Region)
			}
			if result.Capabilities.Voice.Webhooks != nil {
				data.Capabilities.Voice.Webhooks = &VoiceWebhooksModel{}
				if result.Capabilities.Voice.Webhooks.AnswerURL != nil {
					data.Capabilities.Voice.Webhooks.AnswerURL = updateWebhookModel(result.Capabilities.Voice.Webhooks.AnswerURL)
				}
				if result.Capabilities.Voice.Webhooks.FallbackAnswerURL != nil {
					data.Capabilities.Voice.Webhooks.FallbackAnswerURL = updateWebhookModel(result.Capabilities.Voice.Webhooks.FallbackAnswerURL)
				}
				if result.Capabilities.Voice.Webhooks.EventURL != nil {
					data.Capabilities.Voice.Webhooks.EventURL = updateWebhookModel(result.Capabilities.Voice.Webhooks.EventURL)
				}
			}
		}

		if result.Capabilities.Messages != nil {
			data.Capabilities.Messages = &MessagesCapabilityModel{
				AuthenticateInbound: types.BoolValue(result.Capabilities.Messages.AuthenticateInbound),
			}
			if result.Capabilities.Messages.Webhooks != nil {
				data.Capabilities.Messages.Webhooks = &MessagesWebhooksModel{}
				if result.Capabilities.Messages.Webhooks.InboundURL != nil {
					data.Capabilities.Messages.Webhooks.InboundURL = updateWebhookModel(result.Capabilities.Messages.Webhooks.InboundURL)
				}
				if result.Capabilities.Messages.Webhooks.StatusURL != nil {
					data.Capabilities.Messages.Webhooks.StatusURL = updateWebhookModel(result.Capabilities.Messages.Webhooks.StatusURL)
				}
			}
		}

		if result.Capabilities.RTC != nil {
			data.Capabilities.RTC = &RTCCapabilityModel{}
			if result.Capabilities.RTC.Webhooks != nil {
				data.Capabilities.RTC.Webhooks = &RTCWebhooksModel{}
				if result.Capabilities.RTC.Webhooks.EventURL != nil {
					data.Capabilities.RTC.Webhooks.EventURL = updateWebhookModel(result.Capabilities.RTC.Webhooks.EventURL)
				}
			}
		}

		if result.Capabilities.VBC != nil {
			data.Capabilities.VBC = &VBCCapabilityModel{
				Enabled: types.BoolValue(true),
			}
		}

		if result.Capabilities.Verify != nil {
			data.Capabilities.Verify = &VerifyCapabilityModel{}
			if result.Capabilities.Verify.Webhooks != nil {
				data.Capabilities.Verify.Webhooks = &VerifyWebhooksModel{}
				if result.Capabilities.Verify.Webhooks.StatusURL != nil {
					data.Capabilities.Verify.Webhooks.StatusURL = updateWebhookModel(result.Capabilities.Verify.Webhooks.StatusURL)
				}
			}
		}
	}

	if result.Keys != nil && result.Keys.PublicKey != "" {
		data.Keys = &ApplicationKeysDataSourceModel{
			PublicKey: types.StringValue(result.Keys.PublicKey),
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
