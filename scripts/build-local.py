#!/usr/bin/env python3
"""Build reviewed local source; never bootstrap, extract keys, or fetch updates."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]

def run(args, **kwargs):
    subprocess.run(args, check=True, **kwargs)

def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--install', action='store_true')
    args = ap.parse_args()
    if os.geteuid() == 0:
        raise SystemExit('Build and install as the desktop user, without sudo.')
    library = ROOT / '.build/libWCDB.dylib'
    if not library.is_file():
        raise SystemExit('First run python3 scripts/prepare-release-inputs.py')
    out = ROOT / '.build/local-dist'
    out.mkdir(parents=True, exist_ok=True)
    commit = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
    env = dict(os.environ, CGO_ENABLED='1')
    run(['go', 'build', '-trimpath', '-ldflags', '-X main.securityProfile=local -X main.sourceCommit=' + commit,
         '-o', str(out / 'wechat-local'), './cmd/wechat-cli'], cwd=ROOT, env=env)
    run(['go', 'build', '-trimpath', '-o', str(out / 'wxkey-local'), './cmd/wxkey'], cwd=ROOT / 'local/wxkey', env=env)
    shutil.copy2(library, out / library.name)
    for name in ('wechat-local', 'wxkey-local', library.name):
        run(['/usr/bin/codesign', '--force', '--sign', '-', str(out / name)])
    manifest = {'source_commit': commit, 'security_profile': 'local',
                'dirty_source': bool(subprocess.check_output(['git', 'status', '--porcelain'], cwd=ROOT)),
                'artifacts': {p.name: digest(p) for p in out.iterdir() if p.name != 'local-manifest.json'}}
    (out / 'local-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    if args.install:
        dest = Path.home() / '.local/share/wechat-local'
        bindir = Path.home() / '.local/bin'
        bindir.mkdir(parents=True, exist_ok=True)
        dest.mkdir(parents=True, exist_ok=True, mode=0o700)
        if dest.is_symlink():
            raise SystemExit('Refusing a symlink installation directory')
        for name in ('wechat-local', 'wxkey-local'):
            link = bindir / name
            if link.exists() or link.is_symlink():
                if not link.is_symlink() or link.resolve() != dest / name:
                    raise SystemExit('Refusing to replace unrelated command: ' + str(link))
        # Replace complete files atomically; do not change a running Mach-O in place.
        for source in out.iterdir():
            fd, tmp = tempfile.mkstemp(prefix='.stage-', dir=dest)
            os.close(fd)
            try:
                shutil.copy2(source, tmp)
                os.replace(tmp, dest / source.name)
            finally:
                if os.path.exists(tmp): os.unlink(tmp)
        for name in ('wechat-local', 'wxkey-local'):
            link = bindir / name
            if not link.is_symlink(): link.symlink_to(dest / name)
        print('Installed:', dest)
    print(json.dumps(manifest, indent=2))

if __name__ == '__main__':
    main()
