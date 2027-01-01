# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import statistics
from typing import TYPE_CHECKING, Any, Literal

import history
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine

type Scenario = dict[str, Any]
type Runs = dict[tuple[str, str], list[dict[str, float]]]

ROUNDS = 3
READINGS = 3
MEBIBYTE = 1048576
RANDOM = "--bs=4k --direct=1 --time_based --runtime=4"

INTRODUCTION = """\
# Disks benchmark

Written by `task bench:disks`. Each disk is formatted by the disko script of
`modules/disks/workstation.nix`, and by disko with LUKS and btrfs without
options.
The disks are simulated in a virtual machine: the NVMe is in memory, the SATA
SSD is held at 550 MiB/s and the HDD at 200 MiB/s and 120 operations per
second. Only the difference has a meaning, and that of a speed changes with the
processor. Each value is the median of 3 runs, and a difference is shown only
when it is at least 10% and the 3 runs of a layout are all better or all worse
than those of the other.

The simulated HDD has no head to move: a speed below its 200 MiB/s tells how
many requests a layout makes, not how far apart they are. The VM image of
monadOS has no checksums to verify, and that of the default has. The 4 KiB
random writes pass through the cache, one at a time.

"""

COLUMNS = {"before": "disko default", "after": "monados"}

MEASURES: dict[str, tuple[str, str, Literal["less", "more"]]] = {
    "programs space": ("Space of the programs", "MiB", "less"),
    "programs written": ("Programs, written", "MiB/s", "more"),
    "programs read": ("Programs, first read", "MiB/s", "more"),
    "game whole": ("Game left uncompressed", "%", "more"),
    "game written": ("Game, written", "MiB/s", "more"),
    "game read": ("Game, first read", "MiB/s", "more"),
    "written by reading": ("Written by reading the game again", "MiB", "less"),
    "image extents": ("VM image after random writes", "fragments", "less"),
    "image read": ("VM image, read after that", "MiB/s", "more"),
    "save extents": ("Game save after random writes", "fragments", "less"),
    "save read": ("Game save, read after that", "MiB/s", "more"),
    "large write": ("Large file, written", "MiB/s", "more"),
    "large read": ("Large file, read", "MiB/s", "more"),
    "write cpu": ("CPU to write 1 GiB", "s", "less"),
    "read cpu": ("CPU to read 1 GiB", "s", "less"),
    "random read": ("4 KiB random reads", "per second", "more"),
    "random write": (
        "4 KiB random writes, one at a time through the cache",
        "per second",
        "more",
    ),
    "latency": (
        "4 KiB read, median of the whole wait",
        "\N{MICRO SIGN}s",
        "less",
    ),
}

SMALLEST_CHANGE = {
    "programs space": 5,
    "game whole": 1,
    "written by reading": 1,
    "image extents": 100,
    "save extents": 500,
}

LIMITS = [
    ("desktop", "programs space", 0.8, "the programs are no longer compressed"),
    ("desktop", "written by reading", 0.1, "reading writes to the disk again"),
    (
        "desktop",
        "image extents",
        0.01,
        "the VM images are copied on write again",
    ),
    ("hdd", "save extents", 0.85, "the HDD is no longer defragmented"),
    ("noAes", "read cpu", 0.6, "the cipher is no longer light without AES"),
]

COMPRESSED = ("lzo", "zlib", "zstd")

AT_LEAST = [
    *(
        (name, "game whole", 1, f"the games of {name} are compressed")
        for name in ("desktop", "laptop", "ssd", "hdd", "noAes")
    ),
    (
        "laptop",
        "random write",
        1.2,
        "a laptop no longer writes at random faster",
    ),
]


def timed(machine: BaseMachine, command: str) -> tuple[float, float]:
    output = machine.succeed(
        "busy() { awk '/^cpu /{print $2+$3+$4+$7+$8}' /proc/stat; };"
        "sync; echo 3 > /proc/sys/vm/drop_caches;"
        "cpu=$(busy); start=$EPOCHREALTIME;"
        f"{command};"
        "end=$EPOCHREALTIME; "
        "echo $(( ${end/./} - ${start/./} )) $(( $(busy) - cpu ))"
    ).split()
    return int(output[-2]) / 1e6, int(output[-1]) / 100


def written(machine: BaseMachine, mapping: str) -> float:
    fields = machine.succeed(
        f"cat /sys/block/$(basename $(readlink -f /dev/mapper/{mapping}))/stat"
    )
    return int(fields.split()[6]) * 512 / MEBIBYTE


def copy(
    machine: BaseMachine, source: str, directory: str
) -> tuple[float, float, float]:
    usage = machine.succeed(f"du --summarize --bytes {source}")
    size = int(usage.split()[0]) / MEBIBYTE
    write, _ = timed(machine, f"cp --archive {source} {directory}/files; sync")
    space = machine.succeed(
        f"compsize --bytes {directory}/files | awk '/^TOTAL/{{print $3}}'"
    )
    return size, size / write, int(space) / MEBIBYTE


def uncompressed(machine: BaseMachine, directory: str) -> float:
    told = machine.succeed(f"compsize --bytes {directory}/files")
    rows = [line.split() for line in told.splitlines()]
    sizes = {row[0]: int(row[2]) for row in rows if row[1].endswith("%")}
    packed = sum(sizes.get(kind, 0) for kind in COMPRESSED)
    return 100 * (1 - packed / sizes["TOTAL"])


def read(machine: BaseMachine, directory: str, size: float) -> float:
    seconds, _ = timed(
        machine,
        f"find {directory}/files -type f -print0 | "
        "xargs --null cat > /dev/null",
    )
    return size / seconds


def fio(
    machine: BaseMachine, file: str, *options: str
) -> tuple[dict[str, Any], float]:
    command = (
        f"fio --name=benchmark --filename={file} --size=1G --ioengine=io_uring "
        "--output-format=json --output=/tmp/fio.json"
    )
    _, cpu = timed(machine, " ".join([command, *options]))
    output = json.loads(machine.succeed("sed -n '/^{/,$p' /tmp/fio.json"))
    job = output["jobs"][0]
    direction = job["write"] if job["write"]["io_bytes"] else job["read"]
    return direction, cpu / (direction["io_bytes"] / 2**30)


def extents(machine: BaseMachine, file: str) -> int:
    return int(machine.succeed(f"filefrag {file}").split()[-3])


def measure_programs(machine: BaseMachine) -> dict[str, float]:
    size, write, space = copy(machine, "/run/data/programs", "/mnt/nix")
    return {
        "programs written": write,
        "programs space": space,
        "programs read": read(machine, "/mnt/nix", size),
    }


def measure_game(
    machine: BaseMachine, mapping: str, games: str
) -> dict[str, float]:
    size, write, _ = copy(machine, "/run/data/game", games)
    whole = uncompressed(machine, games)
    machine.succeed(
        f"find {games}/files -exec "
        "touch --no-dereference -a --date='2 days ago' {} +; sync"
    )
    before = written(machine, mapping)
    speed = read(machine, games, size)
    machine.succeed("sync")
    return {
        "game written": write,
        "game whole": whole,
        "game read": speed,
        "written by reading": written(machine, mapping) - before,
    }


def measure_large_file(
    machine: BaseMachine, games: str, *, random_reads: bool = True
) -> dict[str, float]:
    large = f"{games}/large"
    found: dict[str, float] = {}
    write, write_cpu = fio(machine, large, "--rw=write --bs=1M --end_fsync=1")
    readings = [
        fio(machine, large, "--rw=read --bs=1M --iodepth=16 --invalidate=1")
        for _ in range(READINGS)
    ]
    if random_reads:
        deep, _ = fio(machine, large, RANDOM, "--rw=randread --iodepth=32")
        found["random read"] = deep["iops"]
    random_write, _ = fio(machine, large, RANDOM, "--rw=randwrite --iodepth=32")
    single_read, _ = fio(
        machine, large, RANDOM, "--rw=randread --iodepth=1 --lat_percentiles=1"
    )
    machine.succeed(f"rm {large}")
    return {
        **found,
        "write cpu": write_cpu,
        "large write": write["bw"] / 1024,
        "read cpu": statistics.median(cpu for _, cpu in readings),
        "large read": statistics.median(r["bw"] for r, _ in readings) / 1024,
        "random write": random_write["iops"],
        "latency": single_read["lat_ns"]["percentile"]["50.000000"] / 1000,
    }


def measure_image(machine: BaseMachine, image: str) -> dict[str, float]:
    fio(machine, image, "--rw=write --bs=1M --end_fsync=1")
    fio(
        machine,
        image,
        "--rw=randwrite --bs=4k --direct=1 --iodepth=32 --number_ios=50000 "
        "--end_fsync=1",
    )
    fragments = extents(machine, image)
    seconds, _ = timed(machine, f"cat {image} > /dev/null")
    return {"image extents": fragments, "image read": 1024 / seconds}


def measure_save(machine: BaseMachine, games: str) -> dict[str, float]:
    save = f"{games}/save"
    machine.succeed(
        f"fio --name=fill --filename={save} --rw=write --bs=1M --size=256M "
        "--end_fsync=1"
    )
    machine.succeed(
        f"fio --name=save --filename={save} --rw=randwrite --bs=4k --size=256M "
        "--number_ios=2000 --fsync=16"
    )
    machine.succeed(f"sleep 35; btrfs filesystem sync {games}; sync")
    fragments = extents(machine, save)
    seconds, _ = timed(machine, f"cat {save} > /dev/null")
    return {"save extents": fragments, "save read": 256 / seconds}


def measure(machine: BaseMachine, mapping: str) -> dict[str, float]:
    if mapping == "bulk":
        games = "/mnt/persist/bulk/gaming"
        return {
            **measure_game(machine, mapping, games),
            **measure_large_file(machine, games),
            **measure_save(machine, games),
        }
    games = "/mnt/persist/gaming"
    return {
        **measure_programs(machine),
        **measure_game(machine, mapping, games),
        **measure_large_file(machine, games),
        **measure_image(machine, "/mnt/persist/vms/image"),
    }


def format_and_measure(
    machine: BaseMachine, script: str, mapping: str, device: str
) -> dict[str, float]:
    machine.succeed(
        f"blkdiscard --force {device}", f"{script} < /dev/null 2>&1"
    )
    result = measure(machine, mapping)
    machine.succeed(
        "findmnt --raw --noheadings --output TARGET | grep ^/mnt | "
        "sort --reverse | xargs umount",
        "for name in system bulk; do if [ -e /dev/mapper/$name ]; then "
        "cryptsetup close $name; fi; done",
    )
    return result


def prepare(machine: BaseMachine) -> dict[str, Any]:
    machine.start()
    machine.wait_for_unit("multi-user.target")
    data: dict[str, Any] = json.loads(
        machine.succeed("cat /etc/benchmark.json")
    )
    machine.succeed(
        f"printf benchmark > {data['passphrase']}",
        "mkdir /run/data",
        "mount -t tmpfs -o size=6G tmpfs /run/data",
        "dd if=/dev/zero of=/run/data/touched bs=1M count=6000; "
        "rm /run/data/touched",
        f"cp --archive {data['programs']} /run/data/programs",
        f"cp --archive {data['game']} /run/data/game",
    )
    return data


def run_layouts(machine: BaseMachine, scenarios: Sequence[Scenario]) -> Runs:
    layouts = {
        scenario[layout]: (scenario["mapping"], scenario["device"])
        for scenario in scenarios
        for layout in ("before", "after")
    }
    runs: Runs = {(machine.name, script): [] for script in layouts}
    for _ in range(ROUNDS):
        for script, (mapping, device) in layouts.items():
            runs[machine.name, script].append(
                format_and_measure(machine, script, mapping, device)
            )
    return runs


def values(
    runs: Runs, scenario: Scenario, layout: str, key: str
) -> list[float]:
    measured = runs[scenario["machine"], scenario[layout]]
    return [run[key] for run in measured if key in run]


def ratio(runs: Runs, scenario: Scenario, key: str) -> float:
    after = statistics.median(values(runs, scenario, "after", key))
    return after / statistics.median(values(runs, scenario, "before", key))


def measures_of(runs: Runs, scenario: Scenario) -> dict[str, Measure]:
    return {
        label: Measure(
            unit=unit,
            better=better,
            fixed=key in SMALLEST_CHANGE,
            least=SMALLEST_CHANGE.get(key, 0),
            samples={
                column: values(runs, scenario, layout, key)
                for layout, column in COLUMNS.items()
            },
        )
        for key, (label, unit, better) in MEASURES.items()
        if values(runs, scenario, "after", key)
    }


def difference(measure: Measure) -> str:
    before, after = measure.samples.values()
    if not history.clear(before, after):
        return "not clear"
    return history.percent(statistics.median(before), statistics.median(after))


def table(title: str, measures: Mapping[str, Measure]) -> list[str]:
    return [
        f"## {title}",
        "",
        "| Measure | Better | disko default | monados | Difference |",
        "| --- | --- | --- | --- | --- |",
        *(
            f"| {label} | {measure.better}"
            f" | {history.shown(measure.median('disko default'), measure.unit)}"
            f" | {history.shown(measure.median('monados'), measure.unit)}"
            f" | {difference(measure)} |"
            for label, measure in measures.items()
        ),
        "",
    ]


def page(results: history.Results, versions: Mapping[str, str]) -> str:
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    tables = [
        line
        for title, measures in results.items()
        for line in table(title, measures)
    ]
    return INTRODUCTION + "\n".join([*tables, f"Versions: {tools}.", ""])


def lost_effects(runs: Runs, scenarios: Mapping[str, Scenario]) -> list[str]:
    past = [
        f"{message}: {measured:.2f} of the default, limit {limit}"
        for name, key, limit, message in LIMITS
        if (measured := ratio(runs, scenarios[name], key)) > limit
    ]
    short = [
        f"{message}: {measured:.2f} of the default, at least {least}"
        for name, key, least, message in AT_LEAST
        if (measured := ratio(runs, scenarios[name], key)) < least
    ]
    return past + short


def main(driver: Driver, machines: Sequence[BaseMachine]) -> None:
    scenarios: dict[str, Scenario] = {}
    versions: dict[str, str] = {}
    runs: Runs = {}
    for machine in machines:
        data = prepare(machine)
        versions = data["versions"]
        for scenario in data["scenarios"]:
            scenarios[scenario["name"]] = {**scenario, "machine": machine.name}
        runs |= run_layouts(machine, data["scenarios"])
        machine.shutdown()
    results = {
        scenario["title"]: measures_of(runs, scenario)
        for scenario in scenarios.values()
    }
    history.record(
        driver.out_dir,
        "disks",
        page(results, versions),
        Run(
            versions=versions,
            settings={
                scenario["title"]: scenario["settings"]
                for scenario in scenarios.values()
            },
            results=results,
        ),
        lost_effects(runs, scenarios),
    )
