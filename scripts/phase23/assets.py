"""Collect this project's current images/dist/logs; never inspect foreign env."""
import json,subprocess,sys
from pathlib import Path
from environment import ROOT,TMP,state,compose
def main(target):
    target=Path(target);target.mkdir(exist_ok=True,parents=True);logs=target/'logs';logs.mkdir(exist_ok=True);build=target/'dist';build.mkdir(exist_ok=True)
    images=[]
    for service in ['api','worker','web','db','qdrant','rabbitmq']:
        cid=subprocess.check_output(compose()+['ps','-q',service],cwd=ROOT).decode().strip();assert cid
        owner=subprocess.check_output(['docker','inspect','--format','{{index .Config.Labels "com.docker.compose.project"}}',cid],cwd=ROOT).decode().strip();assert owner==state()['project']
        p=subprocess.run(['docker','logs',cid],cwd=ROOT,capture_output=True,check=True);(logs/(service+'.log')).write_bytes(p.stdout+p.stderr)
        if service in ['api','web']:
            image=subprocess.check_output(['docker','inspect','--format','{{.Config.Image}}',cid],cwd=ROOT).decode().strip();assert image.startswith(state()['project']+'-');images.append(image)
    subprocess.run(compose()+['cp','web:/usr/share/nginx/html/.',str(build)],cwd=ROOT,check=True,capture_output=True)
    archive=target/'images.tar';subprocess.run(['docker','save','-o',str(archive),*images],cwd=ROOT,check=True,capture_output=True)
    manifest=dict(version=1,build=[str(build)],logs=[str(logs)],images=[str(archive)])
    (target/'manifest.json').write_text(json.dumps(manifest),encoding='utf-8');return target/'manifest.json'
if __name__=='__main__':print(main(sys.argv[1]))
