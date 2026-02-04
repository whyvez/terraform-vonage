terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

variable "vonage_application_voice_id" {
  type = string
}

# List all owned numbers
data "vonage_numbers" "all" {}

# List numbers that don't have an application linked
data "vonage_numbers" "unassigned" {
  has_application = false
}

# List numbers for a specific application
data "vonage_numbers" "app_numbers" {
  application_id = var.vonage_application_voice_id
}

# List numbers matching a pattern
data "vonage_numbers" "us_numbers" {
  pattern = "1415*"
}

# Outputs
output "total_numbers" {
  value = length(data.vonage_numbers.all.numbers)
}

output "unassigned_numbers" {
  value = [for n in data.vonage_numbers.unassigned.numbers : n.msisdn]
}
