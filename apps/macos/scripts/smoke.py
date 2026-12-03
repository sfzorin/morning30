#!/usr/bin/env python3
"""Launch the actual desktop window against a loopback guest/OAuth fixture on a Mac."""
import http.server
import json
import os
from pathlib import Path
import subprocess
import tempfile
import threading

ROOT = Path(__file__).resolve().parents[1]
START = b'''<a id="guest" href="/guest">Continue as guest</a><script>document.getElementById('guest').click()</script>'''
GUEST = b'''<p data-google-auth-error hidden>Try again</p><a id="google" href="/auth/google/start">Google</a>
<script>document.getElementById('google').click(); const timer=setInterval(()=>{if (!document.querySelector('[data-google-auth-error]').hidden){ clearInterval(timer); location.assign('/done'); }},50)</script>'''


class Fixture(http.server.BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_GET(self):
        content_type = 'text/html; charset=utf-8'
        self.server.calls.append((self.path, self.headers.get('Cookie'), self.headers.get('X-Morning30-Auth'), self.headers.get('User-Agent', '')))
        if self.path == '/':
            body = START
        elif self.path == '/guest':
            body = GUEST
        elif self.path == '/auth/google/start':
            content_type = 'application/json'
            # A non-Google provider URL must be refused before opening a system sign-in window.
            body = json.dumps({'authorization_url':'https://invalid.example/not-google'}).encode()
        elif self.path == '/done':
            body = b'Done'; self.server.finished.set()
        else:
            self.send_error(404); return
        self.send_response(200)
        self.send_header('Content-Type', content_type)
        if self.path == '/': self.send_header('Set-Cookie', 'local_fixture=1; Path=/; HttpOnly; SameSite=Lax')
        self.end_headers(); self.wfile.write(body)


def main():
    with tempfile.TemporaryDirectory(prefix='morning30-mac-smoke-') as temp:
        work = Path(temp)
        # The temporary bundle never shares a container or a signing identity with the release.
        subprocess.run(['xcodebuild', '-project', str(ROOT/'Morning30Mac.xcodeproj'), '-scheme', 'Morning30Mac', '-configuration', 'Debug', '-derivedDataPath', str(work/'build'), '-destination', 'platform=macOS,variant=Mac Catalyst', 'PRODUCT_BUNDLE_IDENTIFIER=com.morning30.mac.smoke', 'CODE_SIGNING_ALLOWED=NO', 'build'], check=True, stdout=subprocess.DEVNULL)
        app = work/'build/Build/Products/Debug-maccatalyst/morning30.app'
        subprocess.run(['codesign', '--force', '--sign', '-', '--options', 'runtime', '--entitlements', str(ROOT/'Morning30Mac/Desktop.entitlements'), str(app)], check=True)
        with http.server.ThreadingHTTPServer(('127.0.0.1', 0), Fixture) as server:
            server.calls = []; server.finished = threading.Event()
            threading.Thread(target=server.serve_forever, daemon=True).start()
            env = dict(os.environ, MORNING30_TEST_ORIGIN=f'http://localhost:{server.server_port}/')
            process = subprocess.Popen([str(app/'Contents/MacOS/morning30')], env=env)
            try:
                if not server.finished.wait(45):
                    raise RuntimeError(f'Window did not finish the local flow; exit={process.poll()}, paths={[row[0] for row in server.calls]}')
            finally:
                if process.poll() is None: process.terminate()
                process.wait(timeout=10); server.shutdown()
            assert any(path=='/guest' and cookie=='local_fixture=1' for path,cookie,_,_ in server.calls)
            assert any(path=='/auth/google/start' and cookie=='local_fixture=1' and mode=='ios' and 'morning30-mac' in ua for path,cookie,mode,ua in server.calls)
            assert not any('morning30-apple-auth' in ua or 'morning30-ios' in ua for _,_,_,ua in server.calls)
    print('PASS actual Catalyst window, guest cookie, local OAuth handoff with same cookie, invalid provider rejection; no external identity provider contacted.')


if __name__ == '__main__':
    main()
