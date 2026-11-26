"""Phase33 real HTTP/DB/collector verification. External receipt is never inferred."""
import argparse, concurrent.futures, datetime, json, os, subprocess, sys, time, traceback
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'tests/observability'))
import acceptance_cross_review as c
from acceptance_run import ENV, TMP
OUT=ROOT/'reports/remediation-batch03/phase-3.3/implementation'

def command(cmd):
 p=subprocess.run(cmd,cwd=ROOT,env=ENV,capture_output=True,timeout=45)
 if p.returncode: raise RuntimeError('private probe failed: '+cmd[0])
 return p.stdout.decode()
def metric(token=True):
 header='--header="Authorization: Bearer $METRICS_TOKEN"' if token else ''
 return command(c.compose()+['exec','-T','api','sh','-c','wget -qO- '+header+' http://127.0.0.1:9091/metrics'])
def private_json(url):
 code='import urllib.request;print(urllib.request.urlopen('+repr(url)+',timeout=10).read().decode())'
 return json.loads(command(['docker','exec',c.S['project']+'-accept33-model','python3','-c',code]))
def counts():
 raw=c.observe('SELECT skill_key,result_status,COUNT(*) FROM skill_observations GROUP BY skill_key,result_status;')
 return {tuple(x.split('\t')[:2]):int(x.split('\t')[2]) for x in raw.splitlines() if x}
def safe_counts(v):return {':'.join(k):n for k,n in v.items()}
def clients():return c.Client('implementation-student','accept33_student_a2','SEED_STUDENT_A_PASSWORD'),c.Client('implementation-teacher','accept33_teacher_a2','SEED_TEACHER_PASSWORD')
def call_hint(a,key,sid,question='normal'):
 field='assignment_id' if key=='guide' else 'submission_id'
 return a.call('POST','/api/skills/'+key+'/run',{field:7401 if key=='guide' else sid,'question':question},503 if question=='model-refused' else 200)

def audit_case():
 a,t=clients();sid,_=c.submit(a,body='usage-evidence-'+str(time.time_ns()))
 for key in ['guide','explain']:
  for q in ['normal','usage-unknown']:
   call_hint(a,key,sid,q);request=a.last['request_id']
   rows=t.call('GET','/api/audit-logs?skill_key='+key)['logs'];e=next(x for x in rows if x['request_id']==request)
   required=['occurred_at','operator_username','operation','object_id','result_status','skill_key','duration_ms']
   assert all(k in e for k in required)
   assert e['usage']['usage_status']==('known' if q=='normal' else 'unknown'),e
   assert e['usage'].get('logical_call_id')
   if q=='normal':assert e['usage']['total_tokens']==38,e
 a.call('GET','/api/audit-logs',expected=403)
 t.call('GET','/api/audit-logs?limit=0',expected=400)
 before=counts();a.call('POST','/api/skills/no-such-skill/run',{},404);assert counts()==before
 command(c.compose()+['stop','db'])
 try:t.call('GET','/api/audit-logs',expected=503)
 finally:command(c.compose()+['start','db'])
 for _ in range(60):
  try:
   t.call('GET','/api/audit-logs');break
  except Exception:time.sleep(1)
 else:raise AssertionError('audit DB recovery failed')
 return {'seven_column_queries':True,'usage_known_unknown':True}

def terminal_case():
 a,t=clients();before=counts();sid,v=c.submit(a,body='terminal-evidence-'+str(time.time_ns()))
 # Stop only the owned worker to prove accepted is not terminal.
 command(c.compose()+['stop','worker'])
 try:
  task=c.enqueue(a,sid);assert counts()==before
 finally:command(c.compose()+['start','worker'])
 c.wait_task(a,task,'succeeded');after=counts();assert after.get(('grade','success'),0)==before.get(('grade','success'),0)+1
 for _ in range(4):a.call('POST',f'/api/submissions/{sid}/grade',{},200)
 assert counts()==after
 raw=c.observe("SELECT usage_json FROM audit_logs WHERE operation='skill.terminal' AND object_id='"+task+"';")
 usage=json.loads(raw);assert usage['logical_call_id']==task;assert usage['usage_status']=='known' and usage['total_tokens']==38,usage
 return {'accepted_not_terminal':True,'repeated_200_not_counted':True,'task_id':task,'before':safe_counts(before),'after':safe_counts(after)}

def collection_case():
 raw=metric();assert 'campusclaw_skill_calls_total' in raw
 for forbidden in ['user_id=','class_id=','task_id=','request_id=','accept33_']:assert forbidden not in raw
 p=subprocess.run(c.compose()+['exec','-T','api','sh','-c','wget -S -O- http://127.0.0.1:9091/metrics'],capture_output=True,env=ENV,timeout=20)
 assert p.returncode!=0 and b'401' in p.stderr and b'campusclaw_skill_calls_total' not in p.stdout
 command(c.compose()+['stop','rabbitmq'])
 try:failed=metric();assert 'campusclaw_broker_up 0' in failed and '\ncampusclaw_broker_ready ' not in failed and 'last_success' in failed
 finally:command(c.compose()+['start','rabbitmq'])
 for _ in range(60):
  recovered=metric()
  if 'campusclaw_broker_up 1' in recovered:break
  time.sleep(1)
 assert 'campusclaw_broker_up 1' in recovered
 return {'baseline':raw,'broker_down':failed,'recovered':recovered,'unauthorized_status':401}

def traffic(a,sid,tag):
 before=counts();tasks=[]
 for i in range(100):
  fail=i>=98
  call_hint(a,'guide',sid,'model-refused' if fail else 'normal')
  call_hint(a,'explain',sid,'model-refused' if fail else 'normal')
  row,_=c.submit(a,body=('GRADE_PERMANENT_FAIL ' if fail else 'observation-normal ')+tag+'-'+str(i));tasks.append(c.enqueue(a,row))
 for task in tasks:
  for _ in range(200):
   result=a.call('GET','/api/tasks/'+task)
   if result['status'] in ['succeeded','failed','dead']:break
   time.sleep(.1)
  else:raise AssertionError('terminal timeout')
 after=counts()
 for skill in ['grade','guide','explain']:
  assert after.get((skill,'success'),0)-before.get((skill,'success'),0)==98,(skill,before,after)
  assert after.get((skill,'failure'),0)-before.get((skill,'failure'),0)==2,(skill,before,after)
 return {'before':safe_counts(before),'after':safe_counts(after),'tasks':tasks}

def restart_case():
 before=counts();raw=metric()
 command(['docker','restart',c.S['project']+'-api-1',c.S['project']+'-worker-1',c.S['project']+'-prometheus-1'])
 for _ in range(90):
  try:
   recovered=metric()
   if counts()==before:break
  except Exception:pass
  time.sleep(1)
 else:raise AssertionError('process restart did not recover')
 for _ in range(3):assert counts()==before;metric()
 import urllib.request
 assert urllib.request.urlopen(c.BASE+'/health',timeout=5).status==200
 assert private_json('http://prometheus:9090/api/v1/query?query=up')['status']=='success'
 return {'before':safe_counts(before),'after':safe_counts(counts()),'baseline_metrics':raw,'recovered_metrics':recovered,'health':200}

def quiet_case():
 before=counts();samples=[];start=time.monotonic()
 while time.monotonic()-start<310:
  assert counts()==before,'unexpected skill traffic in independent window'
  samples.append({'utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'counts':safe_counts(before)})
  time.sleep(20)
 import urllib.parse
 expr='sum by (skill) (campusclaw_skill_calls_total - campusclaw_skill_calls_total offset 5m)'
 answer=private_json('http://prometheus:9090/api/v1/query?'+urllib.parse.urlencode({'query':expr}))
 assert answer['status']=='success' and all(float(x['value'][1])==0 for x in answer['data']['result']),answer
 rate='sum by (skill) (campusclaw_skill_calls_total{status=~"failure|denied"} - campusclaw_skill_calls_total{status=~"failure|denied"} offset 5m) / sum by (skill) (campusclaw_skill_calls_total - campusclaw_skill_calls_total offset 5m)'
 rule=private_json('http://prometheus:9090/api/v1/alerts');assert not any(x['state']=='firing' for x in rule['data']['alerts'])
 return {'samples':samples,'zero_window':answer,'alerts':rule,'no_skill_flow_seconds':time.monotonic()-start}

def dashboard_case():
 a,t=clients();sid,_=c.submit(a,body='dashboard-hints-'+str(time.time_ns()))
 result=traffic(a,sid,str(time.time_ns()));result['metrics']=metric();time.sleep(10)
 result['targets']=private_json('http://prometheus:9090/api/v1/targets')
 assert any(x.get('health')=='up' and x.get('labels',{}).get('job')=='skills' for x in result['targets']['data']['activeTargets'])
 import urllib.parse
 result['queries']={}
 dashboard=json.loads((ROOT/'monitoring/dashboards/skills.json').read_text())
 for panel in dashboard['panels']:
  for target in panel.get('targets',[]):
   expr=target.get('expr')
   if expr:
    result['queries'][expr]=private_json('http://prometheus:9090/api/v1/query?'+urllib.parse.urlencode({'query':expr}));answer=result['queries'][expr];assert answer['status']=='success'
    if panel['id'] in [1,2]:
     values={row['metric']['skill']:float(row['value'][1]) for row in answer['data']['result']}
     wanted=100 if panel['id']==1 else .02
     assert set(values)=={'grade','guide','explain'} and all(abs(v-wanted)<1e-9 for v in values.values()),(panel['id'],values)
    else:assert answer['data']['result'],('missing P95 or actual queue values',expr)
 return result

def alert_case():
 a,t=clients();sid,_=c.submit(a,body='alert-hints-'+str(time.time_ns()));start=time.monotonic();rounds=[]
 # Keep real >=100 terminal calls in every rolling five-minute window.
 while time.monotonic()-start<420:
  rounds.append(traffic(a,sid,'alert-'+str(time.time_ns())))
  status=private_json('http://alertmanager:9093/api/v2/alerts')
  if any(x.get('status',{}).get('state')=='active' for x in status):
   rules=private_json('http://prometheus:9090/api/v1/rules?type=alert')
   observed=datetime.datetime.now(datetime.timezone.utc).isoformat()
   records=[]
   for _ in range(60):
    try:raw=command(['docker','exec',c.S['project']+'-receiver-1','cat','/evidence/received.jsonl'])
    except RuntimeError:time.sleep(1);continue
    records=[json.loads(line) for line in raw.splitlines() if line.strip()]
    if any(x['status']=='firing' for x in records):break
    time.sleep(1)
   assert any(x['status']=='firing' for x in records),'no actual internal receiver evidence'
   return {'alertmanager':status,'prometheus_rules':rules,'observed_firing_utc':observed,'receiver_records':records,'rounds':rounds,'external_delivery':'NOT_VERIFIED'}
  time.sleep(30)
 raise AssertionError('real traffic did not fire within seven minutes')

def main():
 parser=argparse.ArgumentParser();parser.add_argument('--case',choices=['audit','terminal','collection','dashboards','alert','quiet','restart'],required=True);args=parser.parse_args()
 folder=OUT/(args.case+'-'+datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%S%f'));folder.mkdir(parents=True)
 ok=False;result=None;error=None
 try:result={'audit':audit_case,'terminal':terminal_case,'collection':collection_case,'dashboards':dashboard_case,'alert':alert_case,'quiet':quiet_case,'restart':restart_case}[args.case]();ok=True
 except Exception:error=traceback.format_exc();print(error)
 finally:
  (folder/'result.json').write_text(json.dumps({'case':args.case,'passed':ok,'result':result,'error':error,'external_delivery':'NOT_VERIFIED'},ensure_ascii=False,indent=2),encoding='utf-8')
  (folder/'events.json').write_text(json.dumps({'events':c.EVENTS,'assertions':c.CHECKS},ensure_ascii=False,indent=2),encoding='utf-8')
 print(json.dumps({'case':args.case,'passed':ok,'evidence':str(folder)}));return 0 if ok else 1
if __name__=='__main__':raise SystemExit(main())
