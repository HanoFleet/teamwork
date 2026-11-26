#!/usr/bin/env python3
"""R015: live pinned Go audit, never accepts a historical snapshot as current."""
import json,os,shutil,subprocess,sys,urllib.request
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
def main():
    env=dict(os.environ,GOTOOLCHAIN='go1.26.11',GOFLAGS='-mod=readonly',GOOS='linux',GOARCH='amd64',GOPROXY=os.getenv('GOPROXY','https://goproxy.cn,direct'),GOSUMDB='sum.golang.org')
    tool=os.getenv('GOVULNCHECK') or shutil.which('govulncheck')
    if not tool:print(json.dumps(dict(status='ERROR',reason='pinned_scanner_missing',exit_code=2)));return 2
    try:
        version=subprocess.run([tool,'-version'],capture_output=True,timeout=60,env=env)
        if version.returncode or b'govulncheck@v1.9.0' not in version.stdout or b'Go: go1.26.11' not in version.stdout:raise ValueError('tool_version_mismatch')
        with urllib.request.urlopen('https://vuln.go.dev/index/db.json',timeout=30) as response:
            if response.status!=200:raise ValueError('db_not_available')
            database=json.load(response)
        print(json.dumps(dict(stage='version',details=version.stdout.decode('utf-8','replace'),database=database)))
        proc=subprocess.run([tool,'./...'],cwd=ROOT/'backend',env=env,capture_output=True,timeout=600)
        print(proc.stdout.decode('utf-8','replace'));print(proc.stderr.decode('utf-8','replace'),file=sys.stderr)
        if proc.returncode:print(json.dumps(dict(status='FAIL',reason='scanner_nonzero',exit_code=1)));return 1
        if b'No vulnerabilities found.' not in proc.stdout:raise ValueError('no_completed_clean_result')
        print(json.dumps(dict(status='PASS',exit_code=0)));return 0
    except (OSError,ValueError,subprocess.SubprocessError):
        print(json.dumps(dict(status='ERROR',reason='live_audit_incomplete',exit_code=2)));return 2
if __name__=='__main__':sys.exit(main())
