"""Record an owned Compose worker batch independently of the HTTP sampler."""

import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import subprocess
import time

from run import TASK_ID, percentile


def snapshot(container, tasks):
    literals = ",".join("'" + task + "'" for task in tasks)
    query = ("SELECT task_id,status,attempts,COALESCE(TIMESTAMPDIFF(MICROSECOND,started_at,finished_at),-1) "
             f"FROM grade_tasks WHERE task_id IN ({literals}) ORDER BY task_id;")
    args = ["docker", "exec", "-i", container, "sh", "-c",
            'MYSQL_PWD="$MYSQL_PASSWORD" mysql -N -u"$MYSQL_USER" -D"$MYSQL_DATABASE"']
    raw = subprocess.run(args, input=query, text=True, capture_output=True, timeout=10, check=True).stdout
    result = {}
    for row in raw.splitlines():
        task, status, attempts, duration_us = row.split("\t")
        result[task] = dict(status=status, attempts=int(attempts), duration_us=int(duration_us))
    if set(result) != set(tasks):
        raise ValueError("worker batch does not match owned database")
    return result


def observe(container, tasks, seconds, output):
    if seconds <= 0 or not tasks or len(tasks) != len(set(tasks)) or any(not TASK_ID.fullmatch(t) for t in tasks):
        raise ValueError("expected a positive interval and distinct task IDs")
    project = os.environ["BENCH_PROJECT"]
    if not project.startswith(("teamwork-b23-", "teamwork-tests-")):
        raise ValueError("expected an isolated test project")
    labels = subprocess.check_output(["docker", "inspect", "--type", "container", "--format",
                                     "{{json .Config.Labels}}", container], text=True, timeout=10)
    labels = json.loads(labels)
    if labels.get("com.docker.compose.project") != project or labels.get("com.docker.compose.service") != "db":
        raise ValueError("expected that project's database container")
    output.mkdir(parents=True, exist_ok=False)
    started = time.monotonic()
    terminal = {"succeeded", "dead", "failed"}
    last = initial = snapshot(container, tasks)
    with (output / "snapshots.jsonl").open("x", encoding="utf-8") as sink:
        while True:
            states = [x["status"] for x in last.values()]
            sink.write(json.dumps({"utc": datetime.now(timezone.utc).isoformat(), "tasks": last,
                                   "pending_count": states.count("pending"), "running_count": states.count("running")}) + "\n")
            remaining = seconds - (time.monotonic() - started)
            if remaining <= 0:
                break
            time.sleep(min(1, remaining))
            last = snapshot(container, tasks)
    observed_duration = time.monotonic() - started
    completed = [v for task, v in last.items() if initial[task]["status"] not in terminal and v["status"] in terminal]
    successes = [v for v in completed if v["status"] == "succeeded"]
    duration_ms = [v["duration_us"]/1000 for v in successes if v["duration_us"] >= 0]
    summary = dict(duration_seconds=observed_duration, completed=len(completed), succeeded=len(successes),
                   failed=len(completed)-len(successes), succeeded_per_second=len(successes)/observed_duration,
                   processing_p95_ms=percentile(duration_ms, .95),
                   retries_observed=sum(max(0, (v["attempts"] - 1) - max(0, initial[t]["attempts"] - 1)) for t, v in last.items()),
                   pending_at_end=sum(v["status"] == "pending" for v in last.values()),
                   running_at_end=sum(v["status"] == "running" for v in last.values()))
    (output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db-container", required=True)
    parser.add_argument("--task-file", type=Path, required=True)
    parser.add_argument("--seconds", type=int, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    observe(args.db_container, json.loads(args.task_file.read_text(encoding="utf-8")), args.seconds, args.output)
