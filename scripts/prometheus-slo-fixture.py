from http.server import BaseHTTPRequestHandler, HTTPServer

METRICS = """# HELP atlas_application_up Regional application health
# TYPE atlas_application_up gauge
atlas_application_up{region="Frankfurt"} 1
atlas_application_up{region="Mumbai"} 1
atlas_application_up{region="Singapore"} 1
# HELP atlas_database_up Regional database health
# TYPE atlas_database_up gauge
atlas_database_up{region="Frankfurt"} 1
atlas_database_up{region="Mumbai"} 1
atlas_database_up{region="Singapore"} 1
"""

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != "/metrics":
            self.send_error(404)
            return
        body = METRICS.encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/plain; version=0.0.4")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass

HTTPServer(("0.0.0.0", 9101), Handler).serve_forever()
