resource "secureaccess_do_not_decrypt_list" "example" {
  name = "my_do_not_decrypt_list"
  destinations = [
    {
      destination = "example.com"
      description = "This is a description of the destination."
    }
  ]
  applications = [
    {
      id = 986307
    }
  ]
  content_categories = [
    {
      id = 72
    }
  ]
}
