data "secureaccess_platform_instance_resources" "example" {
  platform_instance_id = 12345
  items = {
    "my-bucket" = {
    }
  }
}
