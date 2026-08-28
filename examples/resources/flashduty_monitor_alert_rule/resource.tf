resource "flashduty_monitor_alert_rule" "example" {
  folder_id    = 12345
  name         = "terraform-cpu-alert"
  ds_type      = "prometheus"
  ds_list      = ["*"]
  enabled      = true
  cron_pattern = "0 */5 * * * *"
  timezone     = "UTC"

  labels      = jsonencode({ service = "checkout" })
  annotations = jsonencode({ runbook = "https://example.com/runbooks/cpu" })

  rule_configs = jsonencode({
    queries = [
      {
        name         = "A"
        expr         = "up"
        args         = {}
        label_fields = []
        value_fields = []
      }
    ]
    check_threshold = {
      enabled              = true
      alerting_check_times = 1
      recovery_check_times = 1
      push_recovery_event  = true
      critical             = "$A > 0"
      warning              = ""
      info                 = ""
      recovery = {
        mode         = "invert"
        condition    = ""
        value_fields = []
        args         = {}
      }
    }
  })

  description_type = "markdown"
  description      = "Managed by Terraform"
  repeat_interval  = 0
  repeat_total     = 0
}
