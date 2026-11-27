#!/usr/bin/env python3
"""Verify installed/build policy without reading personal data or authorizing UI."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--directory', type=Path, required=True)
    args = ap.parse_args()
    with tempfile.TemporaryDirectory(prefix='wechat-local-verify-') as home:
        env = dict(os.environ, HOME=home, USERPROFILE=home,
                   WECHAT_CLI_CONFIG=home + '/config.json',
                   WECHAT_CLI_STATE_DIR=home + '/state',
                   WECHAT_CLI_STRICT_READ_ONLY='0', WX_MCP_STRICT_READ_ONLY='0',
                   WECHAT_CLI_NO_KEYCHAIN_MIGRATE='1')
        env.pop('WXKEY_LOCAL_INTERNAL', None)
        cases = [
            ('wechat-local', ['update'], 'local_policy'),
            ('wechat-local', ['call', 'keychain_handoff'], 'local_policy'),
            ('wechat-local', ['asr', 'setup'], 'ASR setup writes'),
            ('wechat-local', ['resolve-chat', 'SyntheticContact'], 'local_initialization_required'),
            ('wxkey-local', ['bootstrap'], 'administrator passwords are never stored'),
            ('wxkey-local', ['scan'], 'raw key commands are internal only'),
            ('wxkey-local', ['resign-wechat'], 'installed WeChat signature is disabled'),
        ]
        p = subprocess.run([str(args.directory / 'wechat-local'), '--version'],
                           env=env, capture_output=True, text=True, check=True, timeout=10)
        version = json.loads(p.stdout)['data']
        assert version['security_profile'] == 'local', version
        for binary, command, expected in cases:
            p = subprocess.run([str(args.directory / binary)] + command,
                               env=env, capture_output=True, text=True, timeout=10)
            assert p.returncode != 0 and expected in p.stdout + p.stderr, (command, p.returncode, p.stdout, p.stderr)
        assert not Path(home, 'config.json').exists(), 'policy probe wrote config'
        assert not Path(home, 'state').exists(), 'policy probe wrote state'
        print(json.dumps({'ok': True, 'version': version, 'policy_checks': len(cases),
                          'personal_data_read': False}))

if __name__ == '__main__':
    main()
