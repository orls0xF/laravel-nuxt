"""Runs inside the runner container, which shares the server container's network and PID namespace.

Loads the page, the JSON route and the entry script with oha, and reads the server's CPU time and
memory from /proc: every process in the server's cgroup, all threads included. Prints JSON.
"""

import json
import os
import re
import subprocess
import sys
import threading
import time
import urllib.request

BASE = "http://127.0.0.1:8000"
TICK = os.sysconf("SC_CLK_TCK")
SERVER_CGROUP = open("/proc/1/cgroup").read()


def server_pids():
    pids = []
    for name in os.listdir("/proc"):
        if name.isdigit():
            try:
                if open(f"/proc/{name}/cgroup").read() == SERVER_CGROUP:
                    pids.append(name)
            except OSError:
                pass
    return pids


def cpu_seconds():
    """User + system time of the server's processes."""
    total = 0
    for pid in server_pids():
        try:
            fields = open(f"/proc/{pid}/stat").read().rsplit(")", 1)[1].split()
            total += int(fields[11]) + int(fields[12])
        except OSError:
            pass
    return total / TICK


def rss_mb():
    """Resident memory of the server's processes."""
    total = 0
    for pid in server_pids():
        try:
            total += int(re.search(r"VmRSS:\s+(\d+)", open(f"/proc/{pid}/status").read()).group(1))
        except (OSError, AttributeError):
            pass
    return total / 1024


def wait_ready():
    for _ in range(300):
        try:
            urllib.request.urlopen(BASE + "/api/hello", timeout=1).read()
            return
        except Exception:
            time.sleep(0.1)
    sys.exit("the server didn't start")


def load(url, duration, connections):
    cmd = ["oha", "-z", f"{duration}s", "-c", str(connections), "--no-tui", "--output-format", "json", url]
    peak, done = [0.0], threading.Event()

    def sample():
        while not done.is_set():
            peak[0] = max(peak[0], rss_mb())
            time.sleep(0.2)

    sampler = threading.Thread(target=sample)
    cpu_before, start = cpu_seconds(), time.time()
    sampler.start()
    out = subprocess.run(cmd, capture_output=True, text=True).stdout
    cpu = (cpu_seconds() - cpu_before) / (time.time() - start)
    done.set()
    sampler.join()
    report = json.loads(out)
    return {
        "rps": report["summary"]["requestsPerSec"],
        "p99_ms": report["latencyPercentiles"]["p99"] * 1000,
        "cpu_cores": cpu,
        "peak_mb": peak[0],
        "status": report.get("statusCodeDistribution", {}),
    }


def main():
    duration, connections = int(sys.argv[1]), int(sys.argv[2])
    wait_ready()
    time.sleep(1)
    idle = rss_mb()
    html = urllib.request.urlopen(BASE + "/", timeout=5).read().decode()
    script = re.search(r'<script type="module" src="(/_nuxt/[^"]+\.js)"', html).group(1)
    endpoints = {"page /": BASE + "/", "GET /api/hello": BASE + "/api/hello", "script": BASE + script}
    result = {"idle_mb": idle, "processes": len(server_pids()), "endpoints": {}}
    for label, url in endpoints.items():
        load(url, 5, connections)  # warm-up, not recorded
        result["endpoints"][label] = load(url, duration, connections)
        print(label, result["endpoints"][label], file=sys.stderr)
    print(json.dumps(result))


main()
