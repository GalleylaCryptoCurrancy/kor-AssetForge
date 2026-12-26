# Monitoring and Alerting

kor-AssetForge exposes Prometheus metrics from the backend and ships alert rules for critical service conditions.

## Components
- **Metrics endpoint:** backend `/metrics` (Prometheus format).
- **Prometheus rules:** `monitoring/prometheus/alerts.yml` (canonical) and `monitoring/prometheus-rules.yml` (compatibility copy).
- **Alertmanager routing:** `monitoring/alertmanager/config.yml`.
- **Dashboards:** `monitoring/grafana-dashboard.json`.
- **Runbooks:** `docs/RUNBOOKS.md`.

## Metrics used by alerts
- `up` (service health / scrape target)
- `http_requests_total{status}`
- `http_request_duration_seconds_bucket`
- `db_pool_in_use_connections`, `db_pool_max_open_connections`
- `db_errors_total`
- `process_resident_memory_bytes`

## Alert rules
| Alert | Condition | Severity |
|---|---|---|
| ServiceDown | `up == 0` for 2m | critical |
| HighErrorRate | 5xx ratio > 5% for 5m | critical |
| HighLatencyP95 | p95 request latency > 1s for 5m | warning |
| DatabaseConnectionPoolExhaustion | pool in-use/max > 90% for 2m | critical |
| DatabaseErrors | db error rate > 0.1/s for 2m | critical |
| HighMemoryUsage | resident memory > 500MB for 5m | warning |

## Alert routing
`monitoring/alertmanager/config.yml` routes:
- `severity=critical` -> PagerDuty (`pagerduty-critical`) and also Slack.
- `severity=warning` (and all other alerts) -> Slack (`default-slack`).

Set these environment variables in the Alertmanager runtime:
- `SLACK_WEBHOOK_URL` - Slack incoming webhook URL.
- `PAGERDUTY_ROUTING_KEY` - PagerDuty Events API v2 routing key.

## Local / staging setup
1. Run the backend and ensure `GET /metrics` responds.
2. Configure Prometheus to scrape the backend and load `monitoring/prometheus/alerts.yml`.
3. Run Alertmanager with `monitoring/alertmanager/config.yml` and the env vars above.
4. Point Prometheus `alerting.alertmanagers` at the Alertmanager instance.

Example Prometheus snippet:
```yaml
rule_files:
  - /etc/prometheus/alerts.yml

scrape_configs:
  - job_name: kor-assetforge-backend
    static_configs:
      - targets: ['backend:8080']

alerting:
  alertmanagers:
    - static_configs:
        - targets: ['alertmanager:9093']
```

## Testing alerts
- **Rule syntax:** `promtool check rules monitoring/prometheus/alerts.yml`
- **Config syntax:** `amtool check-config monitoring/alertmanager/config.yml` (or `promtool check config` for Prometheus config).
- **Fire a test alert:** send a manual alert to Alertmanager:
  ```bash
  amtool alert add ServiceDown severity=critical service=kor-assetforge \
    --annotation=summary='Test alert' --annotation=runbook='docs/RUNBOOKS.md#servicedown' \
    --alertmanager.url=http://localhost:9093
  ```
- **End-to-end:** stop the backend to trigger `ServiceDown`, or run a load test that returns 5xx to trigger `HighErrorRate`.

## Ownership
- Primary: backend/on-call.
- Escalation: PagerDuty service configured by `PAGERDUTY_ROUTING_KEY`.
