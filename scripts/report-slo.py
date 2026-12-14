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
args = parser.parse_args()

if not re.fullmatch(r"[1-9][0-9]*(?:h|d)", args.window):
    raise SystemExit("Use a window such as 1h, 24h, 7d or 30d")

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
        for row in rows
        if row.get("metric", {}).get("region")
    }

print("ATLAS SLO EVIDENCE REPORT")
print("Evaluation:", datetime.now(timezone.utc).isoformat())
print("Window:", args.window)
print("Source: Prometheus raw stored samples")
print("")

scrapes = query(
    f'count_over_time(up{{job="atlas-controller"}}[{args.window}])'
)
scrape_count = int(float(scrapes[0]["value"][1])) if scrapes else 0
print("Controller scrape samples:", scrape_count)

metrics = {
    "Application": "atlas_application_up",
    "Database": "atlas_database_up",
}

for label, metric in metrics.items():
    print(f"\n--- {label} ---")
    counts = value_map(query(
        f'count_over_time({metric}{{job="atlas-controller"}}[{args.window}])'
    ))
    averages = value_map(query(
        f'avg_over_time({metric}{{job="atlas-controller"}}[{args.window}])'
    ))
    minimums = value_map(query(
        f'min_over_time({metric}{{job="atlas-controller"}}[{args.window}])'
    ))
    maximums = value_map(query(
        f'max_over_time({metric}{{job="atlas-controller"}}[{args.window}])'
    ))

    for region in REGIONS:
        count = int(counts.get(region, 0))
        average = averages.get(region)
        coverage = count / scrape_count * 100 if scrape_count else None

        # Binary metrics must contain only 0 and 1.
        binary = (
            average is not None
            and minimums.get(region) in (0.0, 1.0)
            and maximums.get(region) in (0.0, 1.0)
        )

        print(f"{region}:")
        print(f"  Actual metric samples: {count}")
        print(f"  Controller scrape samples: {scrape_count}")
        print(f"  Sample coverage: {coverage:.2f}%"
              if coverage is not None else "  Sample coverage: N/A")
        if binary:
            print(f"  Availability among observed samples: {average * 100:.4f}%")
        else:
            print("  Availability: N/A (missing or non-binary metric data)")

print("\nMissing metric samples are not counted as uptime.")
print("Coverage compares metric samples with observed controller scrapes.")
print("This is sampled evidence, not a contractual SLA.")
print("Prometheus retention currently limits history to 15 days.")
