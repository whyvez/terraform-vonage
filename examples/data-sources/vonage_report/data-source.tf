terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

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

# Outputs
output "outbound_total_records" {
  description = "Total outbound SMS records returned"
  value       = data.vonage_report.sms_outbound.items_count
}

output "inbound_total_records" {
  description = "Total inbound SMS records returned"
  value       = data.vonage_report.sms_inbound.items_count
}

output "outbound_request_status" {
  description = "Status of the outbound SMS report request"
  value       = data.vonage_report.sms_outbound.request_status
}
