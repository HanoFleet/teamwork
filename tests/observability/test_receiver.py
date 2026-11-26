"""Receiver HTTP prevalidation only, not Alertmanager or external delivery."""
import importlib.util
import json
import tempfile
import threading
import unittest
from pathlib import Path
from urllib.error import HTTPError
from urllib.request import Request, urlopen

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('receiver', ROOT / 'monitoring/receiver.py')
receiver = importlib.util.module_from_spec(spec)
spec.loader.exec_module(receiver)


class ReceiverTest(unittest.TestCase):
    def test_received_firing_and_recovery_are_persisted(self):
        with tempfile.TemporaryDirectory() as directory:
            receiver.DEST = Path(directory) / 'received.jsonl'
            server = receiver.ThreadingHTTPServer(('127.0.0.1', 0), receiver.Handler)
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                url = 'http://127.0.0.1:%d/alerts' % server.server_port
                for status in ('firing', 'resolved'):
                    payload = dict(status=status, alerts=[dict(status=status,
                        labels=dict(alertname='SkillErrorRateHigh', skill='guide'),
                        annotations=dict(dashboard='http://grafana:3000/d/campusclaw-skills/skills'),
                        fingerprint='0123456789abcdef',
                        startsAt='2026-11-25T00:00:00Z', endsAt='2026-11-25T00:01:00Z')])
                    with urlopen(Request(url, data=json.dumps(payload).encode(),
                                         headers={'Content-Type': 'application/json'})) as response:
                        self.assertEqual(response.status, 200)
                        self.assertIn('payload_sha256', json.load(response))
                lines = [json.loads(line) for line in receiver.DEST.read_text().splitlines()]
                self.assertEqual([line['status'] for line in lines], ['firing', 'resolved'])
                self.assertTrue(all(line['delivery_scope'] == 'isolated_internal_http' for line in lines))
                with self.assertRaises(HTTPError) as caught:
                    urlopen(Request(url, data=b'{"status":"invalid"}'))
                self.assertEqual(caught.exception.code, 400)
                payload['alerts'][0]['annotations']['dashboard'] = 'http://invalid.test/'
                with self.assertRaises(HTTPError) as invalid_dashboard:
                    urlopen(Request(url, data=json.dumps(payload).encode()))
                self.assertEqual(invalid_dashboard.exception.code, 400)
                self.assertEqual(len(receiver.DEST.read_text().splitlines()), 2)
            finally:
                server.shutdown()
                server.server_close()
                thread.join()


if __name__ == '__main__':
    unittest.main()
