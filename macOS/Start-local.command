#!/bin/zsh
# Optional localhost origin for MX.html. Requires an existing Python 3.
cd "${0:A:h}" || exit 1
if ! command -v python3 >/dev/null || ! python3 --version >/dev/null 2>&1; then
  echo "Python 3 unavailable. Open MX.html directly in Chrome."
  exit 1
fi
exec python3 -I - <<'PY'
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import subprocess
address = ('127.0.0.1', 38731)
host = '%s:%s' % address
origin = 'http://' + host + '/'

class MousePage(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.headers.get('Host') != host or self.path != '/':
            self.send_error(404)
            return
        page = Path('MX.html').read_bytes()
        self.send_response(200)
        self.send_header('Content-Type', 'text/html; charset=utf-8')
        self.send_header('Content-Length', str(len(page)))
        self.send_header('X-Frame-Options', 'DENY')
        self.send_header('Cache-Control', 'no-store')
        self.end_headers()
        self.wfile.write(page)
with ThreadingHTTPServer(address, MousePage) as server:
    print('Mouse studio at', origin, '· Press Control-C to stop.', flush=True)
    subprocess.run(['open', '-a', 'Google Chrome', origin], check=False)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
PY
