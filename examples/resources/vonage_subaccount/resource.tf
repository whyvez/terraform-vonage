terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

# Create a subaccount that shares the primary account balance
resource "vonage_subaccount" "customer" {
  name                        = "customer-123"
  use_primary_account_balance = true
}

# Create a subaccount with its own balance
resource "vonage_subaccount" "partner" {
  name                        = "partner-456"
  use_primary_account_balance = false
}

# Outputs
output "customer_api_key" {
  description = "The customer subaccount API key"
  value       = vonage_subaccount.customer.api_key
}

output "customer_secret" {
  description = "The customer subaccount API secret"
  value       = vonage_subaccount.customer.secret
  sensitive   = true
}

output "partner_api_key" {
  description = "The partner subaccount API key"
  value       = vonage_subaccount.partner.api_key
}

output "partner_balance" {
  description = "The partner subaccount balance"
  value       = vonage_subaccount.partner.balance
}
