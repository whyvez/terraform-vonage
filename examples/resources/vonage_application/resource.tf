terraform {
  required_providers {
    vonage = {
      source  = "keelco/vonage"
      version = "0.0.1"
    }
  }
}

provider "vonage" {}

# Create a basic application
resource "vonage_application" "basic" {
  name = "my-basic-app"
}

# Create an application with voice capabilities
resource "vonage_application" "voice" {
  name = "my-voice-app"

  capabilities {
    voice {
      webhooks {
        answer_url {
          address     = "https://example.com/webhooks/answer"
          http_method = "POST"
        }
        event_url {
          address     = "https://example.com/webhooks/event"
          http_method = "POST"
        }
      }
    }
  }
}

# Create an application with messages capabilities
resource "vonage_application" "messages" {
  name = "my-messages-app"

  capabilities {
    messages {
      webhooks {
        inbound_url {
          address     = "https://example.com/webhooks/inbound"
          http_method = "POST"
        }
        status_url {
          address     = "https://example.com/webhooks/status"
          http_method = "POST"
        }
      }
    }
  }
}

# Create an application with multiple capabilities
resource "vonage_application" "full" {
  name = "my-full-app"

  capabilities {
    voice {
      signed_callbacks = true
      region          = "na-east"

      webhooks {
        answer_url {
          address           = "https://example.com/webhooks/answer"
          http_method       = "POST"
          connection_timeout = 1000
          socket_timeout     = 3000
        }
        fallback_answer_url {
          address     = "https://backup.example.com/webhooks/answer"
          http_method = "POST"
        }
        event_url {
          address     = "https://example.com/webhooks/event"
          http_method = "POST"
        }
      }
    }

    messages {
      authenticate_inbound_media = true

      webhooks {
        inbound_url {
          address     = "https://example.com/webhooks/inbound"
          http_method = "POST"
        }
        status_url {
          address     = "https://example.com/webhooks/status"
          http_method = "POST"
        }
      }
    }

    rtc {
      webhooks {
        event_url {
          address     = "https://example.com/webhooks/rtc"
          http_method = "POST"
        }
      }
    }

    vbc {}
  }
}

# Output the application credentials
output "app_id" {
  description = "The application ID"
  value       = vonage_application.voice.id
}

output "private_key" {
  description = "The private key for JWT authentication"
  value       = vonage_application.voice.keys[0].private_key
  sensitive   = true
}
