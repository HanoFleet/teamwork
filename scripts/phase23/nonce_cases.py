"""R011 real Cookie nonce lifecycle, concurrency, rollback and dependency tests."""
import concurrent.futures,hashlib,json,re,subprocess,sys,time,urllib.parse
from environment import ROOT,OUT,state,mysql,compose,run
from http_cases import Client

ROWS=[]
def check(name,condition,**evidence):
    ROWS.append(dict(name=name,passed=bool(condition),**evidence));assert condition,name
def issue(c,path='/api/skills/grade'):
    code,data,h,_=c.call('GET','/api/csrf-nonce?'+urllib.parse.urlencode(dict(method='PATCH',path=path)),headers={'X-CSRF-Token':c.csrf})
    check('nonce issued',code==200 and re.fullmatch('[0-9a-f]{64}',data.get('nonce','')) and data['expires_in']==60 and h.get('Cache-Control')=='no-store',status=code,ttl=data.get('expires_in'))
    return data['nonce']
def snap():
    return dict(config=mysql('SELECT id,HEX(description),enabled,updated_at FROM skills ORDER BY id; SELECT id,class_id,HEX(name),HEX(system_prompt),enabled,updated_at FROM assistants ORDER BY id;'),consumed=mysql('SELECT COUNT(*) FROM csrf_nonces WHERE consumed_at IS NOT NULL;'),success=mysql("SELECT COUNT(*) FROM audit_logs WHERE operation='config.change' AND result_status='success';"))
def patch(c,nonce=None,path='/api/skills/grade',payload=None,headers=None):
    h=dict(headers or {})
    if nonce is not None:h['X-CSRF-Nonce']=nonce
    return c.call('PATCH',path,payload or ({'name':'phase23-nonce-'+str(time.time_ns())} if '/assistants/' in path else dict(description='phase23-nonce-'+str(time.time_ns()))),h)
def no_change(name,c,nonce=None,headers=None,path='/api/skills/grade',expected=403):
    before=snap();code,body,_,_=patch(c,nonce,path,headers=headers);after=snap();check(name,code==expected and before==after,status=code,response=body,db_before=before,db_after=after)
def main(label):
    folder=OUT/label;folder.mkdir(exist_ok=True);completed=False;started=time.monotonic()
    try:
        c=Client().login('teacher_a','SEED_TEACHER_PASSWORD')
        no_change('missing nonce',c)
        no_change('invalid nonce',c,'0'*64)
        value=issue(c);before=snap();code,body,_,_=patch(c,value);after=snap();check('successful write atomic consumption and audit',code==200 and before['config']!=after['config'] and int(after['consumed'])==int(before['consumed'])+1 and int(after['success'])==int(before['success'])+1,status=code,db_before=before,db_after=after)
        no_change('sequential replay denied',c,value)
        value=issue(c);before=snap()
        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:codes=list(pool.map(lambda _:patch(c,value)[0],range(2)))
        after=snap();check('concurrent replay exactly one commit',sorted(codes)==[200,403] and int(after['consumed'])==int(before['consumed'])+1 and int(after['success'])==int(before['success'])+1,statuses=codes,db_before=before,db_after=after)
        value=issue(c);no_change('evil Origin actual PATCH rejected',c,value,headers={'Origin':'http://evil.example'})
        aid=int(mysql("SELECT a.id FROM assistants a JOIN classes c ON a.class_id=c.id WHERE c.name='A' LIMIT 1;"));no_change('wrong resource binding',c,value,path=f'/api/assistants/{aid}')
        # Separate real teacher identity, same global skill, copied seed hash only.
        mysql("INSERT IGNORE INTO users (username,password_hash,role,class_id) SELECT 'phase23_teacher_b',u.password_hash,'teacher',c.id FROM users u JOIN classes c ON c.name='B' WHERE u.username='teacher_a';")
        other=Client().login('phase23_teacher_b','SEED_TEACHER_PASSWORD');no_change('cross-user nonce rejected',other,value)
        newer=Client().login('teacher_a','SEED_TEACHER_PASSWORD');no_change('cross-session old nonce rejected',newer,value);c=newer
        value=issue(c);digest=hashlib.sha256(value.encode()).hexdigest();check('DB lifetime exactly60',mysql(f"SELECT TIMESTAMPDIFF(SECOND,created_at,expires_at) FROM csrf_nonces WHERE nonce_hash='{digest}';")=='60')
        mysql(f"UPDATE csrf_nonces SET expires_at=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 1 SECOND) WHERE nonce_hash='{digest}';");no_change('expired nonce rejected',c,value)
        value=issue(c);before=snap();code,_,_,_=patch(c,value,payload=dict(name=''));check('invalid body does not consume',code==400 and snap()==before,status=code)
        value=issue(c)  # fresh TTL: the preceding checks can exceed 60s on a loaded runner
        # Force actual write failure after consumption; rollback must restore it.
        mysql("CREATE TRIGGER phase23_reject_update BEFORE UPDATE ON skills FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='phase23 rollback control';",root=True)
        try:
            before=snap();code,_,_,_=patch(c,value);check('DB write exception rolls back config consumption audit',code==503 and snap()==before,status=code,db_before=before,db_after=snap())
        finally:mysql('DROP TRIGGER IF EXISTS phase23_reject_update;',root=True)
        code,_,_,_=patch(c,value);check('same nonce succeeds after rollback recovery',code==200,status=code)
        value=issue(c);before=snap();p=run(compose()+['stop','db'],timeout=60);check('owned DB stopped',p.returncode==0)
        try:code,_,_,_=patch(c,value);check('DB unreachable actual PATCH503',code==503,status=code)
        finally:
            p=run(compose()+['start','db'],timeout=60);check('owned DB restarted',p.returncode==0)
            ready=False
            for _ in range(30):
                try:
                    if c.call('GET','/ready')[0]==200:ready=True;break
                except Exception:pass
                time.sleep(1)
            check('owned dependencies recovered before TTL',ready)
        check('DB outage did not consume nonce',snap()==before,db_before=before,db_after=snap());code,_,_,_=patch(c,value);check('nonce reusable after outage recovery',code==200,status=code)
        # Isolate capacity fixture by expiring only this test user's pending values.
        mysql("UPDATE csrf_nonces n JOIN sessions s ON s.id=n.session_id JOIN users u ON u.id=s.user_id SET n.expires_at=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 1 SECOND) WHERE u.username='teacher_a' AND n.consumed_at IS NULL;")
        for _ in range(20):issue(c)
        code,body,_,_=c.call('GET','/api/csrf-nonce?method=PATCH&path=/api/skills/grade',headers={'X-CSRF-Token':c.csrf});check('21st issuance blocked',code==429 and body.get('error')=='rate_limited',status=code)
        completed=True
    finally:
        # Audit FK retains the fixture identity; revoke only its sessions.
        mysql("DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username='phase23_teacher_b');")
        (folder/'nonce-results.json').write_text(json.dumps(dict(sha=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT).decode().strip(),application_sha=state()['sha'],seconds=round(time.monotonic()-started,3),completed=completed,passed=completed and all(x['passed'] for x in ROWS),assertions=ROWS),ensure_ascii=False,indent=2),encoding='utf-8');print(json.dumps(dict(completed=completed,assertions=len(ROWS),passed=completed and all(x['passed'] for x in ROWS))))
if __name__=='__main__':main(sys.argv[1] if len(sys.argv)>1 else 'unit-b-nonce-dev')
