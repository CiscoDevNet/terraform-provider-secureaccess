resource "secureaccess_traffic_steering_bypass_secure_access" "example" {
  destination                    = "example.com"
  description                    = "My Internal Domain"
  include_all_mobile_devices     = false
  include_all_virtual_appliances = false
  site_ids                       = [123]
}
