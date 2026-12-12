resource "secureaccess_security_profile" "example" {
  name                     = "my_security_profile"
  type                     = "internet"
  threat_category_id       = 123456
  content_category_list_id = 234567
  notification_page_id     = 345678
  single_sign_on           = true
  decryption               = "enabled"
  do_not_decrypt_list_id   = 567890
  safe_search              = true
  file_inspection          = true
  malware_analytics        = true
  blocked_file_type_ids    = [16]
  ai_semantic_inspection   = true
}
