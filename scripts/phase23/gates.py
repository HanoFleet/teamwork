"""Canonical local/CI dynamic gates. Every command must actually succeed."""
import datetime,hashlib,json,os,subprocess,sys,time
from pathlib import Path
from environment import ROOT,TMP,OUT,state,compose,load_env
import assets

def main():
    kind=sys.argv[1];assert kind in ['check','security']
    label='gate-'+kind+'-'+str(time.time_ns());folder=OUT/label;folder.mkdir();rows=[]
    if not (TMP/'state.json').exists():
        subprocess.run([sys.executable,'scripts/phase23/environment.py','prepare',label],cwd=ROOT,check=True)
        subprocess.run([sys.executable,'scripts/phase23/environment.py','up',label],cwd=ROOT,check=True)
    env=dict(os.environ,PYTHONIOENCODING='utf-8',PYTHONUTF8='1',GOTOOLCHAIN='go1.26.11',TEST_ENV_FILE=str(TMP/'phase23.env'),TEST_COMPOSE_PROJECT=state()['project'],VERIFY_REPORT_PATH=str(folder/'functional-verification.md'))
    env['GOCACHE']=str(TMP/'cache'/state()['project'])
    if os.name=='nt':env.update(GOMODCACHE=os.getenv('PHASE23_GOMODCACHE',str(ROOT/'reports/phase21.tmp/win-gomodcache')),GOVULNCHECK=os.getenv('GOVULNCHECK',str(ROOT/'reports/phase21.tmp/win-bin/govulncheck.exe')))
    files=subprocess.check_output(['git','ls-files','--cached','--others','--exclude-standard','-z','--','backend','frontend','scripts','tests','apitest','Makefile','.github/workflows/check.yml'],cwd=ROOT).decode().split('\0')
    source_hashes={p:hashlib.sha256((ROOT/p).read_bytes()).hexdigest() for p in files if p and (ROOT/p).is_file()}
    def step(name,cmd,cwd=ROOT,category='static'):
        start=time.monotonic();p=subprocess.run(cmd,cwd=cwd,env=env,capture_output=True,timeout=900);data=p.stdout+p.stderr
        for k,v in load_env().items():
            if len(v)>12 and any(x in k for x in ['PASSWORD','SECRET','API_KEY','RABBITMQ_URL']):data=data.replace(v.encode(),b'<redacted>')
        (folder/(name+'.log')).write_bytes(data);rows.append(dict(name=name,category=category,command=cmd,exit_code=p.returncode,seconds=round(time.monotonic()-start,3),log=name+'.log'));print(name,p.returncode,flush=True);sh=ROOT/'.git'/'shallow';print('DIAG',name,subprocess.run(['git','rev-parse','--is-shallow-repository'],cwd=ROOT,capture_output=True).stdout.decode().strip(),sh.exists() and (sh.stat().st_mtime,sh.stat().st_uid,sh.read_text()[:300]),flush=True)
        (folder/'results.json').write_text(json.dumps(dict(kind=kind,sha=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT).decode().strip(),application_sha=state()['sha'],source_sha256=source_hashes,steps=rows,passed=False),indent=2),encoding='utf-8')
        if p.returncode:raise SystemExit(p.returncode)
    py=sys.executable
    step('scanner-unit',[py,'-m','unittest','discover','-s','tests/security','-v'],'%s'%ROOT,'unit')
    step('case-structure',[py,'scripts/security_cases.py'])
    step('http-authz',[py,'scripts/phase23/http_cases.py',label+'-http'],category='HTTP/DB')
    if kind=='check':
        for n in ['spec_check','standards_check','layer_check','security_static']:step(n,[py,'scripts/'+n+'.py'])
        step('repository-secrets',[py,'scripts/secret_scan.py'],category='current/history/diff scan')
        step('strict',['npx.cmd' if os.name=='nt' else 'npx','-y','@fission-ai/openspec@1.15.0','validate','--all','--strict'])
        step('go-format',[py,'scripts/phase23/go_format.py'])
        step('latency-contract',[py,'tests/performance/latency_gate_contract.py'],category='unit')
        assert not (ROOT/'backend/internal/httpapi/zz_violation.go').exists()
        step('layer-mutation',[py,'scripts/mutation.py'],category='static-counterexample')
        step('go-unit',['go','test','-count=1','./...'],ROOT/'backend','unit');step('go-vet',['go','vet','./...'],ROOT/'backend')
        step('frontend-build',['docker','build','--target','build','--tag',state()['project']+'-check:'+label,'frontend'],category='build')
        step('full-api-async',[py,'scripts/verify.py'],category='HTTP/DB/async')
    step('nonce',[py,'scripts/phase23/nonce_cases.py',label+'-nonce'],category='HTTP/DB/concurrency')
    step('browser',[py,'scripts/phase23/browser.py',label+'-browser'],category='browser')
    if kind=='security':
        manifest=assets.main(TMP/label);print('DIAG after assets.main',subprocess.run(['git','rev-parse','--is-shallow-repository'],cwd=ROOT,capture_output=True).stdout.decode().strip(),flush=True)
        step('assets-audit',[py,'scripts/security_gate.py','--assets-only','--manifest',str(manifest)],category='assets/live-audit')
    result=json.loads((folder/'results.json').read_text());result['passed']=True;(folder/'results.json').write_text(json.dumps(result,indent=2),encoding='utf-8');print(json.dumps(dict(gate=kind,exit_code=0,evidence=str(folder))))
if __name__=='__main__':main()
