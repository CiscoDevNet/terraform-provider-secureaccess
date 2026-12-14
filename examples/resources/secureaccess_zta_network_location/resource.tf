resource "secureaccess_zta_network_location" "example" {
  name = "my zta network location"
  egress_addresses = [
    {
      source_type    = "manual"
      manual_address = "203.0.113.0/24"
    }
  ]
  egress_exclusions = [
    {
      source_type    = "manual"
      manual_address = "203.0.113.200"
    }
  ]
  private_subnet_addresses = [
    {
      source_type    = "manual"
      manual_address = "10.10.0.0/16"
    }
  ]
}
