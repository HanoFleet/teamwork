"""R005-R009/R012/R028 dynamic HTTP and database assertions.

No login response, Cookie, Bearer or CSRF values are persisted.
"""
import datetime,hashlib,json,re,subprocess,sys,time,urllib.error,urllib.parse,urllib.request
from http.cookiejar import CookieJar
from pathlib import Path
from environment import ROOT,OUT,load_env,state,mysql
ROWS=[]
CASES=json.loads((ROOT/'apitest/cases/api/search/POST/case.json').read_text(encoding='utf-8'))
class Client:
    def __init__(self):self.op=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(CookieJar()));self.csrf=''
    def call(self,method,path,payload=None,headers=None):
        h=dict(headers or {});data=json.dumps(payload).encode() if isinstance(payload,dict) else payload
        if isinstance(payload,dict):h.setdefault('Content-Type','application/json')
        if self.csrf and method in ['POST','PATCH','DELETE','PUT']:h.setdefault('X-CSRF-Token',self.csrf)
        req=urllib.request.Request(f"http://127.0.0.1:{state()['port']}"+path,data=data,headers=h,method=method)
        try:r=self.op.open(req,timeout=30)
        except urllib.error.HTTPError as e:r=e
        raw=r.read();parsed=json.loads(raw) if raw and 'json' in r.headers.get('Content-Type','') else raw.decode('utf-8','replace')
        return r.status,parsed,r.headers,raw
    def login(self,username,key):
        code,data,headers,_=self.call('POST','/api/login',dict(username=username,password=load_env()[key]));assert code==200,'login failed'
        self.csrf=data['csrf_token'];assert 'HttpOnly' in headers['Set-Cookie'] and 'SameSite=Lax' in headers['Set-Cookie'];return self
def check(name,condition,**evidence):
    ROWS.append(dict(name=name,passed=bool(condition),**evidence))
    if not condition:raise AssertionError(name)
def run_a(label):
    folder=OUT/label;folder.mkdir(exist_ok=True);start=time.monotonic()
    try:
        a=Client().login('student_a1','SEED_STUDENT_A_PASSWORD');b=Client().login('student_b1','SEED_STUDENT_B_PASSWORD');teacher=Client().login('teacher_a','SEED_TEACHER_PASSWORD');anon=Client()
        source=(ROOT/'backend/internal/httpapi/server.go').read_text(encoding='utf-8')
        routes=re.findall(r'HandleFunc\("(GET|POST|PATCH|DELETE|PUT) (/api/[^" ]+)',source)
        for method,path in routes:
            if path=='/api/login':continue
            path=re.sub(r'\{[^}]+\}','999999001',path);code,data,_,_=anon.call(method,path,{ } if method!='GET' else None)
            check('SEC-01 '+method+' '+path,code==401,status=code,expected=401)
        aid,bid=map(int,mysql("SELECT MIN(CASE WHEN c.name='A' THEN m.id END),MIN(CASE WHEN c.name='B' THEN m.id END) FROM materials m JOIN classes c ON c.id=m.class_id;").split())
        code,_,_,_=a.call('GET',f'/api/materials/{aid}');check('same-class material',code==200,status=code)
        denied=a.call('GET',f'/api/materials/{bid}');missing=a.call('GET','/api/materials/999999001')
        check('SEC-02 cross-class same-shaped 404',denied[0]==missing[0]==404 and denied[3]==missing[3],cross_status=denied[0],missing_status=missing[0],body=denied[1])
        for mode in ['keyword','vector','hybrid']:
            code,data,_,_=a.call('POST','/api/search',dict(query='牛顿',mode=mode));check('SEC-02 '+mode+' cross-class empty',code==200 and data['hits']==[],status=code,hits=data.get('hits'))
        injection=CASES['payload']
        check('teacher SQLi input contract',injection=="' OR '1'='1")
        for query in [injection,'%','_']:
            for method,path,payload in [('GET','/api/materials?q='+urllib.parse.quote(query),None),('POST','/api/search',dict(query=query,mode='keyword'))]:
                code,data,_,raw=a.call(method,path,payload);items=data.get('materials',data.get('hits',[])) if isinstance(data,dict) else None
                check('R009 SQLi '+method+' '+query,code==CASES['expected_http_status'] and items==[],method=method,path=path,payload=payload,status=code,response=data)
        code,data,_,_=a.call('POST','/api/search',dict(query='单调',mode='keyword'));check('same-class search positive',code==200 and len(data['hits'])>0,status=code,hit_count=len(data.get('hits',[])))
        config_sql="SELECT CONCAT(id,':',name,':',description,':',enabled,':',updated_at) FROM skills ORDER BY id; SELECT CONCAT(id,':',class_id,':',name,':',system_prompt,':',enabled,':',updated_at) FROM assistants ORDER BY id;"
        before=mysql(config_sql);code,data,_,_=a.call('PATCH','/api/skills/grade',dict(description='student-denied'))
        check('SEC-03 student denied and DB unchanged',code==403 and mysql(config_sql)==before,status=code,response=data,db_before_sha256=hashlib.sha256(before.encode()).hexdigest(),db_after_sha256=hashlib.sha256(mysql(config_sql).encode()).hexdigest())
        assignment=int(mysql("SELECT a.id FROM assignments a JOIN classes c ON c.id=a.class_id WHERE c.name='B' LIMIT 1;"))
        code,data,_,_=b.call('POST',f'/api/assignments/{assignment}/submissions',dict(body='phase23 independent B submission '+str(time.time_ns())))
        check('B submission control created',code==201,status=code);submission=data['id'] if 'id' in data else data['submission_id']
        tables=['grade_tasks','outbox_messages','grade_results'];count_sql=';'.join('SELECT COUNT(*) FROM '+t for t in tables)+';';before=mysql(count_sql)
        cross=a.call('POST',f'/api/submissions/{submission}/grade',{});missing=a.call('POST','/api/submissions/999999001/grade',{})
        check('SEC-04 direct cross-class grade denied no DB residue',cross[0]==missing[0]==404 and cross[3]==missing[3] and mysql(count_sql)==before,status=cross[0],missing_status=missing[0],db_before=before.splitlines(),db_after=mysql(count_sql).splitlines())
        code,data,_,_=b.call('POST',f'/api/submissions/{submission}/grade',{});check('own direct grade positive',code==202,status=code,response=data)
    finally:
        result=dict(sha=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT).decode().strip(),environment=state(),command=[sys.executable,*sys.argv],seconds=round(time.monotonic()-start,3),assertions=ROWS,passed=bool(ROWS) and all(x['passed'] for x in ROWS))
        (folder/'http-results.json').write_text(json.dumps(result,ensure_ascii=False,indent=2),encoding='utf-8')
        print(json.dumps(dict(assertions=len(ROWS),passed=result['passed'])))
if __name__=='__main__':run_a(sys.argv[1] if len(sys.argv)>1 else 'unit-a-dev')
