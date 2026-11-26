"""Isolated synthetic Alertmanager receiver; never evidence of external delivery."""
import hashlib
import json
import os
import threading
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

LOCK = threading.Lock()
DEST = Path(os.environ.get('RECEIVER_EVIDENCE', '/evidence/received.jsonl'))


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass  # Never print URLs, headers or arbitrary incoming body.

    def do_POST(self):
        if self.path != '/alerts':
            self.send_error(404)
            return
        try:
            size = int(self.headers.get('Content-Length', '0'))
            if not 0 < size <= 65536:
                raise ValueError('size')
            raw = self.rfile.read(size)
            message = json.loads(raw)
            if not isinstance(message, dict):
                raise ValueError('message')
            if message.get('status') not in ('firing', 'resolved'):
                raise ValueError('status')
            alerts = message['alerts']
            if not isinstance(alerts, list) or not 1 <= len(alerts) <= 50:
                raise ValueError('alerts')
            safe = []
            for alert in alerts:
                if not isinstance(alert, dict):
                    raise ValueError('alert')
                labels = alert['labels']
                if not isinstance(labels, dict):
                    raise ValueError('labels')
                if labels.get('alertname') != 'SkillErrorRateHigh' or labels.get('skill') not in ('grade', 'guide', 'explain'):
                    raise ValueError('labels')
                if alert.get('status') not in ('firing', 'resolved'):
                    raise ValueError('status')
                fingerprint = alert['fingerprint']
                if len(fingerprint) != 16 or any(c not in '0123456789abcdef' for c in fingerprint):
                    raise ValueError('fingerprint')
                for key in ('startsAt', 'endsAt'):
                    datetime.fromisoformat(alert[key].replace('Z', '+00:00'))
                safe.append({key: alert[key] for key in ('status', 'fingerprint', 'startsAt', 'endsAt')})
                safe[-1]['skill'] = labels['skill']
                dashboard = alert['annotations']['dashboard']
                if dashboard != 'http://grafana:3000/d/campusclaw-skills/skills':
                    raise ValueError('dashboard')
                safe[-1]['dashboard'] = dashboard
            record = dict(received_at=datetime.now(timezone.utc).isoformat(),
                          payload_sha256=hashlib.sha256(raw).hexdigest(),
                          status=message['status'], alerts=safe,
                          delivery_scope='isolated_internal_http')
            DEST.parent.mkdir(parents=True, exist_ok=True)
            with LOCK, DEST.open('a', encoding='utf-8') as output:
                output.write(json.dumps(record, separators=(',', ':')) + '\n')
                output.flush()
                os.fsync(output.fileno())
        except (ValueError, KeyError, TypeError, OSError):
            self.send_error(400)
            return
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.end_headers()
        self.wfile.write(json.dumps({'received_at': record['received_at'],
                                    'payload_sha256': record['payload_sha256']}).encode())


if __name__ == '__main__':
    ThreadingHTTPServer(('0.0.0.0', 8080), Handler).serve_forever()
