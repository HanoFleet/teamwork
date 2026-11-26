"""R015/R016 fail-closed gate tests with independent subprocess outcomes."""
import contextlib,importlib.util,io,json,os,subprocess,unittest
from pathlib import Path
from unittest.mock import patch
ROOT=Path(__file__).resolve().parents[2]
def module(name):
    s=importlib.util.spec_from_file_location(name,ROOT/'scripts'/(name+'.py'));m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
class AssetGateTests(unittest.TestCase):
    def test_scanner_tool_failure_blocks(self):
        m=module('security_gate')
        with patch.object(m,'run',return_value=None),contextlib.redirect_stdout(io.StringIO()):self.assertEqual(m.main(['--assets-only','--manifest','unavailable']),2)
    def test_findings_block_before_audit(self):
        m=module('security_gate');proc=subprocess.CompletedProcess([],1,b'{"status":"FAIL"}',b'')
        with patch.object(m,'run',return_value=proc) as mocked,contextlib.redirect_stdout(io.StringIO()):self.assertEqual(m.main(['--assets-only','--manifest','synthetic']),1);self.assertEqual(mocked.call_count,1)
    def test_npm_no_metadata_is_error_even_exit_zero(self):
        m=module('security_gate');ok=subprocess.CompletedProcess([],0,b'{}',b'')
        with patch.object(m,'run',return_value=ok),contextlib.redirect_stdout(io.StringIO()):self.assertEqual(m.main(['--assets-only','--manifest','synthetic']),2)
    def test_manifest_mandatory(self):
        m=module('security_gate')
        with patch.dict(os.environ,{},clear=True),contextlib.redirect_stdout(io.StringIO()):self.assertEqual(m.main(['--assets-only']),2)
    def test_missing_go_tool_never_uses_snapshot(self):
        m=module('govuln_check')
        with patch.dict(os.environ,{},clear=True),patch.object(m.shutil,'which',return_value=None),contextlib.redirect_stdout(io.StringIO()):self.assertEqual(m.main(),2)
    def test_full_gate_cannot_claim_assets_are_dynamic_pass(self):
        m=module('security_gate');counts={'metadata':{'vulnerabilities':{'high':0,'critical':0}}};procs=[subprocess.CompletedProcess([],0,b'{}',b''),*[subprocess.CompletedProcess([],0,json.dumps(counts).encode(),b'')]*2,subprocess.CompletedProcess([],0,b'PASS',b'')]
        with patch.object(m,'run',side_effect=procs),contextlib.redirect_stdout(io.StringIO()):self.assertEqual(m.main(['--manifest','synthetic']),2)
if __name__=='__main__':unittest.main()
