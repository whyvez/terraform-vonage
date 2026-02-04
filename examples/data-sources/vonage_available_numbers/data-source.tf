terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

# Search for US mobile numbers with SMS and Voice
data "vonage_available_numbers" "us_mobile" {
  country  = "US"
  type     = "mobile-lvn"
  features = ["SMS", "VOICE"]
  size     = 10
}

# Search for UK landline numbers
data "vonage_available_numbers" "uk_landline" {
  country = "GB"
  type    = "landline"
  size    = 5
}

# Search for toll-free numbers
data "vonage_available_numbers" "toll_free" {
  country = "US"
  type    = "landline-toll-free"
  size    = 5
}

# Search for vanity numbers (contains a pattern)
data "vonage_available_numbers" "vanity" {
  country        = "US"
  pattern        = "1234"
  search_pattern = 1 # 0=starts with, 1=contains, 2=ends with
  size           = 5
}

# Outputs
output "available_us_numbers" {
  value = [for n in data.vonage_available_numbers.us_mobile.numbers : {
    msisdn   = n.msisdn
    type     = n.type
    cost     = n.cost
    features = n.features
  }]
}

output "first_available_number" {
  value = length(data.vonage_available_numbers.us_mobile.numbers) > 0 ? data.vonage_available_numbers.us_mobile.numbers[0].msisdn : null
}
