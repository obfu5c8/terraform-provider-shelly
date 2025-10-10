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
  hostname = "10.66.202.207"
}


resource "shelly_mqtt" "foo" {
  device = data.shelly_device.foo
  enabled = true

  client_id = data.shelly_device.foo.mac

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

