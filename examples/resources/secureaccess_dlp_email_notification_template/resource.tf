resource "secureaccess_dlp_email_notification_template" "example" {
  name         = "my_dlp_email_notification_template"
  subject      = "ATTENTION REQUIRED: Data security violation"
  body_html    = "<p>Data security violation detected on {detectedTimestamp}, violation ID: {eventId}.</p>"
  realtime_dlp = true
  saas_api_dlp = false
}
