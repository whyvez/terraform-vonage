terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

# First, search for available numbers
data "vonage_available_numbers" "us" {
  country  = "US"
  type     = "mobile-lvn"
  features = ["SMS", "VOICE"]
  size     = 1
}

# Purchase and configure a number
resource "vonage_number" "main" {
  country = "US"
  msisdn  = data.vonage_available_numbers.us.numbers[0].msisdn

  # Link to an application
  application_id = vonage_application.voice.id
}

# Configure a number with custom webhooks
resource "vonage_number" "with_webhooks" {
  country = "US"
  msisdn  = data.vonage_available_numbers.us.numbers[0].msisdn

  # SMS webhook
  mo_http_url = "https://example.com/webhooks/sms"

  # Voice callback
  voice_callback_type   = "app"
  voice_callback_value  = vonage_application.voice.id
  voice_status_callback = "https://example.com/webhooks/voice-status"
}

# Configure a number to forward to a phone
resource "vonage_number" "forwarding" {
  country = "US"
  msisdn  = data.vonage_available_numbers.us.numbers[0].msisdn

  voice_callback_type  = "tel"
  voice_callback_value = "14155551234"
}

# Configure a number to forward to SIP
resource "vonage_number" "sip" {
  country = "US"
  msisdn  = data.vonage_available_numbers.us.numbers[0].msisdn

  voice_callback_type  = "sip"
  voice_callback_value = "sip:user@example.com"
}

# Outputs
output "phone_number" {
  description = "The purchased phone number"
  value       = vonage_number.main.msisdn
}

output "number_type" {
  description = "The type of number"
  value       = vonage_number.main.type
}

output "number_features" {
  description = "Features supported by the number"
  value       = vonage_number.main.features
}
