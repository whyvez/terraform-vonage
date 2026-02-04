# OpenTofu Provider for Vonage

An OpenTofu/Terraform provider for managing [Vonage Communication APIs](https://developer.vonage.com/) resources.

## Features

### Resources
- **vonage_application** - Create and manage Vonage applications for Voice, Messages, RTC, and Verify capabilities
- **vonage_number** - Purchase, configure, and manage virtual phone numbers
- **vonage_subaccount** - Create and manage subaccounts for multi-tenant setups

### Data Sources
- **vonage_application** - Retrieve information about existing applications
- **vonage_numbers** - List phone numbers owned by your account
- **vonage_available_numbers** - Search for available numbers to purchase
- **vonage_number_insight** - Perform phone number intelligence lookups

## Requirements

- [OpenTofu](https://opentofu.org/docs/intro/install/) >= 1.6 or [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.22 (for building from source)
- A [Vonage API account](https://dashboard.nexmo.com/sign-up)

## Installation

### From OpenTofu Registry (coming soon)

```hcl
terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "~> 1.0"
    }
  }
}
```

### Building from Source

```bash
git clone https://github.com/keelco/terraform-provider-vonage.git
cd terraform-provider-vonage
make install
```

## Authentication

The provider requires Vonage API credentials. You can provide them via environment variables (recommended) or in the provider configuration.

### Environment Variables

```bash
export VONAGE_API_KEY="your-api-key"
export VONAGE_API_SECRET="your-api-secret"
```

### Provider Configuration

```hcl
provider "vonage" {
  api_key    = "your-api-key"
  api_secret = "your-api-secret"
}
```

### JWT Authentication

Some APIs (Voice, Messages) require JWT authentication. Provide an application ID and private key:

```hcl
provider "vonage" {
  api_key        = "your-api-key"
  api_secret     = "your-api-secret"
  application_id = "your-application-id"
  private_key    = file("private.key")
}
```

## Quick Start

```hcl
terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "~> 1.0"
    }
  }
}

provider "vonage" {}

# Create a voice application
resource "vonage_application" "voice" {
  name = "my-voice-app"

  capabilities {
    voice {
      webhooks {
        answer_url {
          address     = "https://example.com/answer"
          http_method = "POST"
        }
        event_url {
          address     = "https://example.com/event"
          http_method = "POST"
        }
      }
    }
  }
}

# Search for available numbers
data "vonage_available_numbers" "us" {
  country  = "US"
  type     = "mobile"
  features = ["SMS", "VOICE"]
  size     = 1
}

# Purchase and link a number
resource "vonage_number" "main" {
  country        = "US"
  msisdn         = data.vonage_available_numbers.us.numbers[0].msisdn
  application_id = vonage_application.voice.id
}

# Outputs
output "app_id" {
  value = vonage_application.voice.id
}

output "phone_number" {
  value = vonage_number.main.msisdn
}

output "private_key" {
  value     = vonage_application.voice.keys[0].private_key
  sensitive = true
}
```

## Documentation

Full documentation is available in the [docs](docs/) directory and on the [OpenTofu Registry](https://registry.opentofu.org/providers/keelco/vonage/latest/docs).

## Examples

See the [examples](examples/) directory for complete examples:

- [Provider Configuration](examples/provider/)
- [Application Resource](examples/resources/vonage_application/)
- [Number Resource](examples/resources/vonage_number/)
- [Subaccount Resource](examples/resources/vonage_subaccount/)
- [Application Data Source](examples/data-sources/vonage_application/)
- [Numbers Data Source](examples/data-sources/vonage_numbers/)
- [Available Numbers Data Source](examples/data-sources/vonage_available_numbers/)
- [Number Insight Data Source](examples/data-sources/vonage_number_insight/)

## Development

### Building

```bash
make build
```

### Installing Locally

```bash
make install
```

### Running Tests

```bash
# Unit tests
make test

# Acceptance tests (requires Vonage credentials)
export VONAGE_API_KEY="your-api-key"
export VONAGE_API_SECRET="your-api-secret"
make testacc
```

### Generating Documentation

```bash
make docs
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MPL-2.0 License - see the [LICENSE](LICENSE) file for details.

## Related Resources

- [Vonage API Developer Portal](https://developer.vonage.com/)
- [Vonage API Dashboard](https://dashboard.nexmo.com/)
- [OpenTofu Documentation](https://opentofu.org/docs/)
- [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)
