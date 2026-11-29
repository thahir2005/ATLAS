from http.server import BaseHTTPRequestHandler, HTTPServer
from datetime import datetime, timezone
import json

LOG = "/var/log/atlas-webhook/notifications.jsonl"

class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        payload = json.loads(self.rfile.read(length))
        record = {
            "received_at": datetime.now(timezone.utc).isoformat(),
            "payload": payload
        }
        with open(LOG, "a") as f:
            f.write(json.dumps(record) + "\n")
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"accepted")

    def log_message(self, *args):
        pass

HTTPServer(("127.0.0.1", 5001), Handler).serve_forever()
