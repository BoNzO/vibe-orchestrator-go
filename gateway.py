import os
import json
import hmac
import threading
import urllib.request
import urllib.error
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

UPSTREAM = 'https://opencode.ai/inference/go/v1/chat/completions'
API_KEY = os.environ['OPENCODE_GO_API_KEY']
AGENT_TOKEN = os.environ['AGENT_TOKEN']
SESSION_ID = os.environ['SESSION_ID']
MODEL = os.environ['ALLOWED_MODEL']
MAX_REQUESTS = int(os.environ.get('MAX_REQUESTS', '10'))
requests_used = 0
lock = threading.Lock()

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None

opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())

class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def reply(self, status, message):
        body = json.dumps({'error': {'message': message}}).encode()
        self.send_response(status)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        global requests_used
        if self.path != '/v1/chat/completions':
            self.reply(404, 'ENDPOINT_DENIED')
            return
        if not hmac.compare_digest(self.headers.get('Authorization', ''), 'Bearer ' + AGENT_TOKEN):
            self.reply(401, 'AUTH_DENIED')
            return
        try:
            size = int(self.headers.get('Content-Length', 0))
            if not 0 < size <= 4 * 1024 * 1024:
                self.reply(413, 'BODY_SIZE_DENIED')
                return
            body = self.rfile.read(size)
            data = json.loads(body)
            if not isinstance(data, dict):
                raise ValueError()
        except Exception:
            self.reply(400, 'INVALID_REQUEST')
            return
        if data.get('model') != MODEL:
            print('MODEL_DENIED', flush=True)
            self.reply(403, 'MODEL_DENIED')
            return
        with lock:
            if requests_used >= MAX_REQUESTS:
                print('BUDGET_EXHAUSTED', flush=True)
                self.reply(429, 'BUDGET_EXHAUSTED')
                return
            requests_used += 1
            request_number = requests_used
        print('REQUEST', request_number, 'model=', MODEL, 'stream=', data.get('stream'), flush=True)
        request = urllib.request.Request(UPSTREAM, data=body, headers={
            'Authorization': 'Bearer ' + API_KEY,
            'Content-Type': 'application/json',
            'User-Agent': 'vibe-orchestrator-m0/0.1',
            'x-opencode-session': SESSION_ID,
            'Accept-Encoding': 'identity',
        }, method='POST')
        try:
            response = opener.open(request, timeout=90)
        except urllib.error.HTTPError as exc:
            print('UPSTREAM_HTTP_ERROR', exc.code, flush=True)
            self.reply(exc.code, 'UPSTREAM_HTTP_ERROR')
            return
        except Exception:
            print('UPSTREAM_CONNECTION_ERROR', flush=True)
            self.reply(502, 'UPSTREAM_CONNECTION_ERROR')
            return
        try:
            with response:
                self.send_response(response.status)
                self.send_header('Content-Type', response.headers.get('Content-Type', 'application/json'))
                self.send_header('Connection', 'close')
                self.end_headers()
                for line in response:
                    if line.startswith(b'data:'):
                        try:
                            event = json.loads(line[5:])
                            if event.get('usage'):
                                print('USAGE', json.dumps(event['usage']), flush=True)
                        except Exception:
                            pass
                    self.wfile.write(line)
                    self.wfile.flush()
                print('UPSTREAM_COMPLETE', request_number, flush=True)
        except Exception:
            print('STREAM_INTERRUPTED', request_number, flush=True)
        finally:
            self.close_connection = True

server = ThreadingHTTPServer(('0.0.0.0', 8080), Handler)
print('GATEWAY_READY', flush=True)
server.serve_forever()
