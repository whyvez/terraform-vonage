terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

# Redact an outbound SMS message
resource "vonage_redact" "sms_message" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "sms"
  type           = "outbound"
}

# Redact an inbound SMS message
resource "vonage_redact" "sms_inbound" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "sms"
  type           = "inbound"
}

# Redact a voice call
resource "vonage_redact" "voice_call" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "voice"
  type           = "outbound"
}

# Redact a Verify transaction (type not required)
resource "vonage_redact" "verify_request" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "verify"
}

# Redact a Messages API transaction
resource "vonage_redact" "messages_transaction" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "messages"
  type           = "outbound"
}

# Redact a Number Insight transaction
resource "vonage_redact" "number_insight" {
  transaction_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  product        = "number-insight"
}

# Outputs
output "sms_redacted" {
  description = "Whether the SMS was redacted"
  value       = vonage_redact.sms_message.redacted
}

output "voice_redacted" {
  description = "Whether the voice call was redacted"
  value       = vonage_redact.voice_call.redacted
}
