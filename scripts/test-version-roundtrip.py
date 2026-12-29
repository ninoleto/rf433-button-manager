"""Open one synthetic database with stable, candidate and stable again.

Both executables must be trusted project builds. Demo mode only, loopback,
temporary state, no system service, receiver, or real webhook.
"""
import json
import socket
import subprocess
import sys
import tempfile
import time
from contextlib import contextmanager
from pathlib import Path
from urllib.error import URLError
from urllib.request import ProxyHandler, Request, build_opener


@contextmanager
def demo(binary, root):
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        address = '127.0.0.1:' + str(sock.getsockname()[1])
    process = subprocess.Popen([str(binary), '--demo', '--listen', address, '--data-dir', str(root)],
                               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        client = build_opener(ProxyHandler({}))
        for _ in range(100):
            if process.poll() is not None:
                raise RuntimeError('Demo failed to start')
            try:
                with client.open('http://' + address + '/healthz', timeout=2) as res:
                    if res.status == 200:
                        break
            except URLError:
                time.sleep(0.05)
        else:
            raise RuntimeError('Demo startup timed out')
        token = (root / 'management.token').read_text().strip()

        def call(route, method='GET', obj=None):
            data = None if obj is None else json.dumps(obj).encode()
            request = Request('http://' + address + '/api/' + route, method=method, data=data,
                              headers={'Content-Type': 'application/json', 'Authorization': 'Bearer ' + token})
            with client.open(request, timeout=5) as res:
                return json.load(res)
        assert call('state')['demo'] is True
        yield call
    finally:
        process.terminate()
        try:
            process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
            raise


def check(stable, candidate):
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        with demo(stable, root) as api:
            assert api('state')['version'] in ('0.4.0', '0.5.0-dev.1', '0.5.0-dev.2', '0.5.0-dev.3', '0.5.0-dev.4')
            api('remotes', 'POST', {'name': 'Synthetic', 'columns': 3, 'button_count': 9})
            cfg = api('backup')
            for i, button in enumerate(cfg['remotes'][0]['buttons']):
                button['signature'] = json.dumps({'codes': ['{24}%06x' % (400+i)], 'model': 'Fixture'},
                                                 separators=(',', ':'), sort_keys=True)
                button['identity_fields'] = ['codes']
                button['debounce_ms'] = 550 + i
                button['webhook']['url'] = 'http://127.0.0.1:8123/fixture/' + str(i)
            api('restore', 'POST', cfg)
            for i, button in enumerate(cfg['remotes'][0]['buttons']):
                if i % 2 == 0:
                    button['enabled'] = True
                    api('buttons/' + button['id'], 'PUT', button)
            baseline = api('backup')
            assert baseline == cfg
            token = (root / 'management.token').read_bytes()
        for binary in [candidate, stable]:
            with demo(binary, root) as api:
                version = api('state')['version']
                assert version == subprocess.check_output([str(binary), '--version'], text=True).strip()
                assert token == (root / 'management.token').read_bytes()
                assert api('backup') == baseline
                assert api('state')['remotes'] == baseline['remotes']
                if version.startswith('0.5.'):
                    assert api('sensors?history=1') == {}
                    assert api('backup') == baseline
                print(version, 'preserved all nine synthetic mappings, flags, settings and token')


if __name__ == '__main__':
    check(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve())
