#!/usr/bin/env python3
"""Runs the benchmark in bench/README.md. Needs Docker and Python 3.

Builds every setup from this repository's code (see Dockerfile), then runs each one alone in a
container pinned to 1 core with 1 GB of memory, and again pinned to 2 cores with 4 GB. The load
comes from a second container, pinned to 4 other cores, that shares the server's network and PID
namespace (see measure.py). Writes results/1-core.json and results/2-cores.json and prints the
tables of the README.

python3 bench/run.py [--duration 20] [--connections 64]
"""

import argparse
import json
import os
import platform
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
APP, RUNNER, SERVER = "laravel-nuxt-bench-app", "laravel-nuxt-bench-runner", "laravel-nuxt-bench-server"
RUNNER_CPUS = "2-5"
SIZES = [(1, "1g", "1-core"), (2, "4g", "2-cores")]

SETUPS = [
    ("Laravel Go + laravel-nuxt", "/bench/go", ["./server"]),
    ("Laravel Rust + laravel-nuxt", "/bench/rust", ["./server"]),
    ("Nuxt (Nitro) SPA", "/bench/nuxt", ["node", ".output-spa/server/index.mjs"]),
    ("Nuxt (Nitro) SSR", "/bench/nuxt", ["node", ".output-ssr/server/index.mjs"]),
    ("Nuxt (Nitro) SPA, 2 workers", "/bench/nuxt", ["node", ".output-spa-cluster/server/index.mjs"]),
    ("Nuxt (Nitro) SSR, 2 workers", "/bench/nuxt", ["node", ".output-ssr-cluster/server/index.mjs"]),
]


def docker(*args, **kwargs):
    return subprocess.run(["docker", *args], check=True, text=True, **kwargs)


def machine():
    try:
        cpu = subprocess.run(["sysctl", "-n", "machdep.cpu.brand_string"], capture_output=True, text=True).stdout
    except FileNotFoundError:
        cpu = ""
    return f"{cpu.strip() or platform.processor()}, {platform.system()}"


def run(cores, memory, args):
    limits = ["--cpuset-cpus", ",".join(map(str, range(cores))), "--memory", memory, "--memory-swap", memory]
    env = ["-e", "PORT=8000", "-e", f"NITRO_CLUSTER_WORKERS={cores}"]
    results = []
    for name, workdir, cmd in SETUPS:
        if cores == 1 and "workers" in name:
            continue
        docker("run", "-d", "--name", SERVER, *limits, *env, "-w", workdir, APP, *cmd, stdout=subprocess.DEVNULL)
        try:
            out = docker(
                "run", "--rm", "--network", f"container:{SERVER}", "--pid", f"container:{SERVER}",
                "--cpuset-cpus", RUNNER_CPUS, RUNNER,
                "python3", "/measure.py", str(args.duration), str(args.connections),
                stdout=subprocess.PIPE,
            ).stdout
            results.append({"setup": name, **json.loads(out)})
            print(f"{cores} core(s): {name}: {results[-1]}", file=sys.stderr)
        finally:
            subprocess.run(["docker", "rm", "--force", SERVER], stdout=subprocess.DEVNULL)
        time.sleep(2)
    return results


def table(results):
    print("| Setup | Page `/`, req/s | Script in `/_nuxt/`, req/s | RAM idle | RAM peak | CPU, page | CPU, script |")
    print("|---|---:|---:|---:|---:|---:|---:|")
    for row in results:
        page, script = row["endpoints"]["page"], row["endpoints"]["script"]
        peak = max(page["peak_mb"], script["peak_mb"])
        print(
            f"| {row['setup']} | {page['rps']:,.0f} | {script['rps']:,.0f} | {row['idle_mb']:.0f} MB "
            f"| {peak:,.0f} MB | {page['cpu_cores']:.1f} | {script['cpu_cores']:.1f} |"
        )


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--duration", type=int, default=20)
    parser.add_argument("--connections", type=int, default=64)
    args = parser.parse_args()

    dockerfile = os.path.join(HERE, "Dockerfile")
    for target, tag in (("app", APP), ("runner", RUNNER)):
        docker("build", "-q", "-f", dockerfile, "--target", target, "-t", tag, ".", cwd=ROOT, stdout=subprocess.DEVNULL)

    os.makedirs(os.path.join(HERE, "results"), exist_ok=True)
    for cores, memory, file in SIZES:
        results = run(cores, memory, args)
        meta = {
            "machine": machine(),
            "cores": cores,
            "memory": memory,
            "duration_s": args.duration,
            "connections": args.connections,
        }
        with open(os.path.join(HERE, "results", f"{file}.json"), "w") as f:
            json.dump({**meta, "results": results}, f, indent=2)
        print(f"\n### {cores} core{'s' if cores > 1 else ''}, {memory.upper()}B\n")
        table(results)


if __name__ == "__main__":
    main()
