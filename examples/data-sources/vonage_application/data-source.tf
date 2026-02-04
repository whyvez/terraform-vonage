terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

# Retrieve an existing application by ID
data "vonage_application" "existing" {
  id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
}

# Use the application data
output "app_name" {
  value = data.vonage_application.existing.name
}

output "has_voice" {
  value = data.vonage_application.existing.capabilities != null ? data.vonage_application.existing.capabilities.voice != null : false
}
