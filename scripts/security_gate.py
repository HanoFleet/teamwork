#!/usr/bin/env python3
"""R016: reproducible asset subgate. HTTP integration remains Phase 2.3.

--assets-only can pass only with all explicit runtime targets and live audits.
The full entry remains incomplete until Phase 2.3, and never labels that PASS.
"""
import argparse,json,os,shutil,subprocess,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
def run(args,cwd=ROOT):
    try:return subprocess.run(args,cwd=cwd,capture_output=True,timeout=900)
    except (OSError,subprocess.SubprocessError):return None
def main(argv=None):
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--assets-only',action='store_true');p.add_argument('--self-test',action='store_true');p.add_argument('--manifest',default=os.getenv('SECURITY_ASSET_MANIFEST'));a=p.parse_args(argv)
    if a.self_test:
        proc=run([sys.executable,'-m','unittest','discover','-s','tests/security','-p','test_secret_scan.py','-v'])
        if proc is None:return 2
        print(proc.stdout.decode('utf-8','replace'));print(proc.stderr.decode('utf-8','replace'),file=sys.stderr)
        print(json.dumps(dict(scope='synthetic-scanner-self-test-only',exit_code=proc.returncode)))
        return 0 if proc.returncode==0 else 1
    if not a.manifest:print(json.dumps(dict(status='ERROR',reason='asset_manifest_required',exit_code=2)));return 2
    scan=run([sys.executable,str(ROOT/'scripts/secret_scan.py'),'--manifest',a.manifest])
    if scan is None:print(json.dumps(dict(status='ERROR',reason='scanner_execution_failed')));return 2
    # Scanner output has already been redacted, unlike arbitrary subprocess errors.
    print(scan.stdout.decode('utf-8','replace'))
    if scan.returncode:return 1 if scan.returncode==1 else 2
    for rel in ['frontend','frontend/e2e']:
        npm=shutil.which('npm.cmd' if os.name=='nt' else 'npm')
        proc=run([npm or 'npm','audit','--package-lock-only','--ignore-scripts','--audit-level=high','--json','--registry=https://registry.npmjs.org'],ROOT/rel)
        try:
            if proc is None:raise ValueError()
            data=json.loads(proc.stdout);counts=data['metadata']['vulnerabilities']
            if not all(isinstance(counts[k],int) for k in ['high','critical']):raise ValueError()
            print(json.dumps(dict(stage='npm-audit',target=rel,exit_code=proc.returncode,counts=counts)))
            if counts['high'] or counts['critical']:return 1
            if proc.returncode:raise ValueError()
        except (ValueError,KeyError,TypeError):print(json.dumps(dict(status='ERROR',reason='npm_audit_incomplete',target=rel)));return 2
    go=run([sys.executable,str(ROOT/'scripts/govuln_check.py')])
    if go is None:print(json.dumps(dict(status='ERROR',reason='go_audit_execution_failed')));return 2
    print(go.stdout.decode('utf-8','replace'));print(go.stderr.decode('utf-8','replace'),file=sys.stderr)
    if go.returncode:return 1 if go.returncode==1 else 2
    if not a.assets_only:print(json.dumps(dict(status='PARTIAL',reason='use_make_check_security_for_complete_dynamic_gate',assets='PASS',exit_code=2)));return 2
    print(json.dumps(dict(status='PASS',scope='assets-only',exit_code=0)));return 0
if __name__=='__main__':sys.exit(main())
