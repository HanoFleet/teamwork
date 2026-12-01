#!/usr/bin/env python3
"""R013/R029/R033: complete Git blobs, changed lines and explicit asset scopes.
Exit 0 requested scopes clean; 1 findings; 2 incomplete or failed scan.
"""
from __future__ import annotations
import argparse,ast,datetime,gzip,hashlib,io,json,os,re,subprocess,sys,tarfile,textwrap,tokenize
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
class ScanError(Exception): pass

def source_units(text,suffix,rules):
    """Decode valid source/config syntax; uncertain syntax keeps raw scanning.

    Values are only kept in memory. A unit includes its original source line.
    No source file or directory is excluded, and embedded credential literals
    are scanned with the same rules as ENV input.
    """
    def is_key(key):
        return any((m:=p.match(key+'="x"')) is not None and m.groupdict().get('key')==key for _,p in rules)
    if suffix=='.json':
        try:tree=json.loads(text)
        except (ValueError,RecursionError):return [(text,1)]
        units=[]
        def visit(node,key=None):
            if isinstance(node,dict):
                for k,v in node.items():visit(v,k)
            elif isinstance(node,list):
                for v in node:visit(v)
            elif isinstance(node,str):
                # Preserve strings containing complete config snippets as well
                # as real key/value fields, but not escaped JSON punctuation.
                line=text.count('\n',0,max(0,text.find(json.dumps(node,ensure_ascii=False))))+1
                units.append((node,line))
                if key is not None and is_key(str(key)):units.append((str(key)+'='+json.dumps(node),line))
            elif isinstance(node,(int,float)) and not isinstance(node,bool) and key is not None and is_key(str(key)):
                units.append((str(key)+'='+str(node),1))
        try:visit(tree)
        except RecursionError:return [(text,1)]
        return units
    if suffix=='.py':
        text=textwrap.dedent(text)
        try:tree=ast.parse(text);tokens=list(tokenize.generate_tokens(io.StringIO(text).readline))
        except (SyntaxError,ValueError,tokenize.TokenError,IndentationError):return [(text,1)]
        units=[]
        for token in tokens:
            if token.type==tokenize.COMMENT:units.append((token.string,token.start[0]))
            if token.type!=tokenize.STRING:continue
            try:node=ast.parse(token.string,mode='eval').body
            except (SyntaxError,ValueError):return [(text,1)]
            if isinstance(node,ast.Constant) and isinstance(node.value,(str,bytes)):
                units.append((node.value.decode('utf-8','replace') if isinstance(node.value,bytes) else node.value,token.start[0]))
            elif isinstance(node,ast.JoinedStr):
                for part in node.values:
                    if isinstance(part,ast.Constant) and isinstance(part.value,str):units.append((part.value,token.start[0]))
        def bind(key,value,line):
            if is_key(key) and isinstance(value,ast.Constant) and isinstance(value.value,(str,bytes,int,float)) and not isinstance(value.value,bool):
                v=value.value.decode('utf-8','replace') if isinstance(value.value,bytes) else value.value
                units.append((key+'='+json.dumps(v),line))
        for node in ast.walk(tree):
            # Python 3.12+ tokenize exposes FSTRING_* rather than STRING.
            if isinstance(node,ast.JoinedStr):
                for part in node.values:
                    if isinstance(part,ast.Constant) and isinstance(part.value,str):units.append((part.value,part.lineno))
            if isinstance(node,(ast.Assign,ast.AnnAssign,ast.NamedExpr)):
                for target in node.targets if isinstance(node,ast.Assign) else [node.target]:
                    if isinstance(target,ast.Name):bind(target.id,node.value,node.lineno)
                    elif isinstance(target,ast.Attribute):bind(target.attr,node.value,node.lineno)
            elif isinstance(node,ast.Dict):
                for k,v in zip(node.keys,node.values):
                    if isinstance(k,ast.Constant) and isinstance(k.value,str):bind(k.value,v,getattr(k,'lineno',node.lineno))
            elif isinstance(node,ast.keyword) and node.arg:bind(node.arg,node.value,node.lineno)
            elif isinstance(node,(ast.FunctionDef,ast.AsyncFunctionDef,ast.Lambda)):
                args=node.args.posonlyargs+node.args.args
                for arg,value in zip(args[-len(node.args.defaults):] if node.args.defaults else [],node.args.defaults):bind(arg.arg,value,arg.lineno)
                for arg,value in zip(node.args.kwonlyargs,node.args.kw_defaults):bind(arg.arg,value,arg.lineno)
        return units
    return [(text,1)]
def git(root,*args):
    try:p=subprocess.run(['git',*args],cwd=root,capture_output=True,timeout=120)
    except (OSError,subprocess.TimeoutExpired):raise ScanError('git_execution_failed') from None
    if p.returncode:raise ScanError('git_command_failed:'+args[0])
    return p.stdout
class Scanner:
    def __init__(self,rules,exceptions):
        try:
            config=json.loads(Path(rules).read_text(encoding='utf-8'))
            if config['version']!=1 or not config['rules']:raise ValueError()
            self.rules=[(x['name'],re.compile(x['pattern'],re.I)) for x in config['rules']]
            if any('value' not in p.groupindex for _,p in self.rules):raise ValueError()
            self.exceptions=json.loads(Path(exceptions).read_text(encoding='utf-8'))['exceptions'] if exceptions else []
            for x in self.exceptions:
                if not all(x.get(k) for k in ['scope','path','rule','value_sha256','reason','expires']):raise ValueError()
                if any(c in x['path'] for c in '*?[') or len(x['value_sha256'])!=64:raise ValueError()
                datetime.date.fromisoformat(x['expires'])
        except (OSError,ValueError,KeyError,TypeError,re.error):raise ScanError('invalid_or_unreadable_rules') from None
        self.findings=[];self.accepted=[];self.errors=[];self.scopes={};self.seen=set();self.content_cache={}
    def text(self,data,scope,path,commit=None,line_offset=0):
        source_path=path.split(':',1)[-1] if scope=='image' else path
        suffix=Path(source_path).suffix.lower()
        self.scopes[scope]=self.scopes.get(scope,0)+1;content_id=(hashlib.sha256(data).digest(),suffix)
        if content_id not in self.content_cache:
            text=data.decode('utf-8',errors='replace');candidates=[]
            units=source_units(text,suffix,self.rules)
            decoded_python=suffix=='.py' and units!=[(text,1)]
            for unit,start_line in units:
                for rule,pattern in self.rules:
                    for match in pattern.finditer(unit):
                        raw=match.group('value').strip();embedded=decoded_python or ('=' in match.group(0).split(raw,1)[0] and match.start()>0 and unit[match.start()-1] in ['"',"'"])
                        candidates.append((rule,raw,match.groupdict().get('key','authorization'),unit.count('\n',0,match.start())+start_line,embedded))
            self.content_cache[content_id]=candidates
        for rule,raw,key,line,embedded_assignment in self.content_cache[content_id]:
                line+=line_offset
                value=raw.strip('"\'');value=re.sub(r'\\[nr]$','',value)
                quoted=raw.startswith(('"',"'"))
                if not quoted and suffix in ['.js','.mjs','.ts','.tsx'] and value in ['!0','!1']:continue
                if not quoted and (source_path.endswith(('.cnf','.cnf.dist','.ini','.env','.yml','.yaml')) and value=='#'):continue
                # Do not join a binary UI prompt to the next NUL-delimited string.
                if any(ord(c)<32 or c=='\ufffd' for c in value):continue
                if value in ['%s','%q','%v','%d']:continue
                if not quoted and raw.lower() in ['true','false','null','none']:continue
                if value.strip().rstrip('`').lower() in ['bearer','basic'] or re.fullmatch(r'\*+',value):continue
                if '${' in value and re.search(r'\$\{[A-Za-z_][A-Za-z0-9_]*\}',value):continue
                if value.startswith(('$','[guid','[string','[System.','`')):continue
                source_path=path.split(':',1)[-1] if scope=='image' else path
                if Path(source_path).suffix in ['.py','.go','.ts','.tsx','.js','.mjs'] and not quoted and not embedded_assignment:
                    if re.match(r'^[A-Za-z_][A-Za-z0-9_.]*(?:$|\(|\[|\)|,)',value):continue
                    if value.startswith(('=',':','+','{')) or value in ['f','r','b']:continue
                if key=='PASS' and re.match(r'[A-Za-z]',value) and not quoted:continue
                if not value or value.startswith(('${','$env:','<')) or value=='...' or (value=='local' and key.upper() in ['CHAT_API_KEY','EMBEDDING_API_KEY']):continue
                if re.match(r'^(?:secrets\.token_hex|need|os\.Getenv|strings\.)\(',value) or value.startswith(('cfg.','ENV[','os.environ[')):continue
                digest=hashlib.sha256(value.encode()).hexdigest()
                identity=(scope,path,line,rule,digest)
                if identity in self.seen:continue
                self.seen.add(identity);row=dict(scope=scope,path=path,line=line,rule=rule,key=key,commit=commit,value_sha256=digest)
                allowed=next((x for x in self.exceptions if x['scope']==scope and x['path']==path and x['rule']==rule and x['value_sha256']==digest and datetime.date.fromisoformat(x['expires'])>=datetime.date.today()),None)
                if allowed:self.accepted.append(dict(**row,reason=allowed['reason'],expires=allowed['expires']))
                else:self.findings.append(row)
    def file_tree(self,target,scope):
        target=Path(target)
        if not target.exists():raise ScanError('required_target_missing:'+scope)
        def walk_error(error):raise ScanError('required_directory_unreadable:'+scope)
        files=[target] if target.is_file() else [Path(base)/name for base,dirs,names in os.walk(target,onerror=walk_error,followlinks=False) for name in names];count=0
        for p in files:
            if p.is_dir():continue
            try:data=os.readlink(p).encode() if p.is_symlink() else p.read_bytes()
            except OSError:raise ScanError('required_target_unreadable:'+scope) from None
            self.text(data,scope,p.name if target.is_file() else p.relative_to(target).as_posix());count+=1
        if not count:raise ScanError('required_target_empty:'+scope)
    def repository(self,root):
        top=git(root,'rev-parse','--show-toplevel').decode('utf-8','replace').strip()
        if Path(top).resolve()!=Path(root).resolve():raise ScanError('repository_root_required')
        if git(root,'rev-parse','--is-shallow-repository').strip()!=b'false':raise ScanError('shallow_history_incomplete')
        deleted=set(git(root,'ls-files','--deleted','-z').split(b'\0'))
        for name in set(git(root,'ls-files','--cached','--others','--exclude-standard','-z').split(b'\0')):
            if not name or name in deleted:continue
            p=Path(root)/os.fsdecode(name)
            try:data=os.readlink(p).encode() if p.is_symlink() else p.read_bytes()
            except OSError:raise ScanError('current_file_unreadable') from None
            self.text(data,'current',os.fsdecode(name))
        commits=git(root,'rev-list','--all').splitlines()
        if not commits:raise ScanError('history_empty')
        self.commit_count=len(commits);cache={};self.scopes.setdefault('history',0);self.scopes.setdefault('current',0)
        try:process=subprocess.Popen(['git','cat-file','--batch'],cwd=root,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL)
        except OSError:raise ScanError('history_reader_unavailable') from None
        try:
            for commit in commits:
                for entry in git(root,'ls-tree','-rz','--full-tree',commit.decode()).split(b'\0'):
                    if not entry:continue
                    meta,name=entry.split(b'\t',1);mode,kind,oid=meta.split()
                    if kind!=b'blob':continue
                    if oid not in cache:
                        process.stdin.write(oid+b'\n');process.stdin.flush();header=process.stdout.readline().split()
                        if len(header)!=3 or header[1]!=b'blob':raise ScanError('history_object_unreadable')
                        length=int(header[2]);data=process.stdout.read(length)
                        if len(data)!=length or process.stdout.read(1)!=b'\n':raise ScanError('history_object_truncated')
                        cache[oid]=data
                    self.text(cache[oid],'history',os.fsdecode(name),commit.decode())
        finally:
            process.stdin.close()
            try:process.wait(timeout=20)
            finally:process.stdout.close()
        if process.returncode:raise ScanError('history_reader_failed')
        for scope,args in [('diff',[]),('staged',['--cached'])]:
            patch=git(root,'-c','core.quotepath=false','diff',*args,'--no-ext-diff','--no-prefix','--unified=0').decode('utf-8','replace');path='diff';line_number=1;self.scopes.setdefault(scope,0)
            for raw in patch.splitlines():
                if raw.startswith('+++ '):path=raw[4:].strip('"')
                elif raw.startswith('@@'):
                    found=re.search(r'\+(\d+)',raw);line_number=int(found[1]) if found else 1
                elif raw.startswith('+'):
                    self.text(raw[1:].encode(),scope,path,line_offset=line_number-1);line_number+=1
                elif raw.startswith(' '):line_number+=1
    def image_tar(self,target):
        try:
            with tarfile.open(target,'r:*') as archive:
                f=archive.extractfile('manifest.json')
                if f is None:raise ScanError('image_manifest_missing')
                manifests=json.load(f);layers=set();configs=set()
                for item in manifests:layers.update(item['Layers']);configs.add(item['Config'])
                if not layers:raise ScanError('image_layers_empty')
                for config in configs:
                    f=archive.extractfile(config)
                    if f is None:raise ScanError('image_config_missing')
                    self.text(f.read(),'image',config)
                for layer in layers:
                    f=archive.extractfile(layer)
                    if f is None:raise ScanError('image_layer_missing')
                    blob=f.read()
                    # Normalize layer identity to the uncompressed diffID. Docker
                    # save names layers by compressed digest on some engines and
                    # by diffID on others; scanning must not depend on that.
                    raw=gzip.decompress(blob) if blob[:2]==b'\x1f\x8b' else blob
                    diff_id=hashlib.sha256(raw).hexdigest()
                    with tarfile.open(fileobj=io.BytesIO(raw),mode='r:*') as contents:
                        for member in contents:
                            if member.isfile():
                                data=contents.extractfile(member)
                                if data is None:raise ScanError('image_member_unreadable')
                                self.text(data.read(),'image','blobs/sha256/'+diff_id+':'+member.name)
        except (OSError,tarfile.TarError,KeyError,ValueError,TypeError):raise ScanError('image_archive_unreadable') from None
def main(argv=None):
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--root',type=Path,default=ROOT);p.add_argument('--rules',type=Path,default=Path(__file__).with_name('secret_scan_rules.json'));p.add_argument('--exceptions',type=Path,default=Path(__file__).with_name('secret_scan_exceptions.json'));p.add_argument('--manifest',type=Path);p.add_argument('--file',action='append',default=[]);p.add_argument('--image-tar',action='append',default=[]);p.add_argument('--no-repository',action='store_true');a=p.parse_args(argv);scanner=None
    try:
        scanner=Scanner(a.rules,a.exceptions)
        if not a.no_repository:scanner.repository(a.root)
        targets=[tuple(x.split('=',1)) for x in a.file];images=list(a.image_tar)
        if a.manifest:
            try:
                manifest=json.loads(a.manifest.read_text(encoding='utf-8'))
                if manifest['version']!=1:raise ValueError()
                for scope in ['build','logs']:
                    if not manifest.get(scope):raise ValueError()
                    targets.extend((scope,x) for x in manifest[scope])
                if not manifest.get('images'):raise ValueError()
                images.extend(manifest['images'])
            except (OSError,ValueError,KeyError,TypeError):raise ScanError('asset_manifest_incomplete') from None
        for scope,path in targets:
            if scope not in ['build','logs','file']:raise ScanError('unknown_file_scope')
            scanner.file_tree(path,scope)
        for path in images:scanner.image_tar(path)
        if a.no_repository and not targets and not images:raise ScanError('no_scan_targets')
    except (ScanError,OSError,ValueError,subprocess.SubprocessError) as e:
        error=str(e) if isinstance(e,ScanError) else 'scanner_execution_error'
        if scanner:scanner.errors.append(error)
        else:print(json.dumps(dict(status='ERROR',errors=[error],exit_code=2)));return 2
    code=2 if scanner.errors else 1 if scanner.findings else 0
    print(json.dumps(dict(status='ERROR' if code==2 else 'FAIL' if code==1 else 'PASS',exit_code=code,scopes=scanner.scopes,commits=getattr(scanner,'commit_count',0),findings=scanner.findings,accepted_exceptions=scanner.accepted,errors=scanner.errors,not_requested=[s for s in ['build','logs','image'] if s not in scanner.scopes]),ensure_ascii=True));return code
if __name__=='__main__':sys.exit(main())
