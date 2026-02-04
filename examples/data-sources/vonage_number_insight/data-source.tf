terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

# Basic lookup (free)
data "vonage_number_insight" "basic" {
  number = "14155550100"
  level  = "basic"
}

# Standard lookup with CNAM
data "vonage_number_insight" "standard" {
  number = "14155550100"
  level  = "standard"
  cnam   = true
}

# Advanced lookup
data "vonage_number_insight" "advanced" {
  number = "14155550100"
  level  = "advanced"
}

# Outputs
output "number_country" {
  value = data.vonage_number_insight.basic.country_name
}

output "international_format" {
  value = data.vonage_number_insight.basic.international_format_number
}

output "carrier_name" {
  value = data.vonage_number_insight.standard.current_carrier != null ? data.vonage_number_insight.standard.current_carrier.name : "Unknown"
}

output "is_ported" {
  value = data.vonage_number_insight.standard.ported
}

output "is_valid" {
  value = data.vonage_number_insight.advanced.valid_number
}

output "is_reachable" {
  value = data.vonage_number_insight.advanced.reachable
}

output "roaming_status" {
  value = data.vonage_number_insight.advanced.roaming != null ? data.vonage_number_insight.advanced.roaming.status : "Unknown"
}
