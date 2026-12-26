# Monitoring infrastructure for kor-AssetForge (Prometheus + Alertmanager)
# This is a reference stack for cloud/container deployments. Wire variables to your
# platform (ECS/Kubernetes/VM) and secret manager as appropriate.

terraform {
  required_version = ">= 1.5.0"
}

variable "environment" {
  type        = string
  description = "Deployment environment (staging/production)."
}

variable "slack_webhook_url" {
  type        = string
  sensitive   = true
  description = "Slack incoming webhook URL for alert notifications."
}

variable "pagerduty_routing_key" {
  type        = string
  sensitive   = true
  description = "PagerDuty Events API v2 routing key."
}

variable "backend_metrics_target" {
  type        = string
  description = "Scrape target for the backend metrics endpoint (host:port)."
  default     = "backend:8080"
}

locals {
  prometheus_config = yamlencode({
    global = {
      scrape_interval     = "15s"
      evaluation_interval = "30s"
    }
    rule_files = ["/etc/prometheus/alerts.yml"]
    alerting = {
      alertmanagers = [{ static_configs = [{ targets = ["alertmanager:9093"] }] }]
    }
    scrape_configs = [
      {
        job_name = "kor-assetforge-backend"
        metrics_path = "/metrics"
        static_configs = [{ targets = [var.backend_metrics_target], labels = { environment = var.environment } }]
      }
    ]
  })
}

# Platform-specific resources (Kubernetes manifests, ECS services, or VM config)
# should mount the following files:
# - monitoring/prometheus/alerts.yml          -> /etc/prometheus/alerts.yml
# - monitoring/alertmanager/config.yml        -> /etc/alertmanager/alertmanager.yml
# - rendered local.prometheus_config          -> /etc/prometheus/prometheus.yml
#
# Alertmanager must receive SLACK_WEBHOOK_URL and PAGERDUTY_ROUTING_KEY from a secret store.
output "prometheus_config" {
  value       = local.prometheus_config
  description = "Rendered Prometheus configuration."
}

output "alertmanager_env" {
  value = {
    SLACK_WEBHOOK_URL     = "set-from-secret-manager"
    PAGERDUTY_ROUTING_KEY = "set-from-secret-manager"
  }
  description = "Required Alertmanager environment variables (supply via secrets)."
  sensitive   = true
}
