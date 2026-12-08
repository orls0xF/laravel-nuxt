#!/usr/bin/env python3
"""Runs the benchmark in bench/README.md with Docker.

Each setup runs alone in a container limited to 2 cores (pinned) and 4 GB of memory. The load
generator runs in a second container, pinned to 4 other cores, that shares the server's network and
PID namespace (see docker/measure.py). Prints a Markdown table and writes results.json.

Build first (see bench/README.md), then: python3 bench/run.py [--duration 20] [--connections 64]
"""

import argparse
import json
import os
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
APP, RUNNER, SERVER = "laravel-nuxt-bench-app", "laravel-nuxt-bench-runner", "laravel-nuxt-bench-server"
SERVER_LIMITS = ["--cpuset-cpus", "0,1", "--memory", "4g", "--memory-swap", "4g"]
RUNNER_CPUS = "2-5"

NITRO = {"PORT": "8000", "NITRO_CLUSTER_WORKERS": "2"}
SETUPS = [
    ("Laravel Go + laravel-nuxt", "/bench/go", ["./bench-linux"], {}),
    ("Laravel Rust + laravel-nuxt", "/bench/rust", ["./bench-linux"], {}),
    ("Nuxt SPA on Nitro", "/bench/nuxt", ["node", ".output-spa/server/index.mjs"], NITRO),
    ("Nuxt SSR on Nitro", "/bench/nuxt", ["node", ".output-ssr/server/index.mjs"], NITRO),
    ("Nuxt SPA on Nitro, 2 workers", "/bench/nuxt", ["node", ".output-spa-cluster/server/index.mjs"], NITRO),
    ("Nuxt SSR on Nitro, 2 workers", "/bench/nuxt", ["node", ".output-ssr-cluster/server/index.mjs"], NITRO),
]


def docker(*args, **kwargs):
    return subprocess.run(["docker", *args], check=True, text=True, **kwargs)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--duration", type=int, default=20)
    parser.add_argument("--connections", type=int, default=64)
    args = parser.parse_args()

    docker("build", "-q", "-t", APP, "-f", "docker/app.Dockerfile", ".", cwd=HERE, stdout=subprocess.DEVNULL)
    docker("build", "-q", "-t", RUNNER, "-f", "docker/runner.Dockerfile", ".", cwd=HERE, stdout=subprocess.DEVNULL)

    results = []
    for name, workdir, cmd, env in SETUPS:
        envs = [arg for key, value in env.items() for arg in ("-e", f"{key}={value}")]
        docker("run", "-d", "--name", SERVER, *SERVER_LIMITS, "-w", workdir, *envs, APP, *cmd, stdout=subprocess.DEVNULL)
        try:
            out = docker(
                "run", "--rm", "--network", f"container:{SERVER}", "--pid", f"container:{SERVER}",
                "--cpuset-cpus", RUNNER_CPUS, RUNNER,
                "python3", "/measure.py", str(args.duration), str(args.connections),
                stdout=subprocess.PIPE,
            ).stdout
            results.append({"setup": name, **json.loads(out)})
            print(f"{name}: {results[-1]}", file=sys.stderr)
        finally:
            subprocess.run(["docker", "rm", "-f", SERVER], stdout=subprocess.DEVNULL)
        time.sleep(2)

    with open(os.path.join(HERE, "results.json"), "w") as f:
        meta = {"duration_s": args.duration, "connections": args.connections, "server": "2 cores, 4 GB"}
        json.dump({**meta, "results": results}, f, indent=2)

    print("| Setup | Endpoint | Requests/s | p99 latency | CPU (cores) | Peak RAM | Idle RAM |")
    print("|---|---|---:|---:|---:|---:|---:|")
    for row in results:
        for label, r in row["endpoints"].items():
            print(
                f"| {row['setup']} | {label} | {r['rps']:,.0f} | {r['p99_ms']:.1f} ms | {r['cpu_cores']:.2f} "
                f"| {r['peak_mb']:.0f} MB | {row['idle_mb']:.0f} MB |"
            )


if __name__ == "__main__":
    main()
