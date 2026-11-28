"""Phase 3.6 candidate harness for an owned loopback Compose project."""

import argparse
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timezone
import hashlib
import itertools
import json
import math
import os
from pathlib import Path
import random
import re
import threading
import time
import urllib.error
import urllib.parse
import urllib.request


TASK_ID = re.compile(r"[0-9A-Z]{26}\Z")
STAGES = {"pending", "running", "succeeded", "failed", "dead"}


def parameters():
    stages = tuple(map(int, os.getenv("BENCH_CONCURRENCY", "1,5,10,20,50").split(",")))
    warmup = int(os.getenv("BENCH_WARMUP_SECONDS", "10"))
    duration = int(os.getenv("BENCH_SAMPLE_SECONDS", "60"))
    timeout = int(os.getenv("BENCH_TIMEOUT_SECONDS", "10"))
    repeats = int(os.getenv("BENCH_REPEATS", "3"))
    seed = int(os.getenv("BENCH_SEED", "20261123"))
    if not stages or tuple(sorted(set(stages))) != stages or min(stages) < 1:
        raise ValueError("concurrency must be positive and strictly increasing")
    if warmup < 0 or min(duration, timeout, repeats) < 1:
        raise ValueError("sample duration, timeout and repeats must be positive")
    return dict(concurrency=stages, warmup=warmup, duration=duration, timeout=timeout, repeats=repeats, seed=seed)


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class Client:
    def __init__(self, base, timeout):
        url = urllib.parse.urlsplit(base)
        if url.scheme != "http" or url.hostname != "127.0.0.1" or not url.port or url.path or url.query or url.fragment or url.username:
            raise ValueError("expected an owned loopback HTTP origin with a port")
        self.base = base
        self.timeout = timeout
        self.bearer = None
        self.local = threading.local()

    def request(self, method, path, payload=None):
        if not hasattr(self.local, "opener"):
            self.local.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
        headers = {"Content-Type": "application/json"}
        if self.bearer:
            headers["Authorization"] = "Bearer " + self.bearer
        req = urllib.request.Request(self.base + path, method=method, headers=headers,
                                     data=None if payload is None else json.dumps(payload).encode())
        try:
            response = self.local.opener.open(req, timeout=self.timeout)
        except urllib.error.HTTPError as error:
            response = error
        except OSError as error:
            reason = error.reason if isinstance(error, urllib.error.URLError) else error
            return 0, {"transport_failure": "timeout" if isinstance(reason, TimeoutError) else "transport"}, None
        with response:
            try:
                body = json.load(response)
            except TimeoutError:
                body = {"transport_failure": "timeout"}
            except (ValueError, OSError):
                body = {}
            return response.code, body if isinstance(body, dict) else {}, response.headers.get("X-Request-ID")

    def authenticate(self, user, password):
        status, body, _ = self.request("POST", "/api/login", {"username": user, "password": password})
        if status != 200 or not isinstance(body.get("token"), str) or not body["token"]:
            raise ValueError("fixture login failed")
        self.bearer = body["token"]
        status, identity, _ = self.request("GET", "/api/me")
        if status != 200 or identity.get("role") != "student":
            raise ValueError("fixture identity is not an active student")
        return identity


def validate_fixture(fixture):
    owners = fixture["submission_owners"]
    pool = fixture["grade_pool"]
    if len(pool) != len(set(pool)) or any(type(x) is not int or x < 1 for x in pool):
        raise ValueError("submission pool must contain distinct positive IDs")
    if any(owners.get(str(i)) != fixture["student_id"] for i in pool):
        raise ValueError("submission fixture contains an unowned or unknown ID")
    if set(pool) & set(fixture["already_graded"]):
        raise ValueError("submission pool contains IDs previously enqueued")
    if any(not TASK_ID.fullmatch(item["id"]) or item["status"] not in STAGES for item in fixture["tasks"]):
        raise ValueError("invalid task fixture")
    allowed = set(fixture["allowed_material_ids"])
    if any(item["mode"] not in ("keyword", "vector", "hybrid") or not item["query"] or
           not set(item["expected_ids"]) <= allowed for item in fixture["search"]):
        raise ValueError("invalid search fixture")


def jobs(fixture, route):
    if route == "grade":
        return [("POST", f"/api/submissions/{i}/grade", {}, i) for i in fixture["grade_pool"]]
    if route == "task":
        return [("GET", "/api/tasks/" + t["id"], None, t) for t in fixture["tasks"]]
    return [("POST", "/api/search", {"query": q["query"], "mode": q["mode"]}, q) for q in fixture["search"]]


def check_response(route, status, body, expected, allowed):
    if route == "grade":
        return (status == 202 and body.get("status") == "pending" and
                TASK_ID.fullmatch(str(body.get("task_id", ""))) is not None and
                not {"score", "feedback", "result"}.intersection(body))
    if route == "task":
        return status == 200 and body.get("task_id") == expected["id"] and body.get("status") == expected["status"]
    hits = body.get("hits")
    if status != 200 or not isinstance(hits, list) or body.get("mode") != expected["mode"]:
        return False
    if any(not isinstance(hit, dict) or type(hit.get("material_id")) is not int for hit in hits):
        return False
    ids = {hit["material_id"] for hit in hits}
    return ids <= allowed and set(expected["expected_ids"]) <= ids and (bool(expected["expected_ids"]) or not hits)


def preflight(client, fixture, user, password):
    validate_fixture(fixture)
    ready, value, _ = client.request("GET", "/ready")
    if ready != 200:
        raise ValueError("deployment not ready")
    identity = client.authenticate(user, password)
    if identity.get("id") != fixture["student_id"] or identity.get("class_id") != fixture["class_id"]:
        raise ValueError("fixture owner differs from the authenticated account")
    for route in ("task", "search"):
        for method, path, payload, expected in jobs(fixture, route):
            status, body, _ = client.request(method, path, payload)
            if not check_response(route, status, body, expected, set(fixture["allowed_material_ids"])):
                raise ValueError(f"{route} fixture did not pass correctness preflight")
    return {"status": "PASS", "ready_status": ready, "ready": value,
            "validated_tasks": len(fixture["tasks"]), "validated_queries": len(fixture["search"]),
            "validated_unused_submissions": len(fixture["grade_pool"])}


def percentile(values, quantile):
    if not values:
        return None
    return sorted(values)[math.ceil(len(values) * quantile) - 1]


def summarize(rows, duration):
    valid = sum(r["valid"] for r in rows)
    durations = [r["elapsed_ms"] for r in rows]
    completed_in_window = sum(r["valid"] and r["end_ms"] <= duration * 1000 for r in rows)
    return dict(samples=len(rows), valid=valid, errors=len(rows)-valid, error_rate=(len(rows)-valid)/len(rows),
                throughput=completed_in_window/duration, p50_ms=percentile(durations, .50),
                p95_ms=percentile(durations, .95), p99_ms=percentile(durations, .99))


def window(client, route, take, allowed, concurrency, duration, sink, warmup):
    start = time.perf_counter()
    deadline = start + duration
    lock = threading.Lock()

    def lane():
        rows = []
        while time.perf_counter() < deadline:
            with lock:
                job = next(take, None)
            if job is None:
                raise ValueError("unique submission pool exhausted before the window ended")
            method, path, payload, expected = job
            t0 = time.perf_counter()
            status, body, request_id = client.request(method, path, payload)
            t1 = time.perf_counter()
            row = {"start_ms": (t0 - start) * 1000, "end_ms": (t1 - start) * 1000,
                   "elapsed_ms": (t1 - t0) * 1000, "status": status,
                   "valid": check_response(route, status, body, expected, allowed), "request_id": request_id,
                   "stage": "warmup" if warmup else "sample"}
            if not row["valid"]:
                row["failure_kind"] = body.get("transport_failure", "http" if status >= 400 else "contract")
            if route == "search":
                row["mode"] = payload["mode"]
            if route == "grade":
                row["submission_id"] = expected
            with lock:
                sink.write(json.dumps(row) + "\n")
            rows.append(row)
        return rows

    with ThreadPoolExecutor(max_workers=concurrency) as pool:
        parts = [pool.submit(lane) for _ in range(concurrency)]
        rows = [row for part in parts for row in part.result()]
    if not rows:
        raise ValueError("window had no completed requests")
    result = summarize(rows, duration)
    if route == "search":
        result["by_mode"] = {mode: summarize([r for r in rows if r["mode"] == mode], duration)
                             for mode in sorted({r["mode"] for r in rows})}
    return result


def saturation(windows, stages):
    previous = None
    for stage in stages:
        group = [w for w in windows if w["concurrency"] == stage]
        rate = sum(w["throughput"] for w in group) / len(group)
        p95 = sum(w["p95_ms"] for w in group) / len(group)
        error = sum(w["errors"] for w in group) / sum(w["samples"] for w in group)
        if previous and (error > .01 or (previous[0] and rate < 1.05 * previous[0] and p95 > 1.20 * previous[1])):
            return stage
        previous = rate, p95
    return None


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fixture", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--route", required=True, choices=("grade", "task", "search"))
    parser.add_argument("--preflight-only", action="store_true")
    options = parser.parse_args()
    settings = parameters()
    fixture_bytes = options.fixture.read_bytes()
    fixture = json.loads(fixture_bytes)
    client = Client(os.environ["BENCH_ORIGIN"], settings["timeout"])
    test_jobs = jobs(fixture, options.route)
    if not test_jobs:
        raise ValueError("selected route has no fixture data")
    options.output.mkdir(parents=True, exist_ok=False)
    result = {"classification": "preflight" if options.preflight_only else "local candidate measurement",
              "route": options.route, "started_utc": datetime.now(timezone.utc).isoformat(),
              "settings": settings, "fixture_sha256": hashlib.sha256(fixture_bytes).hexdigest(),
              "script_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(), "windows": []}
    try:
        result["preflight"] = preflight(client, fixture, os.environ["BENCH_STUDENT"], os.environ["BENCH_STUDENT_PASSWORD"])
        if options.preflight_only:
            return
        random.Random(settings["seed"]).shuffle(test_jobs)
        if options.route == "grade":
            take = iter(test_jobs)
        else:
            take = itertools.cycle(test_jobs)
        for concurrency in settings["concurrency"]:
            for repeat in range(1, settings["repeats"] + 1):
                with (options.output / f"c{concurrency}-r{repeat}.jsonl").open("x", encoding="utf-8") as sink:
                    args = client, options.route, take, set(fixture["allowed_material_ids"]), concurrency
                    if settings["warmup"]:
                        window(*args, settings["warmup"], sink, warmup=True)
                    observed = window(*args, settings["duration"], sink, warmup=False)
                result["windows"].append(dict(concurrency=concurrency, repeat=repeat, **observed))
        result["saturation_stage"] = saturation(result["windows"], settings["concurrency"])
    except (KeyError, TypeError, ValueError, OSError) as error:
        result["incomplete"] = type(error).__name__
        raise
    finally:
        (options.output / "summary.json").write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
