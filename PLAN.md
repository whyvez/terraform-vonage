# Terraform Provider for Vonage - Implementation Plan

## Overview

This plan outlines the implementation of a Terraform provider for Vonage Communication APIs. The provider will enable infrastructure-as-code management of Vonage resources following HashiCorp's Plugin Framework best practices.

## Research Summary

### Vonage APIs Identified
Based on research from the [Vonage Developer Portal](https://developer.vonage.com/en/documentation) and [Vonage Go SDK](https://github.com/Vonage/vonage-go-sdk):

1. **Application API** - Create, read, update, delete Vonage applications
2. **Numbers API** - Buy, list, update, cancel virtual phone numbers
3. **SMS API** - Send/receive SMS messages (runtime, not resource-based)
4. **Voice API** - Make/manage voice calls (runtime, not resource-based)
5. **Verify API** - 2FA verification (runtime, not resource-based)
6. **Subaccounts API** - Manage account hierarchy
7. **Number Insight API** - Phone number intelligence (data source)

### Authentication Methods
From [Vonage Authentication Docs](https://developer.vonage.com/en/getting-started/concepts/authentication):
- **API Key + Secret**: Basic authentication for REST APIs
- **JWT with Private Key**: For Application-level auth (Voice, Messages APIs)

### Terraform Provider Best Practices
Following [HashiCorp Provider Design Principles](https://hashicorp.github.io/terraform-provider-aws/provider-design/):
- Resources should represent a single API object with CRUD operations
- Use terraform-plugin-framework (not SDKv2) for new providers
- One resource per file, prefixed with `resource_` or `data_source_`
- Resources must be idempotent and support drift detection

---

## Implementation Approach

### Technology Stack
- **Language**: Go 1.24+
- **Framework**: [terraform-plugin-framework](https://github.com/hashicorp/terraform-plugin-framework) (recommended by HashiCorp)
- **API Client**: Custom HTTP client wrapping Vonage REST APIs (the existing Go SDK is unofficial and incomplete)
- **Template**: Based on [terraform-provider-scaffolding-framework](https://github.com/hashicorp/terraform-provider-scaffolding-framework)

### Project Structure
```
terraform-provider-vonage/
├── main.go                          # Provider entry point
├── go.mod                           # Go module definition
├── go.sum                           # Go dependencies
├── GNUmakefile                      # Build automation
├── .goreleaser.yml                  # Release configuration
├── internal/
│   ├── provider/
│   │   ├── provider.go              # Provider configuration & schema
│   │   ├── provider_test.go         # Provider tests
│   │   ├── application_resource.go  # Application resource
│   │   ├── application_resource_test.go
│   │   ├── number_resource.go       # Number resource
│   │   ├── number_resource_test.go
│   │   ├── subaccount_resource.go   # Subaccount resource
│   │   ├── subaccount_resource_test.go
│   │   ├── application_data_source.go
│   │   ├── numbers_data_source.go
│   │   └── number_insight_data_source.go
│   └── client/
│       ├── client.go                # Vonage API client
│       ├── applications.go          # Application API methods
│       ├── numbers.go               # Numbers API methods
│       ├── subaccounts.go           # Subaccounts API methods
│       └── number_insight.go        # Number Insight API methods
├── examples/
│   ├── provider/
│   │   └── provider.tf
│   ├── resources/
│   │   ├── vonage_application/
│   │   │   └── resource.tf
│   │   ├── vonage_number/
│   │   │   └── resource.tf
│   │   └── vonage_subaccount/
│   │       └── resource.tf
│   └── data-sources/
│       ├── vonage_application/
│       │   └── data-source.tf
│       ├── vonage_numbers/
│       │   └── data-source.tf
│       └── vonage_number_insight/
│           └── data-source.tf
├── docs/                            # Generated documentation
│   ├── index.md
│   ├── resources/
│   └── data-sources/
└── templates/                       # Doc templates for tfplugindocs
```

---

## Phase 1: Foundation

### 1.1 Project Scaffolding
- Initialize Go module: `github.com/keelco/terraform-provider-vonage`
- Set up terraform-plugin-framework dependencies
- Create GNUmakefile with build, test, install targets
- Set up .goreleaser.yml for releases

### 1.2 Provider Configuration
**Provider Schema:**
```hcl
provider "vonage" {
  api_key       = "..."      # Required, or VONAGE_API_KEY env var
  api_secret    = "..."      # Required, or VONAGE_API_SECRET env var
  application_id = "..."     # Optional, for JWT auth
  private_key   = "..."      # Optional, for JWT auth
}
```

**Provider Implementation:**
- Configure API client with authentication
- Support both API key/secret and JWT authentication
- Environment variable fallbacks
- Validate credentials on configure

### 1.3 API Client
Create a robust HTTP client for Vonage APIs:
- Base URL: `https://api.nexmo.com` and `https://rest.nexmo.com`
- Support both auth methods
- Handle rate limiting with exponential backoff
- Proper error handling and response parsing
- Context support for cancellation

---

## Phase 2: Core Resources

### 2.1 Application Resource (`vonage_application`)
**Vonage API**: [Application API v2](https://developer.vonage.com/en/api/application.v2)

**Schema:**
```hcl
resource "vonage_application" "example" {
  name = "my-app"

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

    messages {
      webhooks {
        inbound_url {
          address     = "https://example.com/inbound"
          http_method = "POST"
        }
        status_url {
          address     = "https://example.com/status"
          http_method = "POST"
        }
      }
    }

    rtc {
      webhooks {
        event_url {
          address     = "https://example.com/rtc"
          http_method = "POST"
        }
      }
    }

    vbc {}  # Voice Business Cloud - boolean flag
  }

  keys {
    public_key = "..."  # Optional, auto-generated if not provided
  }
}
```

**Computed Attributes:**
- `id` - Application UUID
- `keys.private_key` - Generated private key (sensitive)

**CRUD Operations:**
- Create: `POST /v2/applications`
- Read: `GET /v2/applications/{id}`
- Update: `PUT /v2/applications/{id}`
- Delete: `DELETE /v2/applications/{id}`

### 2.2 Number Resource (`vonage_number`)
**Vonage API**: [Numbers API](https://developer.vonage.com/en/api/numbers)

**Schema:**
```hcl
resource "vonage_number" "example" {
  country = "US"
  msisdn  = "14155550100"  # Specific number to buy, or use data source to search

  # Optional configuration
  mo_http_url        = "https://example.com/inbound"  # SMS webhook
  mo_smpp_sys_type   = "inbound"
  voice_callback_type  = "app"  # "app", "tel", or "sip"
  voice_callback_value = vonage_application.example.id

  # OR link to application
  application_id = vonage_application.example.id
}
```

**Lifecycle:**
- Create: `POST /number/buy` then `POST /number/update`
- Read: `GET /account/numbers` filtered by msisdn
- Update: `POST /number/update`
- Delete: `POST /number/cancel`

**Note:** Number resources are purchased (billed) on create and refunded/cancelled on destroy.

### 2.3 Subaccount Resource (`vonage_subaccount`)
**Vonage API**: [Subaccounts API](https://developer.vonage.com/en/api/subaccounts)

**Schema:**
```hcl
resource "vonage_subaccount" "example" {
  name          = "customer-123"
  secret        = "..."  # Optional, auto-generated
  use_primary_account_balance = true
}
```

**CRUD Operations:**
- Create: `POST /accounts/{api_key}/subaccounts`
- Read: `GET /accounts/{api_key}/subaccounts/{subaccount_key}`
- Update: `PATCH /accounts/{api_key}/subaccounts/{subaccount_key}`
- Delete: Suspend (subaccounts cannot be deleted, only suspended)

---

## Phase 3: Data Sources

### 3.1 Application Data Source (`vonage_application`)
```hcl
data "vonage_application" "existing" {
  id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
}

# Or search by name
data "vonage_application" "by_name" {
  name = "my-app"
}
```

### 3.2 Numbers Data Source (`vonage_numbers`)
```hcl
# List owned numbers
data "vonage_numbers" "owned" {
  has_application = false
}

# Search available numbers to buy
data "vonage_available_numbers" "search" {
  country  = "US"
  type     = "mobile"
  features = ["SMS", "VOICE"]
  pattern  = "1415*"
  size     = 10
}
```

### 3.3 Number Insight Data Source (`vonage_number_insight`)
```hcl
data "vonage_number_insight" "lookup" {
  number = "14155550100"
  level  = "advanced"  # "basic", "standard", "advanced"
}
```

**Returns:** Carrier info, number type, validity, roaming status, etc.

---

## Phase 4: Testing & Documentation

### 4.1 Acceptance Tests
- Use `TF_ACC` environment variable pattern
- Test against real Vonage API (sandbox/test account)
- Cover all CRUD operations
- Test import functionality
- Test error scenarios

### 4.2 Documentation
- Use [tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs) for auto-generation
- Provide examples in `examples/` directory
- Include usage guides and best practices

### 4.3 CI/CD
- GitHub Actions for testing
- GoReleaser for builds and releases
- Terraform Registry publishing

---

## Resource Mapping Summary

| Terraform Resource | Vonage API | Operations |
|-------------------|------------|------------|
| `vonage_application` | Application API v2 | CRUD |
| `vonage_number` | Numbers API | Buy, Configure, Cancel |
| `vonage_subaccount` | Subaccounts API | Create, Update, Suspend |

| Terraform Data Source | Vonage API | Purpose |
|----------------------|------------|---------|
| `vonage_application` | Application API v2 | Read existing app |
| `vonage_numbers` | Numbers API | List owned numbers |
| `vonage_available_numbers` | Numbers API | Search purchasable numbers |
| `vonage_number_insight` | Number Insight API | Phone number intelligence |

---

## Implementation Order

1. **Foundation** (Phase 1)
   - Project scaffolding
   - Provider configuration
   - API client

2. **Application Resource** (Phase 2.1)
   - Most fundamental resource
   - Required for Voice/Messages functionality
   - Good CRUD example

3. **Number Resource** (Phase 2.2)
   - Depends on applications for linking
   - More complex lifecycle (purchase/cancel)

4. **Subaccount Resource** (Phase 2.3)
   - Account management
   - Useful for multi-tenant setups

5. **Data Sources** (Phase 3)
   - Read-only operations
   - Complement resources

6. **Testing & Docs** (Phase 4)
   - Comprehensive test coverage
   - Registry-ready documentation

---

## Example Usage

```hcl
terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "~> 1.0"
    }
  }
}

provider "vonage" {
  api_key    = var.vonage_api_key
  api_secret = var.vonage_api_secret
}

# Create an application for voice calls
resource "vonage_application" "voice_app" {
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
data "vonage_available_numbers" "us_numbers" {
  country  = "US"
  type     = "mobile"
  features = ["SMS", "VOICE"]
  size     = 1
}

# Buy and configure a number
resource "vonage_number" "main" {
  country        = "US"
  msisdn         = data.vonage_available_numbers.us_numbers.numbers[0].msisdn
  application_id = vonage_application.voice_app.id
}

# Output the application credentials
output "app_id" {
  value = vonage_application.voice_app.id
}

output "private_key" {
  value     = vonage_application.voice_app.keys[0].private_key
  sensitive = true
}

output "phone_number" {
  value = vonage_number.main.msisdn
}
```

---

## References

- [Vonage API Developer Portal](https://developer.vonage.com/en/documentation)
- [Vonage Go SDK](https://github.com/Vonage/vonage-go-sdk)
- [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)
- [terraform-provider-scaffolding-framework](https://github.com/hashicorp/terraform-provider-scaffolding-framework)
- [HashiCorp Provider Design Principles](https://hashicorp.github.io/terraform-provider-aws/provider-design/)
- [terraform-provider-github](https://github.com/integrations/terraform-provider-github) (reference implementation)
