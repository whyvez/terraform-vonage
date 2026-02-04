// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keelco/terraform-provider-vonage/internal/client"
)

// Ensure VonageProvider satisfies various provider interfaces.
var _ provider.Provider = &VonageProvider{}

// VonageProvider defines the provider implementation.
type VonageProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// VonageProviderModel describes the provider data model.
type VonageProviderModel struct {
	APIKey        types.String `tfsdk:"api_key"`
	APISecret     types.String `tfsdk:"api_secret"`
	ApplicationID types.String `tfsdk:"application_id"`
	PrivateKey    types.String `tfsdk:"private_key"`
}

func (p *VonageProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "vonage"
	resp.Version = p.version
}

func (p *VonageProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `The Vonage provider allows you to manage Vonage Communication API resources.

## Authentication

The provider requires API credentials for authentication. You can provide them in two ways:

1. **Environment variables** (recommended):
   - ` + "`VONAGE_API_KEY`" + `: Your Vonage API key
   - ` + "`VONAGE_API_SECRET`" + `: Your Vonage API secret
   - ` + "`VONAGE_APPLICATION_ID`" + `: (Optional) Application ID for JWT auth
   - ` + "`VONAGE_PRIVATE_KEY`" + `: (Optional) Private key for JWT auth

2. **Provider configuration**:
` + "```hcl" + `
provider "vonage" {
  api_key    = "your-api-key"
  api_secret = "your-api-secret"
}
` + "```" + `

## JWT Authentication

Some Vonage APIs (Voice, Messages) require JWT authentication. To use these features,
you must also provide an application ID and private key:

` + "```hcl" + `
provider "vonage" {
  api_key        = "your-api-key"
  api_secret     = "your-api-secret"
  application_id = "your-application-id"
  private_key    = file("private.key")
}
` + "```" + `
`,
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "The Vonage API key. Can also be set with the `VONAGE_API_KEY` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"api_secret": schema.StringAttribute{
				MarkdownDescription: "The Vonage API secret. Can also be set with the `VONAGE_API_SECRET` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"application_id": schema.StringAttribute{
				MarkdownDescription: "The Vonage Application ID for JWT authentication. Can also be set with the `VONAGE_APPLICATION_ID` environment variable.",
				Optional:            true,
			},
			"private_key": schema.StringAttribute{
				MarkdownDescription: "The private key for JWT authentication (PEM format). Can also be set with the `VONAGE_PRIVATE_KEY` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *VonageProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Vonage client")

	var config VonageProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Check for unknown values
	if config.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown Vonage API Key",
			"The provider cannot create the Vonage API client as there is an unknown configuration value for the Vonage API key. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the VONAGE_API_KEY environment variable.",
		)
	}

	if config.APISecret.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_secret"),
			"Unknown Vonage API Secret",
			"The provider cannot create the Vonage API client as there is an unknown configuration value for the Vonage API secret. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the VONAGE_API_SECRET environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values from environment variables
	apiKey := os.Getenv("VONAGE_API_KEY")
	apiSecret := os.Getenv("VONAGE_API_SECRET")
	applicationID := os.Getenv("VONAGE_APPLICATION_ID")
	privateKey := os.Getenv("VONAGE_PRIVATE_KEY")

	// Override with configuration values if set
	if !config.APIKey.IsNull() {
		apiKey = config.APIKey.ValueString()
	}

	if !config.APISecret.IsNull() {
		apiSecret = config.APISecret.ValueString()
	}

	if !config.ApplicationID.IsNull() {
		applicationID = config.ApplicationID.ValueString()
	}

	if !config.PrivateKey.IsNull() {
		privateKey = config.PrivateKey.ValueString()
	}

	// Validate required values
	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Missing Vonage API Key",
			"The provider cannot create the Vonage API client as there is a missing or empty value for the Vonage API key. "+
				"Set the api_key value in the configuration or use the VONAGE_API_KEY environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if apiSecret == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_secret"),
			"Missing Vonage API Secret",
			"The provider cannot create the Vonage API client as there is a missing or empty value for the Vonage API secret. "+
				"Set the api_secret value in the configuration or use the VONAGE_API_SECRET environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating Vonage client", map[string]any{
		"api_key":        apiKey,
		"application_id": applicationID,
	})

	// Create client
	vonageClient, err := client.NewClient(client.Config{
		APIKey:        apiKey,
		APISecret:     apiSecret,
		ApplicationID: applicationID,
		PrivateKeyPEM: privateKey,
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Vonage API Client",
			"An unexpected error occurred when creating the Vonage API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"Vonage Client Error: "+err.Error(),
		)
		return
	}

	// Make the Vonage client available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = vonageClient
	resp.ResourceData = vonageClient

	tflog.Info(ctx, "Configured Vonage client", map[string]any{
		"api_key": apiKey,
	})
}

func (p *VonageProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewApplicationResource,
		NewNumberResource,
		NewSubaccountResource,
		NewRedactResource,
	}
}

func (p *VonageProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewApplicationDataSource,
		NewNumbersDataSource,
		NewAvailableNumbersDataSource,
		NewNumberInsightDataSource,
		NewReportDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &VonageProvider{
			version: version,
		}
	}
}
