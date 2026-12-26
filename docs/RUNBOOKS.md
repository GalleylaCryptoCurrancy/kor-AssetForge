# Alert Runbooks

This document describes how to respond to Prometheus alerts for kor-AssetForge.

## General response
1. Acknowledge the alert in PagerDuty/Slack.
2. Confirm impact (user-facing errors, latency, or background job failures).
3. Check dashboards and recent deploys.
4. Mitigate first (rollback, scale, or feature-flag), then root-cause.
5. Resolve the alert and record follow-up actions.

## ServiceDown
**Trigger:** `up{job=~"kor-assetforge.*|assetforge.*"} == 0` for 2 minutes.

**Checks**
- `docker compose ps` / service health in the target environment.
- Backend logs: `docker compose logs backend --tail=200`.
- Health endpoint: `curl -f http://<host>:8080/health`.
- Recent deploy or config changes.

**Mitigation**
- Restart the unhealthy service.
- Roll back the last deployment if the outage started after a release.
- Verify DB/Redis dependencies are reachable.

## HighErrorRate
**Trigger:** >5% of HTTP responses are 5xx for 5 minutes.

**Checks**
- Inspect error logs and request IDs around alert start.
- Check `http_requests_total` by route/status in Prometheus.
- Verify database/Redis/Soroban RPC dependency health.

**Mitigation**
- Roll back recent release if correlated.
- Disable the failing feature path behind a flag if available.
- Scale backend replicas if errors are load-related.

## HighLatencyP95
**Trigger:** p95 `http_request_duration_seconds` > 1s for 5 minutes.

**Checks**
- Identify slow endpoints via request duration histogram by route.
- Check DB pool saturation, slow queries, and external RPC latency.
- Review CPU/memory saturation on the service host/pod.

**Mitigation**
- Scale service or DB resources.
- Apply query/index fix or enable caching for hot paths.
- Roll back performance-regressing change.

## DatabaseConnectionPoolExhaustion
**Trigger:** `db_pool_in_use_connections / db_pool_max_open_connections > 0.9` for 2 minutes.

**Checks**
- Confirm pool metrics and active DB sessions.
- Look for long-running queries or stuck transactions.
- Check for request spikes or connection leaks after deploy.

**Mitigation**
- Restart leaking workers/pods to free connections.
- Increase pool size cautiously (within DB limits).
- Kill blocking queries and deploy fix for leaks.

## DatabaseErrors
**Trigger:** `rate(db_errors_total[5m]) > 0.1` for 2 minutes.

**Checks**
- Inspect backend logs for DB error details.
- Verify DB connectivity, migrations, and credentials.
- Check disk/CPU/memory pressure on the DB.

**Mitigation**
- Restore DB connectivity or fail over to replica.
- Roll back migration causing errors.
- Reduce load and retry once DB is healthy.

## HighMemoryUsage
**Trigger:** process resident memory > 500MB for 5 minutes.

**Checks**
- Confirm trend in Prometheus/Grafana.
- Check for traffic spikes or leaks introduced in latest release.
- Capture heap/profile if environment supports it.

**Mitigation**
- Restart affected instance to recover.
- Roll back leak-introducing change.
- Raise memory limit and file a follow-up issue for leak fix.
