# Configure the Vonage Provider
terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "~> 1.0"
    }
  }
}

# Option 1: Configure with explicit credentials
provider "vonage" {
  api_key    = var.vonage_api_key
  api_secret = var.vonage_api_secret
}

# Option 2: Use environment variables (recommended)
# Set VONAGE_API_KEY and VONAGE_API_SECRET environment variables
# provider "vonage" {}

# Variables
variable "vonage_api_key" {
  description = "Your Vonage API key"
  type        = string
  sensitive   = true
}

variable "vonage_api_secret" {
  description = "Your Vonage API secret"
  type        = string
  sensitive   = true
}
