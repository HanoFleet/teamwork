"""R013/R029/R033 scanner assertions; exclusively temporary fictional data."""
import contextlib,datetime,gzip,hashlib,importlib.util,io,json,secrets,subprocess,sys,tarfile,tempfile,unittest
from pathlib import Path
from unittest.mock import patch
ROOT=Path(__file__).resolve().parents[2]
spec=importlib.util.spec_from_file_location('secret_scan',ROOT/'scripts/secret_scan.py');scan=importlib.util.module_from_spec(spec);spec.loader.exec_module(scan)
class SecretScanTests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup);self.root=Path(self.tmp.name)
        self.fake='fixture-'+secrets.token_hex(20)
        self.git('init','-q');self.git('config','user.name','synthetic');self.git('config','user.email','synthetic@example.invalid');self.git('commit','--allow-empty','-qm','empty baseline')
    def git(self,*a):return subprocess.run(['git',*a],cwd=self.root,check=True,capture_output=True)
    def scanner(self):return scan.Scanner(ROOT/'scripts/secret_scan_rules.json',None)
    def file(self,name,key='CHAT_API_KEY',fmt='env'):
        text=json.dumps({key:self.fake}) if fmt=='json' else key+(': "'+self.fake+'"' if fmt=='yaml' else '='+self.fake)
        p=self.root/name;p.write_text(text,encoding='utf-8');return p
    def cli(self,*args):
        out=io.StringIO()
        with contextlib.redirect_stdout(out):code=scan.main(['--root',str(self.root),*args])
        return code,json.loads(out.getvalue()),out.getvalue()
    def test_current_credential_and_redaction(self):
        self.file('config.env');code,r,out=self.cli();self.assertEqual(code,1);self.assertTrue(any(x['scope']=='current' for x in r['findings']));self.assertNotIn(self.fake,out)
    def test_deleted_history_and_root_commit(self):
        self.file('removed.md','SESSION_SECRET');self.git('add','.');self.git('commit','-qm','fictional');(self.root/'removed.md').unlink();self.git('add','-u');self.git('commit','-qm','remove')
        code,r,_=self.cli();self.assertEqual(code,1);self.assertTrue(any(x['scope']=='history' and x['commit'] for x in r['findings']))
    def test_changed_and_staged_plus_lines(self):
        self.file('x.env');self.git('add','.');self.git('commit','-qm','fictional');self.file('x.env','EMBEDDING_API_KEY');self.file('staged.yml','DB_PASSWORD','yaml');self.git('add','staged.yml')
        _,r,_=self.cli();self.assertTrue({'diff','staged'} <= {x['scope'] for x in r['findings']})
    def test_gateway_names_case_and_formats(self):
        for i,(key,fmt) in enumerate([('chat_api_key','json'),('EMBEDDING_API_KEY','yaml'),('RABBITMQ_DEFAULT_PASS','env'),('RABBITMQ_URL','env'),('OPENAI_API_KEY','json')]):self.file(str(i)+'.config',key,fmt)
        code,r,_=self.cli();self.assertEqual(code,1);self.assertEqual(len([x for x in r['findings'] if x['scope']=='current']),5)
    def test_clean_and_explicit_placeholders(self):
        (self.root/'ok.env').write_text('CHAT_API_KEY=local\nDB_PASSWORD=${DB_PASSWORD}\nSESSION_SECRET=<redacted>\n');code,r,_=self.cli();self.assertEqual(code,0);self.assertFalse(r['findings'])
    def test_empty_env_does_not_consume_next_line(self):
        (self.root/'template.env').write_text('CHAT_API_KEY=\nDB_PASSWORD=\nMODEL=example\n');code,r,_=self.cli();self.assertEqual(code,0);self.assertFalse(r['findings'])
    def test_git_command_failure_is_exit_two(self):
        with patch.object(scan,'git',side_effect=scan.ScanError('git_command_failed:rev-list')):code,r,_=self.cli()
        self.assertEqual(code,2);self.assertEqual(r['status'],'ERROR')
    def test_shallow_history_rejected(self):
        original=scan.git
        def fake_git(root,*args):return b'true\n' if args==('rev-parse','--is-shallow-repository') else original(root,*args)
        with patch.object(scan,'git',side_effect=fake_git):code,r,_=self.cli()
        self.assertEqual(code,2);self.assertIn('shallow_history_incomplete',r['errors'])
    def test_missing_required_asset(self):
        code,r,_=self.cli('--no-repository','--file','build='+str(self.root/'missing'));self.assertEqual(code,2);self.assertIn('required_target_missing:build',r['errors'])
    def test_read_failure_not_zero_findings_pass(self):
        p=self.file('x');s=self.scanner()
        with patch.object(Path,'read_bytes',side_effect=PermissionError()):
            with self.assertRaises(scan.ScanError):s.file_tree(p,'logs')
    def test_rule_loading_failure(self):
        code,r,_=self.cli('--rules',str(self.root/'absent'));self.assertEqual(code,2);self.assertEqual(r['errors'],['invalid_or_unreadable_rules'])
    def test_source_embedded_env_literal_not_ignored(self):
        (self.root/'source.py').write_text('value = "CHAT_API_KEY='+'opaquecredentialvalue'+'"\n');code,r,out=self.cli();self.assertEqual(code,1);self.assertTrue(r['findings'])
    def test_go_short_assignment_and_mysql_cli_credential(self):
        (self.root/'source.go').write_text('package main\nfunc f(){ secret := "'+self.fake+'"; _ = secret }\n');self.file('cli.env','MYSQL_PWD');code,r,_=self.cli();self.assertEqual(code,1);self.assertTrue({'secret','MYSQL_PWD'} <= {x['key'] for x in r['findings']})
    def test_real_missing_history_blob(self):
        p=self.file('x.env');self.git('add','.');self.git('commit','-qm','fictional')
        oid=self.git('rev-parse','HEAD:x.env').stdout.decode().strip();obj=self.root/'.git/objects'/oid[:2]/oid[2:];obj.chmod(0o600);obj.unlink()
        code,r,_=self.cli();self.assertEqual(code,2);self.assertEqual(r['status'],'ERROR')
    def test_exact_reviewed_exception_and_expiry(self):
        p=self.file('special.env');digest=hashlib.sha256(self.fake.encode()).hexdigest();rule=dict(scope='file',path=p.name,rule='credential-assignment',value_sha256=digest,reason='synthetic fixture only',expires=(datetime.date.today()+datetime.timedelta(days=1)).isoformat());ex=self.root/'exceptions.json';ex.write_text(json.dumps({'exceptions':[rule]}))
        s=scan.Scanner(ROOT/'scripts/secret_scan_rules.json',ex);s.file_tree(p,'file');self.assertFalse(s.findings);self.assertEqual(len(s.accepted),1)
        rule['expires']='2000-01-01';ex.write_text(json.dumps({'exceptions':[rule]}));s=scan.Scanner(ROOT/'scripts/secret_scan_rules.json',ex);s.file_tree(p,'file');self.assertEqual(len(s.findings),1)
    def test_build_and_logs_scanned_separately(self):
        p=self.file('runtime.log','EMBEDDING_API_KEY','json');code,r,_=self.cli('--no-repository','--file','logs='+str(p));self.assertEqual(code,1);self.assertIn('logs',r['scopes']);self.assertIn('build',r['not_requested'])
    def test_binary_nul_delimited_literal(self):
        p=self.root/'program.bin';p.write_bytes(b'\x00CHAT_API_KEY='+self.fake.encode()+b'\x00');code,r,out=self.cli('--no-repository','--file','file='+str(p));self.assertEqual(code,1);self.assertNotIn(self.fake,out)
    def test_image_deleted_file_earlier_layer(self):
        def tar_bytes(files):
            output=io.BytesIO()
            with tarfile.open(fileobj=output,mode='w') as tf:
                for name,data in files.items():info=tarfile.TarInfo(name);info.size=len(data);tf.addfile(info,io.BytesIO(data))
            return output.getvalue()
        layer=tar_bytes({'old.env':('SESSION_SECRET='+self.fake).encode()});expected='blobs/sha256/'+hashlib.sha256(layer).hexdigest()+':old.env'
        for index,stored in enumerate((layer,gzip.compress(layer))):
            deletion=tar_bytes({'.wh.old.env':b''});manifest=json.dumps([{'Config':'config.json','Layers':['a.tar','b.tar']}]).encode();image=self.root/f'image-{index}.tar';image.write_bytes(tar_bytes({'manifest.json':manifest,'config.json':b'{}','a.tar':stored,'b.tar':deletion}))
            code,r,out=self.cli('--no-repository','--image-tar',str(image));self.assertEqual(code,1);self.assertTrue(any(expected==x['path'] for x in r['findings']));self.assertNotIn(self.fake,out)
    def test_malformed_image_and_manifest(self):
        p=self.root/'invalid.tar';p.write_bytes(b'invalid');code,_,_=self.cli('--no-repository','--image-tar',str(p));self.assertEqual(code,2)
        p=self.root/'manifest.json';p.write_text('{"version":1}');code,_,_=self.cli('--manifest',str(p));self.assertEqual(code,2)
if __name__=='__main__':unittest.main()
