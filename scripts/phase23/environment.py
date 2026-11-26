"""Phase23 dedicated services. No shared tags, networks, data or cleanup."""
import ast,datetime,ipaddress,json,os,re,secrets,socket,subprocess,sys,time
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2];TMP=(ROOT/os.environ.get('PHASE_TEST_TMP','reports/phase23.tmp')).resolve()
assert TMP.is_relative_to((ROOT/'reports').resolve()), 'test state must stay under reports'
OUT=(ROOT/os.environ.get('PHASE_EVIDENCE_DIR','reports/remediation-batch02/phase-2.3')).resolve()
assert any(OUT.is_relative_to((ROOT/p).resolve()) for p in ['reports/remediation-batch02','reports/remediation-batch03']), 'evidence must stay in remediation reports'
TMP.mkdir(parents=True,exist_ok=True);OUT.mkdir(parents=True,exist_ok=True)
def run(args,timeout=900):return subprocess.run(args,cwd=ROOT,capture_output=True,timeout=timeout)
def load_env():return dict(line.split('=',1) for line in (TMP/'phase23.env').read_text(encoding='utf-8').splitlines() if '=' in line)
def state():return json.loads((TMP/'state.json').read_text(encoding='utf-8'))
def compose():
    s=state();return ['docker','compose','-p',s['project'],'--env-file',str(TMP/'phase23.env'),'-f','docker-compose.yml','-f','scripts/phase23/isolation.override.yml']
def checked(args):
    p=run(args);assert p.returncode==0,'command failed: '+args[0];return p.stdout
def mysql(sql,root=False):
    # Pipe SQL via stdin; never place credentials in argv or reports.
    shell='MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -N -uroot -D"$MYSQL_DATABASE"' if root else 'MYSQL_PWD="$MYSQL_PASSWORD" mysql -N -u"$MYSQL_USER" -D"$MYSQL_DATABASE"'
    p=subprocess.run(compose()+['exec','-T','db','sh','-c',shell],input=sql.encode(),cwd=ROOT,capture_output=True,timeout=60)
    if p.returncode:
        code=re.search(rb'ERROR (\d+)',p.stderr);raise RuntimeError('isolated SQL error '+(code[1].decode() if code else 'unknown')+'; raw stderr withheld')
    return p.stdout.decode('utf-8').strip()
def main():
    action=sys.argv[1] if len(sys.argv)>1 else 'prepare';label=sys.argv[2] if len(sys.argv)>2 else action
    folder=OUT/label;folder.mkdir(exist_ok=True)
    if action=='prepare':
        assert not (TMP/'state.json').exists(),'existing phase23 state: do not replace its data'
        before=checked(['docker','ps','-aq','--no-trunc']).decode().split();volumes=checked(['docker','volume','ls','--format','{{.Name}}']).decode().split()
        ids=checked(['docker','network','ls','-q']).decode().split();nets=json.loads(checked(['docker','network','inspect',*ids]));occupied=[ipaddress.ip_network(c['Subnet']) for n in nets for c in (n.get('IPAM',{}).get('Config') or []) if c.get('Subnet') and ':' not in c['Subnet']]
        if os.name=='nt':routes=json.loads(checked(['powershell','-NoProfile','-Command','(Get-NetRoute -AddressFamily IPv4).DestinationPrefix | ConvertTo-Json']))
        else:routes=[r['dst'] for r in json.loads(checked(['ip','-j','-4','route'])) if r.get('dst')!='default']
        occupied += [ipaddress.ip_network(r,strict=False) for r in routes if r!='0.0.0.0/0']
        subnet=next(str(ipaddress.ip_network(f'10.204.{i}.0/24')) for i in range(10,250) if not any(ipaddress.ip_network(f'10.204.{i}.0/24').overlaps(n) for n in occupied))
        tree=ast.parse((ROOT/'scripts/ci_env.py').read_text(encoding='utf-8'));expr=next(n.value for n in tree.body if isinstance(n,ast.Assign) and any(isinstance(t,ast.Name) and t.id=='values' for t in n.targets))
        values=eval(compile(ast.Expression(expr),'<test-env>','eval'),{'secrets':secrets,'password':secrets.token_hex(24)})
        with socket.socket() as sock:sock.bind(('127.0.0.1',0));port=sock.getsockname()[1]
        project='teamwork-b23-'+secrets.token_hex(4);sha=checked(['git','rev-parse','HEAD']).decode().strip()
        values.update(WEB_PORT=str(port),DB_NAME='phase23_'+secrets.token_hex(4),PHASE23_PROJECT=project,PHASE23_SHA=sha,PHASE23_SUBNET=subnet,APP_VERSION=sha)
        (TMP/'phase23.env').write_text('\n'.join(k+'='+v for k,v in values.items())+'\n',encoding='utf-8');assert run(['git','check-ignore','-q',str(TMP/'phase23.env')]).returncode==0
        s=dict(project=project,port=port,db_name=values['DB_NAME'],sha=sha,subnet=subnet,before_containers=before,before_volumes=volumes)
        (TMP/'state.json').write_text(json.dumps(s,indent=2),encoding='utf-8')
        config=json.loads(checked(compose()+['config','--format','json']))
        assert all(not x.get('ports') for n,x in config['services'].items() if n!='web')
        assert all(not v.get('external') and v['name'].startswith(project+'_') for v in config['volumes'].values())
        (folder/'isolation.json').write_text(json.dumps(dict(**s,volumes={k:v['name'] for k,v in config['volumes'].items()},config_checked=True),indent=2),encoding='utf-8');print(json.dumps(dict(project=project,port=port,database=s['db_name'],subnet=subnet,isolated=True)));return
    try:
        project=state()['project']
    except FileNotFoundError:
        # No project can be started before its ownership state is saved.
        if action=='stop' and not (TMP/'phase23.env').exists():
            print('No owned gate project was prepared; nothing to stop.')
            return
        raise
    assert project.startswith('teamwork-b23-')
    if action=='rebuild':
        assert run(['git','diff','--exit-code','HEAD','--','backend','frontend']).returncode==0,'commit runtime source before recording its SHA'
        values=load_env();s=state();s['sha']=checked(['git','rev-parse','HEAD']).decode().strip();values.update(PHASE23_SHA=s['sha'],APP_VERSION=s['sha'])
        (TMP/'phase23.env').write_text('\n'.join(k+'='+v for k,v in values.items())+'\n',encoding='utf-8');(TMP/'state.json').write_text(json.dumps(s,indent=2),encoding='utf-8')
    if action in ['up','rebuild']:commands=[('build',compose()+['build','api','web']),('up',compose()+['up','-d','--wait','--wait-timeout','180'])]
    elif action=='stop':commands=[('stop',compose()+['stop'])]
    else:raise ValueError('unsupported action')
    rows=[]
    for name,cmd in commands:
        t=time.monotonic();p=run(cmd);(folder/(name+'.log')).write_bytes(p.stdout+p.stderr);rows.append(dict(command=cmd,exit_code=p.returncode,seconds=round(time.monotonic()-t,3),log=name+'.log'))
        (folder/'commands.json').write_text(json.dumps(rows,indent=2),encoding='utf-8');assert p.returncode==0,name+' failed; see log'
    if action in ['up','rebuild']:
        assert mysql('SELECT DATABASE();')==state()['db_name'];print('PASS dedicated services and database ready')
if __name__=='__main__':main()
