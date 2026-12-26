# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import datetime
import json
import statistics

from fragments import HERE, NBSP, escape, icon, percent, state

DATA = json.loads((HERE / "data/pipeline.json").read_text())
NOW = datetime.datetime.fromisoformat(DATA["to"].replace("Z", "+00:00"))
WORDS = {
    "green": ("success", "Green"),
    "red": ("error", "Red"),
    "cancelled": ("info", "Cancelled"),
    "running": ("info", "Running"),
    "waiting": ("info", "Waiting"),
}
REASONS = {
    "cancelled": "A newer merge took its place",
    "red": "One slice failed",
    "running": "Not ended yet",
    "waiting": "Starts when the run before it ends",
    "green": "Every job",
}
LAST_RED = "VM (slices) (disks-grown)"
CHOSEN = {1, 3, 5}
PAGE = 20


def start(run):
    return datetime.datetime.fromisoformat(
        run["started"].replace("Z", "+00:00")
    )


def day(back):
    last = NOW - datetime.timedelta(days=back)
    return [
        run
        for run in DATA["runs"]
        if last - datetime.timedelta(days=1) <= start(run) < last
    ]


def ended(runs, outcome):
    return [run for run in runs if run["outcome"] == outcome]


def middle(runs):
    return round(
        statistics.median(run["minutes"] for run in ended(runs, "green"))
    )


def count(outcome, back="0"):
    return str(len(ended(day(int(back)), outcome)))


def total(back="0"):
    return str(len(day(int(back))))


def green_minutes(back="0"):
    return str(middle(day(int(back))))


def last_commit(outcome):
    return next(
        run["commit"] for run in DATA["runs"] if run["outcome"] == outcome
    )


def run_rows():
    longest = max(run["minutes"] for run in DATA["runs"])
    lines = []
    for index, run in enumerate(day(0)[:PAGE]):
        kind, word = WORDS[run["outcome"]]
        commit, chosen = run["commit"], index in CHOSEN
        reason = (
            REASONS[run["outcome"]]
            if run["outcome"] != "red"
            else f"{LAST_RED} failed"
        )
        action = {
            "red": f'<button class="btn quiet" type="button" commandfor="retry" command="show-modal" aria-label="Retry {commit}">{icon("retry")}<span class="word">Retry</span></button>',
            "running": f'<button class="btn quiet" type="button" aria-label="Cancel {commit}"><span class="word">Cancel</span></button>',
        }.get(run["outcome"], "")
        width = percent(100 * run["minutes"] / longest)
        when = "full error" if index > 5 else "full loading error"
        lines.append(
            f'<tr aria-selected="{str(chosen).lower()}" data-menu="run-more" data-when="{when}">'
            f'<td><label class="opt"><input class="tick" type="checkbox" aria-label="Choose {commit}"{" checked" if chosen else ""}></label></td>'
            f"<td>{state(kind, word)}</td>"
            f'<th scope="row"><a href="#">{escape(run["title"])}</a></th>'
            f'<td class="num"><code>{commit}</code></td>'
            f'<td class="num"><time datetime="{run["started"]}">{start(run):%H:%M}</time></td>'
            f'<td class="num">{run["minutes"]:.0f}{NBSP}min</td>'
            f'<td><svg class="span" aria-hidden="true" focusable="false"><rect class="bar{" fault" if run["outcome"] == "red" else ""}" x="0" y="35%" width="{width}" height="30%"/></svg></td>'
            f"<td>{escape(reason)}</td>"
            f'<td><div class="acts">{action}<button class="btn quiet" type="button" popovertarget="run-more" aria-haspopup="menu" aria-label="More about {commit}"><span class="word">More</span>{icon("expand")}</button></div></td></tr>'
        )
    return "\n".join(lines)


def job_rows(outcome, least):
    listed = DATA["jobs"][outcome]["jobs"]
    whole = max(job["after"] + job["minutes"] for job in listed)
    lines = []
    for job in sorted(
        (job for job in listed if job["minutes"] >= float(least)),
        key=lambda job: -job["minutes"],
    ):
        left, width = (
            percent(100 * job["after"] / whole),
            percent(100 * job["minutes"] / whole),
        )
        lines.append(
            f'<tr><th scope="row">{escape(job["name"])}</th><td><svg class="span" aria-hidden="true" focusable="false"><rect class="bar" x="{left}" y="35%" width="{width}" height="30%"/></svg></td><td class="num">{job["minutes"]:.0f}{NBSP}min</td></tr>'
        )
    return "\n".join(lines)


def job_count(outcome):
    return str(len(DATA["jobs"][outcome]["jobs"]))


def job_rest(outcome, least):
    return str(
        len(
            [
                job
                for job in DATA["jobs"][outcome]["jobs"]
                if job["minutes"] < float(least)
            ]
        )
    )


def green_plot():
    runs = [run for run in reversed(day(0)) if run["outcome"] == "green"]
    top = 100
    slot = 100 / len(runs)
    marks = []
    for minutes in (0, 30, 60, 90):
        height = percent(100 - 100 * minutes / top)
        marks.append(
            f'<line class="scale" x1="0%" x2="100%" y1="{height}" y2="{height}"/>'
        )
        if minutes:
            marks.append(
                f'<text x="0%" y="{height}" dy="-0.4em">{minutes}{NBSP}min</text>'
            )
    for index, run in enumerate(runs):
        height = percent(100 - 100 * run["minutes"] / top)
        marks.append(
            f'<line class="run" x1="{percent(index * slot + 0.2)}" x2="{percent((index + 1) * slot - 0.2)}" y1="{height}" y2="{height}"/>'
        )
    words = f"Minutes of each of the {len(runs)} green runs of the last 24 hours, by time: from {min(run['minutes'] for run in runs):.0f} to {max(run['minutes'] for run in runs):.0f}, median {middle(runs)}."
    return f"""<figure class="plot" data-plot="trend">
<svg role="img" aria-label="{words}">
{chr(10).join(marks)}
</svg>
<p class="plot-x"><span>{start(runs[0]):%d December, %H:%M}</span><span>{start(runs[-1]):%d December, %H:%M}</span></p>
</figure>"""


def outcome_plot():
    days = [day(back) for back in (2, 1, 0)]
    kinds = [("green", ""), ("cancelled", " other"), ("red", " fault")]
    top = 1.2 * max(
        len(ended(runs, outcome)) for runs in days for outcome, _ in kinds
    )
    slot = 100 / 11
    marks = ['<line class="scale" x1="0%" x2="100%" y1="100%" y2="100%"/>']
    for group, runs in enumerate(days):
        for place, (outcome, form) in enumerate(kinds):
            number = len(ended(runs, outcome))
            height = 100 * number / top
            left = (group * 4 + place) * slot
            marks.append(
                f'<rect class="bar{form}" x="{percent(left + 0.5)}" y="{percent(100 - height)}" width="{percent(slot - 1)}" height="{percent(height)}"/>'
            )
            marks.append(
                f'<text x="{percent(left + slot / 2)}" y="{percent(100 - height)}" dy="-0.4em" text-anchor="middle">{number}</text>'
            )
    said = "; ".join(
        f"{len(ended(runs, 'green'))} green, {len(ended(runs, 'cancelled'))} cancelled, {len(ended(runs, 'red'))} red"
        for runs in days
    )
    labels = "".join(
        f"<span>{(NOW - datetime.timedelta(days=back)):%d December}</span>"
        for back in (2, 1, 0)
    )
    return f"""<figure class="plot" data-plot="outcomes">
<svg role="img" aria-label="Runs of three days, each up to 18:00: {said}.">
{chr(10).join(marks)}
</svg>
<p class="plot-x">{labels}</p>
<figcaption>Each day in the same order: green, cancelled, red.</figcaption>
</figure>"""
