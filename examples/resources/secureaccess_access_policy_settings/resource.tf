resource "secureaccess_access_policy_settings" "example" {
  zta_user_reauthentication           = true
  zta_user_reauthentication_interval  = 485
  editing_session_duration            = 55
  editing_session_extension           = 6
  ips_profile_id                      = 654321
  internet_security_profile_id        = 15256616
  private_security_profile_id         = 15256616
  tenant_control_profile_id           = 1281818
  microsoft_365_compatibility         = true
  decryption_global                   = false
  decryption_disable_for_sources      = ["10.10.0.0/24"]
  log_decrypted_internet_destinations = true
  log_decrypted_private_resources     = true
}
