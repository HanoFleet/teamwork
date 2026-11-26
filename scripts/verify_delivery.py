"""Build or inspect local A-stage OCI candidates, and verify their byte identity."""
import argparse
import hashlib
import json
import re
import subprocess
import tarfile
from datetime import datetime, timezone
from pathlib import Path


def command(*args):
    return subprocess.check_output(args, text=True, encoding='utf-8').strip()


def digest(stream):
    return 'sha256:' + hashlib.file_digest(stream, 'sha256').hexdigest()


def oci(path, image_id, platform):
    with tarfile.open(path) as archive:
        def blob(value, read=False):
            if not re.fullmatch(r'sha256:[0-9a-f]{64}', value):
                raise ValueError('Invalid OCI digest')
            with archive.extractfile('blobs/sha256/' + value[7:]) as data:
                if digest(data) != value:
                    raise ValueError('OCI digest mismatch')
                if read:
                    data.seek(0)
                    return json.load(data)

        def manifests(descriptor, engine_index=False):
            engine_index = engine_index or descriptor['digest'] == image_id
            doc = blob(descriptor['digest'], read=True)
            if 'manifests' in doc:
                for child in doc['manifests']:
                    target = child.get('platform', {})
                    if not target or (target.get('os'),target.get('architecture')) == tuple(platform):
                        yield from manifests(child, engine_index)
            elif 'layers' in doc and (engine_index or doc['config']['digest'] == image_id):
                config = blob(doc['config']['digest'], read=True)
                if (config.get('os'),config.get('architecture')) != tuple(platform):
                    return
                for layer in doc['layers']:
                    blob(layer['digest'])
                yield descriptor['digest'], doc['config']['digest']

        with archive.extractfile('index.json') as index:
            descriptors = json.load(index)['manifests']
        matches = {value for item in descriptors for value in manifests(item)}
        if len(matches) != 1:
            raise ValueError('Expected exactly one OCI manifest for the engine image and platform')
        return matches.pop()


def verify(record, archive):
    with archive.open('rb') as stream:
        if digest(stream) != record['archive_digest']:
            raise ValueError('Archive digest mismatch')
    if not re.fullmatch(r'[0-9a-f]{40}', record['source_sha']):
        raise ValueError('Invalid source SHA')
    if record['tag'].rsplit(':', 1)[-1] != 'sha-' + record['source_sha']:
        raise ValueError('Tag and source SHA differ')
    image_id = command('docker', 'image', 'inspect', '--format', '{{.Id}}', record['tag'])
    platform = command('docker','image','inspect','--format','{{.Os}} {{.Architecture}}',record['tag']).split()
    if platform != record['platform'] or image_id != record['image_id']:
        raise ValueError('Engine image or platform does not match delivery record')
    if oci(archive, image_id, platform) != (record['manifest_digest'], record['config_digest']):
        raise ValueError('Image identity does not match delivery record')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=['build', 'record', 'verify'])
    parser.add_argument('directory', type=Path)
    parser.add_argument('--project', required=True)
    parser.add_argument('--sha', required=True)
    parser.add_argument('--api')
    parser.add_argument('--web')
    args = parser.parse_args()
    if not re.fullmatch(r'[a-z0-9][a-z0-9-]+', args.project) or not re.fullmatch(r'[a-f0-9]{40}', args.sha):
        parser.error('Invalid project or source SHA')
    if args.mode != 'verify':
        if command('git', 'rev-parse', 'HEAD') != args.sha or command('git', 'status', '--porcelain', '--', 'backend', 'frontend', 'docker-compose.yml'):
            parser.error('Build source must match the requested commit')
        args.directory.mkdir(parents=True, exist_ok=False)
    for service in ('api', 'web'):
        archive = args.directory / (service + '.tar')
        metadata = args.directory / (service + '.json')
        tag = f'{args.project}-{service}:sha-{args.sha}'
        if args.mode == 'verify':
            record = json.loads(metadata.read_text(encoding='utf-8'))
            if record['source_sha'] != args.sha or record['tag'] != tag:
                raise ValueError('Unexpected source SHA or project tag')
        else:
            context = 'backend' if service == 'api' else 'frontend'
            source = getattr(args, service)
            if args.mode == 'build':
                subprocess.run(['docker', 'build', '--label', 'org.opencontainers.image.revision='+args.sha, '-t', tag, context], check=True)
            else:
                if source != f'{args.project}-{service}:{args.sha}':
                    parser.error('Only the matching isolated deployment image can be recorded')
                subprocess.run(['docker', 'tag', source, tag], check=True)
            subprocess.run(['docker', 'save', '-o', str(archive), tag], check=True)
            image_id = command('docker', 'image', 'inspect', '--format', '{{.Id}}', tag)
            platform = command('docker','image','inspect','--format','{{.Os}} {{.Architecture}}',tag).split()
            manifest_digest,config_digest = oci(archive,image_id,platform)
            with archive.open('rb') as stream:
                record = dict(source_sha=args.sha, source_mode=args.mode, tag=tag, image_id=image_id,
                              archive_digest=digest(stream), manifest_digest=manifest_digest,
                              config_digest=config_digest, platform=platform,
                              recorded_utc=datetime.now(timezone.utc).isoformat(),
                              build_configuration=context+'/Dockerfile',
                              docker_server=command('docker', 'version', '--format', '{{.Server.Version}}'),
                              scope='local A candidate' if args.mode == 'record' else 'CI candidate')
            metadata.write_text(json.dumps(record, indent=2), encoding='utf-8')
        verify(record, archive)
        print(service, record['manifest_digest'], record['image_id'])


if __name__ == '__main__':
    main()
