terraform {
  required_providers {
    shelly = {
      source  = "obfu5c8/shelly"
      version = "0.0.1"
    }
  }
}

provider "shelly" {}


///////////////////////////////////////////////////////


data "shelly_device" "foo" {
  hostname = "192.168.33.44"
}


resource "shelly_script" "foo_123" {
  device = data.shelly_device.foo

  name    = "My Terraform Script"
  enabled = true
  started = true
  code    = <<EOT
        console.log("Terraform was here!")
    EOT
}

