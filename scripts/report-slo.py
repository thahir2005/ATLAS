#!/usr/bin/env python3
import argparse
import json
import re
import urllib.parse
import urllib.request
from datetime import datetime, timezone

REGIONS = ("Frankfurt", "Mumbai", "Singapore")

parser = argparse.ArgumentParser()
parser.add_argument("--window", default="24h")
parser.add_argument("--url", default="http://127.0.0.1:9090")
parser.add_argument("--min-coverage", type=float, default=95.0)
parser.add_argument("--min-availability", type=float, default=99.0)
parser.add_argument("--strict", action="store_true")
args = parser.parse_args()

if not re.fullmatch(r"[1-9][0-9]*(?:h|d)", args.window):
    raise SystemExit("Use a window such as 1h, 24h, 7d or 30d")
if not 0 <= args.min_coverage <= 100:
    raise SystemExit("--min-coverage must be between 0 and 100")
if not 0 <= args.min_availability <= 100:
    raise SystemExit("--min-availability must be between 0 and 100")

def query(promql):
    params = urllib.parse.urlencode({"query": promql})
    url = args.url.rstrip("/") + "/api/v1/query?" + params
    with urllib.request.urlopen(url, timeout=30) as response:
        result = json.load(response)
    if result.get("status") != "success":
        raise RuntimeError(result.get("error", "Prometheus query failed"))
    return result["data"]["result"]

def value_map(rows):
    return {
        row.get("metric", {}).get("region"): float(row["value"][1])
        for row in rows if row.get("metric", {}).get("region")
    }

print("ATLAS SLO EVIDENCE REPORT")
print("Evaluation:", datetime.now(timezone.utc).isoformat())
print("Window:", args.window)
print("Minimum coverage:", f"{args.min_coverage:.2f}%")
print("Minimum availability:", f"{args.min_availability:.2f}%")
print("Strict quality gates:", args.strict)

scrapes = query(
    f'count_over_time(up{{job="atlas-controller"}}[{args.window}])'
)
scrape_count = int(float(scrapes[0]["value"][1])) if scrapes else 0
print("Controller scrape samples:", scrape_count)

failures = []
metrics = {
    "Application": "atlas_application_up",
    "Database": "atlas_database_up",
}

if scrape_count == 0:
    failures.append("Controller has no scrape samples.")

for label, metric in metrics.items():
    print(f"\n--- {label} ---")
    selector = f'{metric}{{job="atlas-controller"}}'
    counts = value_map(query(f'count_over_time({selector}[{args.window}])'))
    averages = value_map(query(f'avg_over_time({selector}[{args.window}])'))
    minimums = value_map(query(f'min_over_time({selector}[{args.window}])'))
    maximums = value_map(query(f'max_over_time({selector}[{args.window}])'))

    for region in REGIONS:
        count = int(counts.get(region, 0))
        average = averages.get(region)
        coverage = count / scrape_count * 100 if scrape_count else 0
        binary = (
            average is not None
            and minimums.get(region) in (0.0, 1.0)
            and maximums.get(region) in (0.0, 1.0)
        )

        print(f"{region}:")
        print(f"  Metric samples: {count}")
        print(f"  Controller scrape samples: {scrape_count}")
        print(f"  Sample coverage: {coverage:.2f}%")
        print(
            f"  Availability among observed samples: {average * 100:.4f}%"
            if binary else "  Availability: N/A (missing or non-binary data)"
        )

        if count == 0:
            failures.append(f"{label}/{region}: metric series missing.")
        if coverage < args.min_coverage:
            failures.append(
                f"{label}/{region}: coverage {coverage:.2f}% "
                f"is below {args.min_coverage:.2f}%."
            )
        if not binary:
            failures.append(f"{label}/{region}: missing or unknown metric values.")
        if average is not None and average * 100 < args.min_availability:
            failures.append(
                f"{label}/{region}: availability {average * 100:.2f}% "
                f"is below {args.min_availability:.2f}%."
            )

print("\nMissing samples are never counted as uptime.")
print("Coverage compares metric samples with observed controller scrapes.")
print("This is sampled evidence, not a contractual SLA.")

if failures:
    print("\nQUALITY GATE FAILURES:")
    for failure in failures:
        print("FAIL:", failure)
    if args.strict:
        raise SystemExit(1)
else:
    print("\nAll regional metric checks passed.")

if failures and not args.strict:
    print("WARNING: Run with --strict to fail the process on quality gate violations.")
