resource "flashduty_monitor_datasource" "prometheus" {
  type_ident        = "prometheus"
  name              = "terraform-prometheus"
  note              = "Managed by Terraform"
  address           = "http://prometheus.example.com:9090"
  edge_cluster_name = "default"

  payload = jsonencode({
    prometheus = {
      basic_auth_enabled  = false
      basic_auth_username = ""
      basic_auth_password = ""
      headers             = []
      params              = []
    }
    tls_skip_verify = true
  })
}
