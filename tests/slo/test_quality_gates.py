import json
import subprocess
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse, parse_qs

SCRIPT = "scripts/report-slo.py"


class PrometheusMock(BaseHTTPRequestHandler):
    scenario = "healthy"

    def do_GET(self):
        query = parse_qs(urlparse(self.path).query).get("query", [""])[0]
        results = []

        if query.startswith("count_over_time(up{"):
            results = [{
                "metric": {"job": "atlas-controller"},
                "value": [0, "100"]
            }]
        else:
            metric = (
                "atlas_application_up"
                if "atlas_application_up" in query
                else "atlas_database_up"
            )

            operation = query.split("(", 1)[0]

            for region in ("Frankfurt", "Mumbai", "Singapore"):
                if self.scenario == "missing" and region == "Mumbai":
                    continue

                value = "100"

                if operation == "avg_over_time":
                    value = (
                        "0.9"
                        if self.scenario == "degraded"
                        and region == "Mumbai"
                        else "1"
                    )

                elif operation == "min_over_time":
                    value = (
                        "-1"
                        if self.scenario == "unknown"
                        and metric == "atlas_database_up"
                        and region == "Mumbai"
                        else "0"
                        if self.scenario == "degraded"
                        and region == "Mumbai"
                        else "1"
                    )

                elif operation == "max_over_time":
                    value = "1"

                elif operation == "count_over_time":
                    value = "100"

                results.append({
                    "metric": {"region": region},
                    "value": [0, value]
                })

        body = json.dumps({
            "status": "success",
            "data": {"resultType": "vector", "result": results}
        }).encode()

        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


class SLOQualityGateTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = ThreadingHTTPServer(
            ("127.0.0.1", 0), PrometheusMock
        )
        cls.thread = threading.Thread(
            target=cls.server.serve_forever, daemon=True
        )
        cls.thread.start()
        cls.url = f"http://127.0.0.1:{cls.server.server_port}"

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown()
        cls.server.server_close()
        cls.thread.join(timeout=5)

    def run_report(self, scenario):
        PrometheusMock.scenario = scenario
        return subprocess.run(
            [
                "python3", SCRIPT,
                "--url", self.url,
                "--window", "1h",
                "--min-coverage", "0",
                "--strict"
            ],
            capture_output=True,
            text=True,
            timeout=30
        )

    def test_healthy_metrics_pass(self):
        result = self.run_report("healthy")
        self.assertEqual(
            result.returncode, 0,
            result.stdout + result.stderr
        )

    def test_missing_region_fails(self):
        result = self.run_report("missing")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Mumbai", result.stdout)

    def test_unknown_database_value_fails(self):
        result = self.run_report("unknown")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unknown metric values", result.stdout)

    def test_degraded_region_fails(self):
        result = self.run_report("degraded")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("90.0000%", result.stdout)
        self.assertIn("availability 90.00%", result.stdout)
        self.assertIn("below 99.00%", result.stdout)

    def test_recovery_restores_healthy_metrics(self):
        result = self.run_report("recovered")
        self.assertEqual(
            result.returncode, 0,
            result.stdout + result.stderr
        )
        self.assertIn("All regional metric checks passed.", result.stdout)


if __name__ == "__main__":
    unittest.main(verbosity=2)
