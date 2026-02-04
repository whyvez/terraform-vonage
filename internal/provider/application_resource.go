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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keelco/terraform-provider-vonage/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &ApplicationResource{}
var _ resource.ResourceWithImportState = &ApplicationResource{}

func NewApplicationResource() resource.Resource {
	return &ApplicationResource{}
}

// ApplicationResource defines the resource implementation.
type ApplicationResource struct {
	client *client.Client
}

// ApplicationResourceModel describes the resource data model.
type ApplicationResourceModel struct {
	ID           types.String                       `tfsdk:"id"`
	Name         types.String                       `tfsdk:"name"`
	Capabilities *ApplicationCapabilitiesModel      `tfsdk:"capabilities"`
	Keys         *ApplicationKeysModel              `tfsdk:"keys"`
}

// ApplicationCapabilitiesModel describes the capabilities block
type ApplicationCapabilitiesModel struct {
	Voice    *VoiceCapabilityModel    `tfsdk:"voice"`
	Messages *MessagesCapabilityModel `tfsdk:"messages"`
	RTC      *RTCCapabilityModel      `tfsdk:"rtc"`
	VBC      *VBCCapabilityModel      `tfsdk:"vbc"`
	Verify   *VerifyCapabilityModel   `tfsdk:"verify"`
}

// VoiceCapabilityModel describes voice capabilities
type VoiceCapabilityModel struct {
	Webhooks                   *VoiceWebhooksModel `tfsdk:"webhooks"`
	SignedCallbacks            types.Bool          `tfsdk:"signed_callbacks"`
	ConversationsTTL           types.Int64         `tfsdk:"conversations_ttl"`
	Region                     types.String        `tfsdk:"region"`
}

// VoiceWebhooksModel describes voice webhooks
type VoiceWebhooksModel struct {
	AnswerURL         *WebhookModel `tfsdk:"answer_url"`
	FallbackAnswerURL *WebhookModel `tfsdk:"fallback_answer_url"`
	EventURL          *WebhookModel `tfsdk:"event_url"`
}

// MessagesCapabilityModel describes messages capabilities
type MessagesCapabilityModel struct {
	Webhooks            *MessagesWebhooksModel `tfsdk:"webhooks"`
	AuthenticateInbound types.Bool             `tfsdk:"authenticate_inbound_media"`
}

// MessagesWebhooksModel describes messages webhooks
type MessagesWebhooksModel struct {
	InboundURL *WebhookModel `tfsdk:"inbound_url"`
	StatusURL  *WebhookModel `tfsdk:"status_url"`
}

// RTCCapabilityModel describes RTC capabilities
type RTCCapabilityModel struct {
	Webhooks *RTCWebhooksModel `tfsdk:"webhooks"`
}

// RTCWebhooksModel describes RTC webhooks
type RTCWebhooksModel struct {
	EventURL *WebhookModel `tfsdk:"event_url"`
}

// VBCCapabilityModel describes VBC capabilities
type VBCCapabilityModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

// VerifyCapabilityModel describes verify capabilities
type VerifyCapabilityModel struct {
	Webhooks *VerifyWebhooksModel `tfsdk:"webhooks"`
}

// VerifyWebhooksModel describes verify webhooks
type VerifyWebhooksModel struct {
	StatusURL *WebhookModel `tfsdk:"status_url"`
}

// WebhookModel describes a webhook configuration
type WebhookModel struct {
	Address           types.String `tfsdk:"address"`
	HTTPMethod        types.String `tfsdk:"http_method"`
	ConnectionTimeout types.Int64  `tfsdk:"connection_timeout"`
	SocketTimeout     types.Int64  `tfsdk:"socket_timeout"`
}

// ApplicationKeysModel describes the keys block
type ApplicationKeysModel struct {
	PublicKey  types.String `tfsdk:"public_key"`
	PrivateKey types.String `tfsdk:"private_key"`
}

func (r *ApplicationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application"
}

func (r *ApplicationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Vonage application. Applications are containers for communication configurations and capabilities.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the application (UUID).",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the application.",
				Required:            true,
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
								Optional:            true,
								Computed:            true,
								Default:             booldefault.StaticBool(false),
							},
							"conversations_ttl": schema.Int64Attribute{
								MarkdownDescription: "The TTL for conversations in seconds.",
								Optional:            true,
							},
							"region": schema.StringAttribute{
								MarkdownDescription: "The region for voice processing (e.g., 'na-east', 'eu-west').",
								Optional:            true,
							},
						},
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for voice events.",
								Blocks: map[string]schema.Block{
									"answer_url":          webhookBlock("The URL to fetch NCCO when a call is answered."),
									"fallback_answer_url": webhookBlock("Fallback URL if answer_url fails."),
									"event_url":           webhookBlock("The URL for voice event callbacks."),
								},
							},
						},
					},
					"messages": schema.SingleNestedBlock{
						MarkdownDescription: "Messages capability configuration.",
						Attributes: map[string]schema.Attribute{
							"authenticate_inbound_media": schema.BoolAttribute{
								MarkdownDescription: "Whether to authenticate inbound media.",
								Optional:            true,
								Computed:            true,
								Default:             booldefault.StaticBool(false),
							},
						},
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for messages events.",
								Blocks: map[string]schema.Block{
									"inbound_url": webhookBlock("The URL for inbound message callbacks."),
									"status_url":  webhookBlock("The URL for message status callbacks."),
								},
							},
						},
					},
					"rtc": schema.SingleNestedBlock{
						MarkdownDescription: "RTC (Real-Time Communication) capability configuration.",
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for RTC events.",
								Blocks: map[string]schema.Block{
									"event_url": webhookBlock("The URL for RTC event callbacks."),
								},
							},
						},
					},
					"vbc": schema.SingleNestedBlock{
						MarkdownDescription: "VBC (Voice Business Cloud) capability configuration.",
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								MarkdownDescription: "Whether VBC is enabled.",
								Optional:            true,
								Computed:            true,
								Default:             booldefault.StaticBool(true),
							},
						},
					},
					"verify": schema.SingleNestedBlock{
						MarkdownDescription: "Verify capability configuration.",
						Blocks: map[string]schema.Block{
							"webhooks": schema.SingleNestedBlock{
								MarkdownDescription: "Webhook URLs for verify events.",
								Blocks: map[string]schema.Block{
									"status_url": webhookBlock("The URL for verify status callbacks."),
								},
							},
						},
					},
				},
			},
			"keys": schema.SingleNestedBlock{
				MarkdownDescription: "The public/private key pair for the application.",
				Attributes: map[string]schema.Attribute{
					"public_key": schema.StringAttribute{
						MarkdownDescription: "The public key (PEM format). If not provided, Vonage will generate a key pair.",
						Optional:            true,
						Computed:            true,
					},
					"private_key": schema.StringAttribute{
						MarkdownDescription: "The private key (PEM format). Only returned when Vonage generates the key pair.",
						Computed:            true,
						Sensitive:           true,
						PlanModifiers: []planmodifier.String{
							stringplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
		},
	}
}

func webhookBlock(description string) schema.SingleNestedBlock {
	return schema.SingleNestedBlock{
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"address": schema.StringAttribute{
				MarkdownDescription: "The webhook URL.",
				Required:            true,
			},
			"http_method": schema.StringAttribute{
				MarkdownDescription: "The HTTP method to use (GET or POST).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("POST"),
			},
			"connection_timeout": schema.Int64Attribute{
				MarkdownDescription: "Connection timeout in milliseconds.",
				Optional:            true,
			},
			"socket_timeout": schema.Int64Attribute{
				MarkdownDescription: "Socket timeout in milliseconds.",
				Optional:            true,
			},
		},
	}
}

func (r *ApplicationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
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

func (r *ApplicationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ApplicationResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build API request
	app := r.buildApplicationRequest(&data)

	tflog.Debug(ctx, "Creating application", map[string]any{
		"name": data.Name.ValueString(),
	})

	// Create application
	result, err := r.client.CreateApplication(ctx, app)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create application, got error: %s", err))
		return
	}

	// Update model with response
	data.ID = types.StringValue(result.ID)
	r.updateModelFromResponse(&data, result)

	tflog.Trace(ctx, "Created application", map[string]any{
		"id":   result.ID,
		"name": result.Name,
	})

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ApplicationResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading application", map[string]any{
		"id": data.ID.ValueString(),
	})

	// Get application
	result, err := r.client.GetApplication(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read application, got error: %s", err))
		return
	}

	// Update model with response (preserve private key from state)
	privateKey := types.StringNull()
	if data.Keys != nil {
		privateKey = data.Keys.PrivateKey
	}
	r.updateModelFromResponse(&data, result)
	if data.Keys != nil && !privateKey.IsNull() {
		data.Keys.PrivateKey = privateKey
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ApplicationResourceModel
	var state ApplicationResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build API request
	app := r.buildApplicationRequest(&data)

	tflog.Debug(ctx, "Updating application", map[string]any{
		"id":   data.ID.ValueString(),
		"name": data.Name.ValueString(),
	})

	// Update application
	result, err := r.client.UpdateApplication(ctx, data.ID.ValueString(), app)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update application, got error: %s", err))
		return
	}

	// Update model with response (preserve private key from state)
	privateKey := types.StringNull()
	if state.Keys != nil {
		privateKey = state.Keys.PrivateKey
	}
	r.updateModelFromResponse(&data, result)
	if data.Keys != nil && !privateKey.IsNull() {
		data.Keys.PrivateKey = privateKey
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ApplicationResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting application", map[string]any{
		"id": data.ID.ValueString(),
	})

	// Delete application
	err := r.client.DeleteApplication(ctx, data.ID.ValueString())
	if err != nil {
		if !client.IsNotFoundError(err) {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete application, got error: %s", err))
			return
		}
	}
}

func (r *ApplicationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// buildApplicationRequest converts the Terraform model to an API request
func (r *ApplicationResource) buildApplicationRequest(data *ApplicationResourceModel) *client.Application {
	app := &client.Application{
		Name: data.Name.ValueString(),
	}

	if data.Capabilities != nil {
		app.Capabilities = &client.ApplicationCapabilities{}

		if data.Capabilities.Voice != nil {
			app.Capabilities.Voice = &client.VoiceCapability{
				SignedCallbacks: data.Capabilities.Voice.SignedCallbacks.ValueBool(),
			}
			if !data.Capabilities.Voice.ConversationsTTL.IsNull() {
				app.Capabilities.Voice.ConversationsTTL = int(data.Capabilities.Voice.ConversationsTTL.ValueInt64())
			}
			if !data.Capabilities.Voice.Region.IsNull() {
				app.Capabilities.Voice.Region = data.Capabilities.Voice.Region.ValueString()
			}

			if data.Capabilities.Voice.Webhooks != nil {
				app.Capabilities.Voice.Webhooks = &client.VoiceWebhooks{}
				if data.Capabilities.Voice.Webhooks.AnswerURL != nil {
					app.Capabilities.Voice.Webhooks.AnswerURL = buildWebhook(data.Capabilities.Voice.Webhooks.AnswerURL)
				}
				if data.Capabilities.Voice.Webhooks.FallbackAnswerURL != nil {
					app.Capabilities.Voice.Webhooks.FallbackAnswerURL = buildWebhook(data.Capabilities.Voice.Webhooks.FallbackAnswerURL)
				}
				if data.Capabilities.Voice.Webhooks.EventURL != nil {
					app.Capabilities.Voice.Webhooks.EventURL = buildWebhook(data.Capabilities.Voice.Webhooks.EventURL)
				}
			}
		}

		if data.Capabilities.Messages != nil {
			app.Capabilities.Messages = &client.MessagesCapability{
				AuthenticateInbound: data.Capabilities.Messages.AuthenticateInbound.ValueBool(),
			}

			if data.Capabilities.Messages.Webhooks != nil {
				app.Capabilities.Messages.Webhooks = &client.MessagesWebhooks{}
				if data.Capabilities.Messages.Webhooks.InboundURL != nil {
					app.Capabilities.Messages.Webhooks.InboundURL = buildWebhook(data.Capabilities.Messages.Webhooks.InboundURL)
				}
				if data.Capabilities.Messages.Webhooks.StatusURL != nil {
					app.Capabilities.Messages.Webhooks.StatusURL = buildWebhook(data.Capabilities.Messages.Webhooks.StatusURL)
				}
			}
		}

		if data.Capabilities.RTC != nil {
			app.Capabilities.RTC = &client.RTCCapability{}
			if data.Capabilities.RTC.Webhooks != nil {
				app.Capabilities.RTC.Webhooks = &client.RTCWebhooks{}
				if data.Capabilities.RTC.Webhooks.EventURL != nil {
					app.Capabilities.RTC.Webhooks.EventURL = buildWebhook(data.Capabilities.RTC.Webhooks.EventURL)
				}
			}
		}

		if data.Capabilities.VBC != nil {
			app.Capabilities.VBC = &client.VBCCapability{}
		}

		if data.Capabilities.Verify != nil {
			app.Capabilities.Verify = &client.VerifyCapability{}
			if data.Capabilities.Verify.Webhooks != nil {
				app.Capabilities.Verify.Webhooks = &client.VerifyWebhooks{}
				if data.Capabilities.Verify.Webhooks.StatusURL != nil {
					app.Capabilities.Verify.Webhooks.StatusURL = buildWebhook(data.Capabilities.Verify.Webhooks.StatusURL)
				}
			}
		}
	}

	if data.Keys != nil && !data.Keys.PublicKey.IsNull() && data.Keys.PublicKey.ValueString() != "" {
		app.Keys = &client.ApplicationKeys{
			PublicKey: data.Keys.PublicKey.ValueString(),
		}
	}

	return app
}

func buildWebhook(model *WebhookModel) *client.Webhook {
	webhook := &client.Webhook{
		Address:    model.Address.ValueString(),
		HTTPMethod: model.HTTPMethod.ValueString(),
	}
	if !model.ConnectionTimeout.IsNull() {
		webhook.ConnectionTimeout = int(model.ConnectionTimeout.ValueInt64())
	}
	if !model.SocketTimeout.IsNull() {
		webhook.SocketTimeout = int(model.SocketTimeout.ValueInt64())
	}
	return webhook
}

// updateModelFromResponse updates the Terraform model from the API response
func (r *ApplicationResource) updateModelFromResponse(data *ApplicationResourceModel, result *client.Application) {
	data.ID = types.StringValue(result.ID)
	data.Name = types.StringValue(result.Name)

	if result.Capabilities != nil {
		if data.Capabilities == nil {
			data.Capabilities = &ApplicationCapabilitiesModel{}
		}

		if result.Capabilities.Voice != nil {
			if data.Capabilities.Voice == nil {
				data.Capabilities.Voice = &VoiceCapabilityModel{}
			}
			data.Capabilities.Voice.SignedCallbacks = types.BoolValue(result.Capabilities.Voice.SignedCallbacks)
			if result.Capabilities.Voice.ConversationsTTL > 0 {
				data.Capabilities.Voice.ConversationsTTL = types.Int64Value(int64(result.Capabilities.Voice.ConversationsTTL))
			}
			if result.Capabilities.Voice.Region != "" {
				data.Capabilities.Voice.Region = types.StringValue(result.Capabilities.Voice.Region)
			}

			if result.Capabilities.Voice.Webhooks != nil {
				if data.Capabilities.Voice.Webhooks == nil {
					data.Capabilities.Voice.Webhooks = &VoiceWebhooksModel{}
				}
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
			if data.Capabilities.Messages == nil {
				data.Capabilities.Messages = &MessagesCapabilityModel{}
			}
			data.Capabilities.Messages.AuthenticateInbound = types.BoolValue(result.Capabilities.Messages.AuthenticateInbound)

			if result.Capabilities.Messages.Webhooks != nil {
				if data.Capabilities.Messages.Webhooks == nil {
					data.Capabilities.Messages.Webhooks = &MessagesWebhooksModel{}
				}
				if result.Capabilities.Messages.Webhooks.InboundURL != nil {
					data.Capabilities.Messages.Webhooks.InboundURL = updateWebhookModel(result.Capabilities.Messages.Webhooks.InboundURL)
				}
				if result.Capabilities.Messages.Webhooks.StatusURL != nil {
					data.Capabilities.Messages.Webhooks.StatusURL = updateWebhookModel(result.Capabilities.Messages.Webhooks.StatusURL)
				}
			}
		}

		if result.Capabilities.RTC != nil {
			if data.Capabilities.RTC == nil {
				data.Capabilities.RTC = &RTCCapabilityModel{}
			}
			if result.Capabilities.RTC.Webhooks != nil {
				if data.Capabilities.RTC.Webhooks == nil {
					data.Capabilities.RTC.Webhooks = &RTCWebhooksModel{}
				}
				if result.Capabilities.RTC.Webhooks.EventURL != nil {
					data.Capabilities.RTC.Webhooks.EventURL = updateWebhookModel(result.Capabilities.RTC.Webhooks.EventURL)
				}
			}
		}

		if result.Capabilities.VBC != nil {
			if data.Capabilities.VBC == nil {
				data.Capabilities.VBC = &VBCCapabilityModel{}
			}
			data.Capabilities.VBC.Enabled = types.BoolValue(true)
		}

		if result.Capabilities.Verify != nil {
			if data.Capabilities.Verify == nil {
				data.Capabilities.Verify = &VerifyCapabilityModel{}
			}
			if result.Capabilities.Verify.Webhooks != nil {
				if data.Capabilities.Verify.Webhooks == nil {
					data.Capabilities.Verify.Webhooks = &VerifyWebhooksModel{}
				}
				if result.Capabilities.Verify.Webhooks.StatusURL != nil {
					data.Capabilities.Verify.Webhooks.StatusURL = updateWebhookModel(result.Capabilities.Verify.Webhooks.StatusURL)
				}
			}
		}
	}

	if result.Keys != nil {
		if data.Keys == nil {
			data.Keys = &ApplicationKeysModel{}
		}
		if result.Keys.PublicKey != "" {
			data.Keys.PublicKey = types.StringValue(result.Keys.PublicKey)
		}
		if result.Keys.PrivateKey != "" {
			data.Keys.PrivateKey = types.StringValue(result.Keys.PrivateKey)
		}
	}
}

func updateWebhookModel(webhook *client.Webhook) *WebhookModel {
	model := &WebhookModel{
		Address:    types.StringValue(webhook.Address),
		HTTPMethod: types.StringValue(webhook.HTTPMethod),
	}
	if webhook.ConnectionTimeout > 0 {
		model.ConnectionTimeout = types.Int64Value(int64(webhook.ConnectionTimeout))
	}
	if webhook.SocketTimeout > 0 {
		model.SocketTimeout = types.Int64Value(int64(webhook.SocketTimeout))
	}
	return model
}
