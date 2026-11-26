"""Run real locked Playwright; sanitize trace, never publish raw auth records."""
import hashlib,json,os,subprocess,sys,time,zipfile
from environment import ROOT,OUT,TMP,state,load_env
def clean(node,known):
    if isinstance(node,dict):
        if str(node.get('name','')).lower() in ['cookie','set-cookie','authorization']:node=dict(node,value='<redacted>')
        return {k:('<redacted>' if k.lower() in ['password','token','csrf_token','nonce','cookies','cookie','authorization','set-cookie'] else clean(v,known)) for k,v in node.items()}
    if isinstance(node,list):return [clean(x,known) for x in node]
    if isinstance(node,str):
        for v in known:node=node.replace(v,'<redacted>')
    return node
def main(label):
    output=OUT/label;output.mkdir(exist_ok=True);raw=TMP/(label+'-raw.zip');env=load_env();known=[v for k,v in env.items() if len(v)>12 and any(x in k for x in ['PASSWORD','SECRET','API_KEY','RABBITMQ_URL'])]
    process_env=dict(os.environ,E2E_BASE_URL=f"http://127.0.0.1:{state()['port']}",E2E_TEACHER_PASSWORD=env['SEED_TEACHER_PASSWORD'],E2E_STUDENT_PASSWORD=env['SEED_STUDENT_A_PASSWORD'],PLAYWRIGHT_CHANNEL=os.getenv('PLAYWRIGHT_CHANNEL','chrome' if os.name=='nt' else ''),PHASE23_REPORT_DIR=str(output),PHASE23_TRACE_TEMP=str(raw),PHASE23_E2E_OUTPUT=str(TMP/(label+'-results')),PHASE23_MANUAL_TRACE='1')
    cmd=['npx.cmd' if os.name=='nt' else 'npx','playwright','test','xss-materials.spec.ts','--reporter=line','--workers=1'];start=time.monotonic();p=subprocess.run(cmd,cwd=ROOT/'frontend/e2e',env=process_env,capture_output=True,timeout=180)
    data=p.stdout+p.stderr
    for v in known:data=data.replace(v.encode(),b'<redacted>')
    (output/'playwright.log').write_bytes(data)
    result=dict(command=cmd,exit_code=p.returncode,seconds=round(time.monotonic()-start,3),application_sha=state()['sha'],test_sha256=hashlib.sha256((ROOT/'frontend/e2e/xss-materials.spec.ts').read_bytes()).hexdigest(),raw_trace='ignored local tmp only',sanitized_trace=False)
    if p.returncode==0:
        with zipfile.ZipFile(raw) as source,zipfile.ZipFile(output/'trace.zip','w',zipfile.ZIP_DEFLATED) as target:
            for name in source.namelist():
                content=source.read(name)
                try:content=('\n'.join(json.dumps(clean(json.loads(line),known),ensure_ascii=False) for line in content.decode('utf-8').splitlines())+'\n').encode()
                except (UnicodeDecodeError,ValueError):
                    for v in known:content=content.replace(v.encode(),b'<redacted>')
                assert all(v.encode() not in content for v in known)
                target.writestr(name,content)
        result['sanitized_trace']=True
    (output/'result.json').write_text(json.dumps(result,indent=2),encoding='utf-8');print(json.dumps(result));sys.exit(p.returncode)
if __name__=='__main__':main(sys.argv[1] if len(sys.argv)>1 else 'unit-b-browser')
