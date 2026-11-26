# Phase 3.3 monitoring

Use only with a fresh synthetic-data Compose project. From repository root combine
`docker-compose.yml` and `monitoring/compose.yml`. Do not reuse production volumes.
No monitoring service publishes host ports. Inspect through an internal HTTP client
or an authenticated browser tunnel confined to the test environment; application
web does not proxy metrics or Grafana. Grafana uses a separate operations account,
anonymous access and sign-up are disabled. Credentials are runtime-only.

Required runtime inputs: `METRICS_TOKEN`, `METRICS_TOKEN_FILE` (same token as a
read-only file), `GRAFANA_ADMIN_USER`, `GRAFANA_ADMIN_PASSWORD`, plus the existing
application/RabbitMQ variables. Do not save them in evidence. The collector calls
`api:9091/metrics` using Bearer authentication every 5 seconds.

The dashboard is provisioned from `dashboards/skills.json`, source uid `prometheus`:

| Panel | Definition and source |
| --- | --- |
| Skill terminal calls (5m) | Sum of actual durable counter endpoint differences over 5 minutes by skill (counter minus counter offset 5m; no edge extrapolation). Accepted/running/retry attempts do not count. |
| Skill failure and denied rate (5m) | (failure + denied endpoint differences) / all terminal endpoint differences by skill over 5 minutes. Zero traffic is no data; no invented 0%. |
| HTTP P95 seconds and broker queue depth | `histogram_quantile(0.95, sum by (le,route)(rate(...[5m])))` in seconds alongside actual RabbitMQ ready/unacked gauges. Queue series are masked when broker_up is 0, displaying unknown. No P95 performance SLO is introduced. |

IDs, user/class IDs and raw URL paths are never metric labels. Only bounded skill,
status and registered route templates are permitted. Request and task correlation
remain in authorized audit storage.

`alerts.yml` evaluates every 5 seconds: at least 100 terminals in 5 minutes AND
(failure+denied)/all > 1%, continuously for 5 minutes. Zero traffic and exactly 1%
do not fire. Alertmanager groups by alertname/skill, waits 1 second, checks group
updates every 5 seconds, repeats after 1 hour, and sends recovery. The only receiver
is `http://receiver:8080/alerts` in this project. Receiver stores a durable sanitized
receipt only after parsing actual HTTP input; it records UTC receive time and
payload hash plus event fingerprint/status/times, and rejects invalid payloads.
It never logs arbitrary headers or body. Internal receipts are not evidence of
external delivery or a human receiving a notification. The external delivery task
remains open until its separately authorized target confirms receipt.

Preflight: `python tests/observability/monitoring_preflight.py` saves actual commands,
exit codes, output and image identities in the current Phase 3.3 report directory.
Rule unit tests are technical simulations, not actual business-driven alert proof.
Do not mark the business alert scenario PASS using unit tests or manually injected
Alertmanager alerts.

Prometheus 3.5.0 and Alertmanager 0.28.1 use official Quay distributions, Apache-2.0.
Official source: https://prometheus.io/docs/prometheus/latest/installation/ .
Grafana OSS 12.0.0 uses AGPLv3; official binary/version/checksum source:
https://grafana.com/grafana/download/12.0.0?edition=oss .
The isolated free OSS deployment creates no paid account or external notification.
These fixed versions are frozen test inputs, not a claim of current security audit
approval; new dependency scanning remains part of full acceptance.

Docker Hub was unreachable during preparation. The official OSS Linux archive is
used as an equivalent local package in `grafana.Dockerfile`, based on the pinned
cached Python slim image. Download the archive to ignored
`.runtime/phase33-tools/grafana-verified.tar.gz`, verify its SHA256 against the
official download page, then run:

```sh
docker build --pull=false -f monitoring/grafana.Dockerfile -t campusclaw-phase33-grafana:12.0.0 .runtime/phase33-tools
```

The Dockerfile independently verifies SHA256
`b5f15e29cb815c24eaf631ebaab1729608d9c44606bdef24e5248ccbeba2e95e`.
The upstream archive includes its license; no third-party redistribution site is
used. Record the resulting local image ID alongside this source SHA.
