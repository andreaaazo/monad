# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import datetime
import json
import pathlib
import subprocess
import sys

USAGE = "usage: read_pipeline.py <owner/repository> <first moment> <last moment>, moments as 2026-12-25T17:52:00Z"
WORKFLOW = "monados.yml"
OUTCOMES = {
    "success": "green",
    "failure": "red",
    "cancelled": "cancelled",
    None: "running",
}


def forge(path):
    return json.loads(
        subprocess.run(
            ["gh", "api", "--method", "GET", path],
            check=True,
            capture_output=True,
            text=True,
        ).stdout
    )


def moment(text):
    return datetime.datetime.fromisoformat(text.replace("Z", "+00:00"))


def minutes(start, end):
    return round((moment(end) - moment(start)).total_seconds() / 60, 1)


def titles(repository):
    found = {}
    for page in range(1, 4):
        for commit in forge(
            f"repos/{repository}/commits?sha=main&per_page=100&page={page}"
        ):
            found[commit["sha"]] = commit["commit"]["message"].splitlines()[0]
    return found


def jobs(repository, run):
    listed = forge(
        f"repos/{repository}/actions/runs/{run['id']}/jobs?per_page=100"
    )["jobs"]
    start = min(job["started_at"] for job in listed)
    return [
        {
            "name": job["name"],
            "after": minutes(start, job["started_at"]),
            "minutes": minutes(job["started_at"], job["completed_at"]),
            "outcome": OUTCOMES.get(job["conclusion"], job["conclusion"]),
        }
        for job in listed
        if job["conclusion"] != "skipped"
    ]


def main(arguments):
    if len(arguments) != 3:
        sys.exit(USAGE)
    repository, first, last = arguments
    names = titles(repository)
    runs = []
    page = 1
    while True:
        listed = forge(
            f"repos/{repository}/actions/workflows/{WORKFLOW}/runs?branch=main&event=push&created={first}..{last}&per_page=100&page={page}"
        )["workflow_runs"]
        runs += listed
        if len(listed) < 100:
            break
        page += 1
    kept = []
    for run in runs:
        ended = run["updated_at"] if run["status"] == "completed" else last
        outcome = (
            "waiting"
            if run["status"] in {"pending", "queued"}
            else OUTCOMES[run["conclusion"]]
        )
        kept.append(
            {
                "commit": run["head_sha"][:8],
                "title": names[run["head_sha"]],
                "started": run["run_started_at"],
                "minutes": minutes(run["run_started_at"], ended),
                "outcome": outcome,
            }
        )
    details = {}
    for outcome in ("green", "red"):
        chosen = next(
            run for run, short in zip(runs, kept) if short["outcome"] == outcome
        )
        details[outcome] = {
            "commit": chosen["head_sha"][:8],
            "jobs": jobs(repository, chosen),
        }
    data = {
        "workflow": "monadOS",
        "branch": "main",
        "from": first,
        "to": last,
        "runs": kept,
        "jobs": details,
    }
    (pathlib.Path(__file__).resolve().parent / "data/pipeline.json").write_text(
        json.dumps(data, indent=1, ensure_ascii=False) + "\n"
    )


main(sys.argv[1:])
