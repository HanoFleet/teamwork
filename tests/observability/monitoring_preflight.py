"""Record actual tool validation and image identities; no business PASS claims."""
import json
import subprocess
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / 'reports/remediation-batch03/phase-3.3/monitoring'
OUT = OUT / datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%S%fZ')
OUT.mkdir(parents=True, exist_ok=False)
mount = str(ROOT).replace('\\', '/') + ':/work:ro'
commands = {
    'rules-check': ['docker', 'run', '--rm', '--entrypoint', '/bin/promtool', '-v', mount, '-w', '/work', 'quay.io/prometheus/prometheus:v3.5.0', 'check', 'rules', 'monitoring/alerts.yml'],
    'rules-test': ['docker', 'run', '--rm', '--entrypoint', '/bin/promtool', '-v', mount, '-w', '/work', 'quay.io/prometheus/prometheus:v3.5.0', 'test', 'rules', 'tests/observability/alert-rules.test.yml'],
    'alertmanager-check': ['docker', 'run', '--rm', '--entrypoint', '/bin/amtool', '-v', mount, 'quay.io/prometheus/alertmanager:v0.28.1', 'check-config', '/work/monitoring/alertmanager.yml'],
    'receiver-http': ['python', 'tests/observability/test_receiver.py'],
    'images': ['docker', 'image', 'inspect', 'quay.io/prometheus/prometheus:v3.5.0', 'quay.io/prometheus/alertmanager:v0.28.1', 'python:3.12-slim', 'rabbitmq:3.13-alpine', '--format', '{{json .RepoDigests}} {{json .Config.Labels}}'],
}
results = []
for name, command in commands.items():
    started = datetime.now(timezone.utc).isoformat()
    process = subprocess.run(command, cwd=ROOT, capture_output=True, encoding='utf-8', errors='replace')
    record = dict(command=command, started_at=started, ended_at=datetime.now(timezone.utc).isoformat(), exit_code=process.returncode, stdout=process.stdout, stderr=process.stderr)
    (OUT / (name + '.json')).write_text(json.dumps(record, indent=2), encoding='utf-8')
    results.append(dict(name=name, exit_code=process.returncode))
print(json.dumps(results))
raise SystemExit(1 if any(item['exit_code'] for item in results) else 0)
