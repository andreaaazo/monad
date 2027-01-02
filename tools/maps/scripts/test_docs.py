# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import re
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[3]
READ = (
    ".github",
    "CONTRIBUTING.md",
    "monados/scripts/bench",
    "scripts/ci/label",
    "tools/maps",
    ":(glob)**/.mise/locks/**",
    ":(glob)**/Taskfile*.yml",
    ":(glob)**/flake.lock",
    ":(glob)**/flake.nix",
    ":(glob)**/mise.lock",
    ":(glob)**/mise.toml",
    ":(glob)**/scripts/pinned.bash",
)
CONFIG = "commits.json"
PRINT_CONFIG = f'#!/usr/bin/env bash\nexec cat -- "${{2}}/{CONFIG}"\n'
RULE = re.compile(r'test\.Assert (?:\(printf )?"((?:[^"\\]|\\.)*)"')
GONE = object()

Edits = dict[str, object] | object
Tree = dict | list
FAILED = "${{ failure() }}"
JUDGED = "${{ needs.benchmark.outputs.speed == 'disks-server-judged' }}"
NOT_JUDGED = "${{ contains(needs.benchmark.outputs.speed, '-not-judged-') }}"
WITHIN = "steps.run.outcome == 'success'"
INSTALL = "../scripts/ci/raise-open-files 524288 -- task test:host"
FEW_FILES = {"jobs.slices.steps.2.run": 'task test:slice -- "${SLICE}"'}
WITH_A_KEY = {"KEY": "${{ secrets.KEY }}"}
RELOCK = "packageRules.postUpgradeTasks.postUpgradeTasks"
MOVE = "packageRules.schedule"
RELEASED = "jobs.publish.steps.0.with.ref"
IMAGE = "jobs.renovate.steps.-1.with.renovate-image"
ALLOWED = "jobs.renovate.steps.-1.env.RENOVATE_ALLOWED_COMMANDS"
ANY_COMMAND = '["^env MISE_SAFE=1 mise ", "."]'
ANOTHER_STEP = {"run": "true"}
UNREPORTED = "${{ !cancelled() && (success() || failure()) }}"
LOCK = "{{.SCRIPTS}}/lock --check"
PROGRAM = "{{.TASKFILE_DIR}}/../a-b/program_1.2"
SUITE = (
    '"$(mise -C "{{.SCRIPTS}}" which python3)" -I -B -m unittest discover'
    ' --start-directory "{{.SCRIPTS}}"'
)
OWN = {"MODULE": "{{.TASKFILE_DIR}}"}
ANOTHER = {"MODULE": "{{.TASKFILE_DIR}}/../maps"}
UNHELD = (
    ("bootstrap", ({"task": "fmt"},)),
    ("lock", ({"task": "mise:lock:check", "vars": OWN},)),
    (
        "lock:check",
        (
            {"task": "mise:lock", "vars": OWN},
            {"task": "mise:lock:check", "vars": ANOTHER},
            {"task": "mise:lock:check"},
            LOCK,
        ),
    ),
)
TYPES = (
    *("build", "chore", "ci", "docs", "feat", "fix"),
    *("perf", "refactor", "revert", "style", "test"),
)


def unheld(taskfile: str) -> tuple[tuple[Edits, str], ...]:
    why = "{0} of {1} does not run mise:{0} of Taskfile.mise"
    return (
        *(
            ({f"tasks.{task}.cmds.0": command}, why.format(task, taskfile))
            for task, commands in UNHELD
            for command in commands
        ),
        (
            {"tasks.lock:check.cmds.+": {"task": "mise:lock", "vars": OWN}},
            why.format("lock:check", taskfile),
        ),
    )


BREACHES: dict[str, tuple[tuple[Edits, str], ...]] = {
    ".git/index": ((GONE, "git tracks no mise.toml at the root"),),
    ".github/ISSUE_TEMPLATE/1-monados.yml": (
        ({"labels.+": "gone"}, "sets the label gone, which"),
        ({"labels": GONE}, "the labels fix, monados, needs-triage, and no"),
        *(
            (
                {"labels": labels},
                "the labels fix, monados, needs-triage, and no",
            )
            for labels in (
                ["fix", "monados"],
                ["feat", "monados", "needs-triage"],
                ["fix", "needs-triage"],
                ["fix", "armorer", "needs-triage"],
                ["feat", "fix", "monados", "needs-triage"],
            )
        ),
    ),
    ".github/ISSUE_TEMPLATE/3-repository.yml": (
        ({"labels.+": "monados"}, "the labels fix, needs-triage, and no"),
    ),
    ".github/ISSUE_TEMPLATE/4-idea.yml": (
        ({"labels.0": "fix"}, "the labels feat, needs-triage, and no other"),
    ),
    ".github/ISSUE_TEMPLATE/config.yml": (
        ({"blank_issues_enabled": True}, "must turn blank issues off"),
        ({"blank_issues_enabled": GONE}, "must turn blank issues off"),
        ({"contact_links": []}, "link the private report alone"),
        ({"contact_links": GONE}, "link the private report alone"),
        ({"contact_links.0.url": "https://a.example"}, "the private report"),
    ),
    ".github/actions/setup/action.yml": (
        ({"runs.steps.if.if": GONE}, "runs whatever its input modules"),
        ({"runs.steps.if": GONE}, "has no step that runs a task"),
    ),
    ".github/release.yml": (
        (
            {"changelog.exclude.labels.+": "feat"},
            "the labels armorer and no other",
        ),
        ({"changelog.exclude.labels": GONE}, "the labels armorer and no other"),
        (
            {"changelog.exclude.users": ["a"]},
            "the labels armorer and no other",
        ),
        ({"changelog.categories.0.labels": []}, "has no label"),
        (
            {"changelog.categories.exclude.exclude": GONE},
            "requests of Renovate",
        ),
        ({"changelog.categories.0.exclude": {}}, "more than labels and title"),
        ({"changelog.categories.0": GONE}, "one for each type of commitlint"),
        (
            {
                "changelog.categories.0": GONE,
                "changelog.categories.+": {"labels": ["feat"], "title": "New"},
            },
            "is not the one of *",
        ),
    ),
    ".github/renovate.json": (
        ({"semanticCommitType": "update"}, "Renovate writes the type update"),
        ({"packageRules.+": {"postUpgradeTasks": {}}}, "2 rules of"),
        ({"packageRules.postUpgradeTasks.enabled": True}, "another matcher"),
        ({"packageRules.postUpgradeTasks.matchFileNames.+": "!a"}, "with a !"),
        (
            {f"{RELOCK}.installTools": {}},
            "with mise in the last",
        ),
        (
            {"packageRules.postUpgradeTasks.matchFileNames.monados": GONE},
            "does not relock after an update of monados/mise.toml",
        ),
        (
            {f"{RELOCK}.fileFilters.0": GONE},
            "does not commit armorer/mise.lock",
        ),
        (
            {f"{RELOCK}.fileFilters.-1": GONE},
            "does not commit tools/checks/.mise/locks/**",
        ),
        (
            {f"{RELOCK}.commands.0": GONE},
            "do not relock the root and every module",
        ),
        *(
            (edits, "monados/flake.lock can reach main with no release age")
            for edits in (
                {"packageRules.-2": GONE},
                {"packageRules.-2.enabled": GONE},
                {"packageRules.-2.matchManagers.+": "mise"},
                {"packageRules.+": {"matchFileNames": ["monados/flake.nix"]}},
                {"packageRules.+": {"matchManagers": ["nix"]}},
                {f"{MOVE}.postUpgradeTasks": GONE},
                {f"{MOVE}.postUpgradeTasks.commands.0": "true"},
                {f"{MOVE}.postUpgradeTasks.fileFilters.0": "**"},
                {f"{MOVE}.postUpgradeTasks.installTools": {}},
            )
        ),
        (
            {"packageRules.+": {"enabled": True}},
            "give monados/flake.lock back to Renovate",
        ),
    ),
    ".github/settings.json": (
        ({"labels": []}, "GitHub has no label build"),
        (
            {"labels": [{"name": name} for name in TYPES]},
            "GitHub has no label armorer",
        ),
        (
            {"repository.squash_merge_commit_title": "COMMIT_OR_PR_TITLE"},
            "CI judges the title alone",
        ),
        (
            {"repository.squash_merge_commit_message": "PR_BODY"},
            "CI judges the title alone",
        ),
    ),
    ".github/workflows/ci.yml": (
        ({"permissions": GONE}, "ci.yml sets no permissions"),
        ({"permissions.contents": "write"}, "asks contents: write at its top"),
        ({"permissions": "write-all"}, "asks write-all at its top"),
        ({"defaults.run.shell": "bash {0}"}, "with bash alone"),
        ({"defaults": GONE}, "with bash alone"),
        ({"concurrency": GONE}, "sets no concurrency"),
        ({"concurrency.cancel-in-progress": True}, "in [concurrency of the"),
        ({"env": WITH_A_KEY}, "builds of ci.yml writes or holds a key"),
        ({"env": GONE}, "ci.yml lets a git fetch that gets no data"),
        (
            {"jobs.check.steps.2.env": {"GIT_HTTP_LOW_SPEED_TIME": 0}},
            "ci.yml lets a git fetch that gets no data",
        ),
        ({"env.GH_TELEMETRY": GONE}, "or gh send GitHub what it runs beside"),
        (
            {"jobs.check.env": {"GH_TELEMETRY": "log"}},
            "or gh send GitHub what it runs beside",
        ),
        ({"jobs.check.name": GONE}, "the job check of ci.yml has no name"),
        ({"jobs.check.name": "Lint"}, "the job Lint of ci.yml has no row"),
        ({"jobs.check.timeout-minutes": GONE}, "has no timeout-minutes"),
        ({"jobs.check.runs-on": "ubuntu-latest"}, "runs on ubuntu-latest"),
        ({"jobs.check.environment": "x"}, "check of ci.yml writes or holds"),
        (
            {"jobs.check.env": WITH_A_KEY},
            "check of ci.yml writes or holds",
        ),
        ({"jobs.check.permissions": "write-all"}, "check of ci.yml writes or"),
        ({"jobs.alert.cache-mode": GONE}, "alert of ci.yml writes or holds"),
        ({"jobs.check.continue-on-error": True}, "[continue-on-error]"),
        ({"jobs.check.defaults": {}}, "it has [defaults]"),
        ({"jobs.check.if": "false"}, "it has [job if]"),
        ({"jobs.check.steps.2.continue-on-error": True}, "[continue-on-error]"),
        ({"jobs.check.steps.2.if": "false"}, "it has [if]"),
        ({"jobs.check.steps.2.shell": "true {0}"}, "it has [shell]"),
        ({"jobs.lock.steps.0.with.ref": "main"}, "it has [ref]"),
        ({"jobs.lock.steps.0.with.repository": "a/b"}, "it has [repository]"),
        *(
            ({"jobs.check.steps.2.run": run}, "it has [more than one command")
            for run in (
                "! task test:unit",
                "bash +e scripts/test",
                "bash -ec 'task test:unit | cat'",
                "coproc task test:unit",
                "echo $(task test:unit)",
                "echo `task test:unit`",
                "trap 'exit 0' EXIT\ntask test:unit",
                "task test:unit &",
                "task test:unit || true",
                "task test:unit; true",
                "tee <(task test:unit)",
            )
        ),
        *(
            ({"jobs.check.steps.2.run": run}, "it has [task with more than")
            for run in (
                "TASK_DRY=1 task test:unit",
                "task --dry test:unit",
                "task test:unit -n",
                "task test:unit 'lint' --list",
                'task test:unit "--dry"',
                'task "--list"',
            )
        ),
        *(
            (edits, "ci.yml does not run on every pull request into main, on")
            for edits in (
                {"on.pull_request.types.3": GONE},
                {"on.pull_request.paths-ignore": ["docs/**"]},
                {"on.pull_request.branches.+": "side"},
                {"on.push.paths": ["monados/**"]},
                {"on.workflow_dispatch": {}},
            )
        ),
        (
            {"jobs.check.steps.2.run": "task monados:clocks:check"},
            "something else runs clocks:check",
        ),
        ({"jobs.alert.continue-on-error": GONE}, "in [continue-on-error]"),
        ({"jobs.commits.steps.if.if": GONE}, "it has [], and may have [if]"),
        ({"jobs.gate.needs.nix": GONE}, "the gate of ci.yml needs"),
        ({"jobs.gate.if": "${{ success() }}"}, "the gate of ci.yml can be"),
        ({"jobs.gate.if": GONE}, "the gate of ci.yml can be skipped"),
        ({"jobs.gate.continue-on-error": True}, "the gate of ci.yml can be"),
        ({"jobs.gate.steps.0.run": "exit 0"}, "the gate of ci.yml can be"),
        ({"jobs.gate.steps.0.if": FAILED}, "the gate of ci.yml can be"),
        ({"jobs.gate.steps.+": {"run": "true"}}, "the gate of ci.yml can be"),
        ({"jobs.alert.if": FAILED}, "the alert of ci.yml is not the $alert"),
        ({"jobs.alert.needs.+": "check"}, "the alert of ci.yml needs"),
        ({"jobs.alert.concurrency.queue": GONE}, "differs in [concurrency]"),
        ({"jobs.alert.steps.0.with.ref": GONE}, "differs in [steps]"),
        (
            {"jobs.commits.steps.run.run": "true"},
            "the job commits of ci.yml is",
        ),
        (
            {"jobs.nix": GONE, "jobs.gate.needs.nix": GONE},
            "the job nix of ci.yml is not the one that runs its part",
        ),
        (
            {"jobs.python.steps.2.run": "task test:unit:nix"},
            "the job python of ci.yml is not the one that runs its part",
        ),
        (
            {"jobs.builds": GONE, "jobs.gate.needs.builds": GONE},
            "the job builds of ci.yml is not the one that runs its part",
        ),
        (
            {"jobs.list": GONE, "jobs.gate.needs.list": GONE},
            "ci.yml has no jobs hosts, list and slices",
        ),
        ({"jobs.list.steps.0.with.fetch-depth": 1}, "the job list of ci.yml"),
        ({"jobs.list.permissions.actions": GONE}, "the job list of ci.yml"),
        ({"jobs.list.steps.2.run": "true"}, "the job list of ci.yml"),
        ({"jobs.list.steps.3.env.GREEN": "null"}, "the job list of ci.yml"),
        ({"jobs.list.steps.3.env.SINCE": "HEAD"}, "the job list of ci.yml"),
        ({"jobs.list.outputs.hosts": GONE}, "the job list of ci.yml"),
        ({"jobs.hosts.name": "VM (slices)"}, "the job hosts of ci.yml"),
        ({"jobs.hosts.strategy.fail-fast": True}, "the job hosts of ci.yml"),
        ({"jobs.hosts.steps.0.if": GONE}, "the job hosts of ci.yml"),
        ({"jobs.hosts.steps.2.run": "true"}, "the job hosts of ci.yml"),
        ({"jobs.slices.name": "VM (hosts)"}, "the job slices of ci.yml"),
        ({"jobs.slices.strategy.fail-fast": True}, "the job slices of ci.yml"),
        ({"jobs.slices.steps.2.run": "true"}, "step 3 of the job slices"),
        (FEW_FILES, "step 3 of the job slices"),
    ),
    ".github/workflows/labels.yml": (
        (GONE, "no workflow labels.yml"),
        ({"run-name": "x"}, "sets more at its top"),
        ({"env.A": "b"}, "labels.yml lets a git fetch that gets no data"),
        ({"permissions.issues": "read"}, "does not only read at its top"),
        ({"on.push.branches.+": "x"}, "does not run after each push to main"),
        ({"on.schedule": GONE}, "does not run after each push to main"),
        ({"on.pull_request_target": {}}, "does not run after each push"),
        ({"concurrency.queue": GONE}, "labels.yml can drop a run"),
        ({"jobs.label.env": WITH_A_KEY}, "labels.yml names a secret"),
        (
            {"jobs.label": GONE, "jobs.alert.needs": []},
            "does more than label the pull",
        ),
        ({"jobs.label.env": {"A": "b"}}, "label of labels.yml can take a key"),
        (
            {"jobs.label.permissions.issues": "write"},
            "exactly what sets a label",
        ),
        ({"jobs.label.steps.run.run": "true"}, "runs more than its checkout"),
    ),
    ".github/workflows/monados-benchmarks.yml": (
        (
            {"env.GIT_HTTP_LOW_SPEED_TIME": 600},
            "benchmarks.yml lets a git fetch that gets no data",
        ),
        (
            {"jobs.new": {"name": "New", "continue-on-error": True}},
            "the job new of monados-benchmarks.yml can hide",
        ),
        ({"jobs.measure.name": "Run"}, "the job Benchmark (…) / Run of"),
        ({"jobs.measure.outputs.entry": "true"}, "the job measure of"),
        (
            {"jobs.measure.steps.4.if": "steps.run.conclusion == 'failure'"},
            "says that a benchmark with no entry failed",
        ),
        ({"jobs.measure.steps.4": GONE}, "or it can miss it"),
        ({"jobs.measure.steps.5": GONE}, "the job measure of"),
        ({"jobs.measure.steps.6": GONE}, "the job measure of"),
        (
            {"on.workflow_call.outputs.speed.value": ""},
            "stable can take a run that left a speed not judged",
        ),
        (
            {"jobs.measure.steps.3.run": 'a | tee "${RUNNER_TEMP}/run.log"'},
            "does not keep its whole log",
        ),
        *(
            (
                {f"jobs.measure.steps.{step}.if": WITHIN},
                "the job measure of",
            )
            for step in (7, 8, 9, 11)
        ),
        ({"jobs.measure.steps.11.with.overwrite": GONE}, "the job measure of"),
        ({"jobs.propose.needs": GONE}, "the job propose of"),
        (
            {"jobs.propose.if": "github.repository == 'andreaaazo/monad'"},
            "the job propose of",
        ),
        ({"jobs.propose.if": "needs.a"}, "reads needs in its own if"),
        ({"jobs.propose.steps.0.if": GONE}, "does not test the entry"),
        ({"jobs.propose": GONE}, "name the job propose of monados-benchmarks"),
    ),
    ".github/workflows/monados-compare.yml": (
        *(
            (edits, "monados-compare.yml runs commits that nobody reviewed")
            for edits in (
                {"on.workflow_run": {"workflows": ["CI"]}},
                {"permissions.actions": "read"},
                {"concurrency.group": "monadOS"},
                {"concurrency.cancel-in-progress": True},
                {"concurrency.queue": GONE},
                {
                    "jobs.new": {
                        "name": "Compare",
                        "runs-on": "ubuntu-26.04",
                        "steps": [ANOTHER_STEP],
                        "timeout-minutes": 5,
                    }
                },
            )
        ),
        *(
            (
                {f"jobs.{job}.{path}": value},
                f"the job {job} of monados-compare.yml is not the one",
            )
            for job, path, value in (
                ("list", "env", WITH_A_KEY),
                ("list", "steps.-1.run", "task a -- ${{ inputs.benchmark }}"),
                ("measure", "environment", "monad-bench"),
                ("measure", "permissions", {"contents": "write"}),
                ("measure", "steps.-1.with.retention-days", 1),
                ("measure", "strategy.fail-fast", True),
                ("table", "steps.-1.run", "true"),
            )
        ),
        (
            {"jobs.measure.steps.2.continue-on-error": True},
            "the job measure of monados-compare.yml can hide",
        ),
    ),
    ".github/workflows/monados-release-token.yml": (
        (GONE, "no workflow monados-release-token.yml"),
        ({"on.push.paths.0": GONE}, "after each merge that changes"),
        (
            {"jobs.take": GONE, "jobs.alert.needs": []},
            "does more than take the token",
        ),
        ({"jobs.take.env": {"A": "b"}}, "token.yml can be skipped or hide"),
        ({"jobs.take.environment": "x"}, "does not ask GitHub what"),
    ),
    ".github/workflows/monados-release.yml": (
        ({"on.push": {"branches": ["main"]}}, "more than its schedule"),
        *(
            (edits, "the job choose of monados-release.yml is not the one")
            for edits in (
                {"jobs.choose.env": {"A": "b"}},
                {"jobs.choose.outputs.commit": "${{ github.sha }}"},
                {"jobs.choose.permissions.contents": GONE},
                {"jobs.choose.steps.+": ANOTHER_STEP},
                {"jobs.choose.steps.-1.env.A": "b"},
                {"jobs.choose.steps.-1.run": "true"},
            )
        ),
        *(
            (edits, "the job publish of monados-release.yml is not the one")
            for edits in (
                {"jobs.publish.container": "ubuntu:26.04"},
                {"jobs.publish.if": "false"},
                {RELEASED: "main"},
                {"jobs.publish.steps.1.with.nix": GONE},
                {"jobs.publish.steps.+": ANOTHER_STEP},
                {"jobs.publish.steps.-1.env.A": "b"},
                {"jobs.publish.steps.-1.run": "true"},
            )
        ),
    ),
    ".github/workflows/monados.yml": (
        (
            {
                "jobs.gate": GONE,
                "jobs.alert.continue-on-error": GONE,
                "jobs.alert.needs": [
                    "benchmark",
                    "hosts",
                    "iso",
                    "judged",
                    "list",
                    "slices",
                ],
            },
            "monados.yml has no job: gate",
        ),
        *(
            (edits, "monados.yml does not run after each push to main but")
            for edits in (
                {"on.push.paths-ignore.0": GONE},
                {"on.push.paths-ignore.+": "monados/docs/**"},
                {"on.push.branches.+": "side"},
                {"on.workflow_dispatch": {}},
            )
        ),
        ({"cache-mode": GONE}, "monados.yml can read the cache"),
        ({"jobs.hosts.cache-mode": "none"}, "sets a cache-mode of its own"),
        (
            {"jobs.hosts.continue-on-error": True},
            "hosts of monados.yml can hide",
        ),
        ({"jobs.alert.if": "${{ cancelled() }}"}, "differs in [if]"),
        ({"jobs.alert.continue-on-error": False}, "in [continue-on-error]"),
        ({"jobs.alert.needs.judged": GONE}, "the alert of monados.yml needs"),
        *(
            (edits, "stable can take a run that left a speed not judged")
            for edits in (
                {"jobs.judged.name": "ISO"},
                {"jobs.judged.if": "true"},
                {"jobs.judged.if": JUDGED},
                {"jobs.judged.steps.0.run": "exit 0"},
            )
        ),
        ({"jobs.judged": GONE}, "exceptions of tools/maps"),
        *(
            (edits, "stable can take a run past the common limits after")
            for edits in (
                {"jobs.past.name": "ISO"},
                {"jobs.past.if": "true"},
                {
                    "jobs.past.if": JUDGED.replace(
                        "judged", "judged-past-common"
                    )
                },
                {"jobs.past.steps.0.run": "exit 0"},
            )
        ),
        ({"jobs.past": GONE}, "exceptions of tools/maps"),
        *(
            ({f"jobs.limits.{key}": value}, "nobody is asked for the limits")
            for key, value in (
                ("env", {"A": "b"}),
                ("if", NOT_JUDGED),
                ("permissions.issues", "read"),
                ("steps.-1.run", "scripts/ci/ask-for-limits --help"),
            )
        ),
        ({"jobs.gate.steps.0.run": "exit 0"}, "the gate of monados.yml can be"),
        (
            {"jobs.slices": GONE, "jobs.gate.needs.slices": GONE},
            "monados.yml has no jobs list and slices",
        ),
        ({"jobs.list.outputs": {}}, "does not hand on every test"),
        ({"jobs.slices.strategy.fail-fast": True}, "slices of monados.yml can"),
        (FEW_FILES, "slices of monados.yml can"),
        (
            {"jobs.hosts": GONE, "jobs.gate.needs.hosts": GONE},
            "has no job hosts",
        ),
        *(
            (
                {"jobs.hosts.steps.2.run": f"{INSTALL} {rest}"},
                "the job hosts of monados.yml can be",
            )
            for rest in ("-- vader", "-- --help")
        ),
        ({"jobs.iso": GONE, "jobs.gate.needs.iso": GONE}, "has no job iso"),
        ({"jobs.iso.env": {"A": "b"}}, "the job iso of monados.yml can be"),
        (
            {"jobs.benchmark.strategy.matrix.benchmark.0": GONE},
            "the benchmarks of the matrix",
        ),
    ),
    ".github/workflows/renovate.yml": (
        ({"on.schedule.0.cron": "*/5 * * * *"}, "the map cannot say when"),
        ({"on.workflow_dispatch": GONE}, "does not start after each push"),
        ({"concurrency.queue": GONE}, "renovate.yml can drop the run"),
        *(
            (edits, "the job renovate of renovate.yml is not the one")
            for edits in (
                {"jobs.renovate.if": "true"},
                {"jobs.renovate.env": {"A": "b"}},
                {"jobs.renovate.steps.+": ANOTHER_STEP},
                {"jobs.renovate.steps.-1.env.A": "b"},
                {"jobs.renovate.steps.2.with.permission-actions": "write"},
                {ALLOWED: ANY_COMMAND},
                {IMAGE: "renovate/renovate"},
                {IMAGE: "renovate/renovate:44.257.9"},
                {IMAGE: "renovate/renovate:latest"},
                {IMAGE: f"evil/renovate:44.257.9@sha256:{'0' * 64}"},
                {IMAGE: GONE},
            )
        ),
        (
            {"jobs.renovate.steps.1.if": "false"},
            "renovate of renovate.yml can hide",
        ),
        (
            {"jobs.renovate.steps.-1.env.RENOVATE_ALLOWED_COMMANDS": "[]"},
            "Renovate may not run",
        ),
        (
            {ALLOWED: '["^env MISE_SAFE=1 mise "]'},
            "Renovate may not run monados/scripts/update --nix-in-path",
        ),
    ),
    ".github/workflows/settings.yml": (
        ({"jobs.alert": GONE}, "settings.yml runs on main or on a schedule"),
        *(
            (edits, "the job check of settings.yml is not the one")
            for edits in (
                {"jobs.check": GONE, "jobs.alert.needs.check": GONE},
                {"jobs.check.env": {"A": "b"}},
                {"jobs.check.environment.name": "monad-release"},
                {"jobs.check.steps.+": ANOTHER_STEP},
                {"jobs.check.steps.-1.env.A": "b"},
                {"jobs.check.steps.-1.run": "task settings:check"},
                {"jobs.check.steps.2.with.permission-contents": "write"},
            )
        ),
        *(
            (edits, "the job clocks of settings.yml is not the one")
            for edits in (
                {"jobs.clocks": GONE, "jobs.alert.needs.clocks": GONE},
                {"jobs.clocks.env": {"A": "b"}},
                {"jobs.clocks.environment": "monad-settings"},
                {"jobs.clocks.needs": "check"},
                {"jobs.clocks.permissions.contents": "write"},
                {"jobs.clocks.steps.+": ANOTHER_STEP},
                {"jobs.clocks.steps.-1.run": "true"},
            )
        ),
        ({"jobs.alert.needs.clocks": GONE}, "the alert of settings.yml needs"),
        *(
            (edits, "settings.yml does not start each day, by hand and after")
            for edits in (
                {"on.push.branches.+": "side"},
                {"on.push.paths": GONE},
                {"on.schedule": GONE},
                {"on.schedule.0.cron": "23 6 1 * *"},
                {"on.workflow_dispatch": GONE},
            )
        ),
        *(
            ({f"jobs.alert.{path}": value}, f"differs in [{key}]")
            for key, path, value in (
                ("container", "container", "ubuntu:26.04"),
                ("continue-on-error", "continue-on-error", True),
                ("env", "env", {"BASH_ENV": "x"}),
                ("env", "env", None),
                ("if", "if", "${{ always() }}"),
                ("if", "if", UNREPORTED),
                ("permissions", "permissions.contents", "write"),
                ("permissions", "permissions.issues", "read"),
                ("steps", "steps.+", {"run": "true"}),
                ("steps", "steps.0.uses", "a/checkout@v7"),
                ("steps", "steps.1.with.body", "x"),
                ("steps", "steps.run.env.RESULTS", GONE),
                ("steps", "steps.run.run", "true"),
                ("strategy", "strategy", {"matrix": {"a": [1, 2]}}),
                ("timeout-minutes", "timeout-minutes", 0),
            )
        ),
        ({"concurrency.cancel-in-progress": True}, "in [concurrency of the"),
        ({"concurrency.group": "${{ github.run_id }}"}, "in [concurrency of"),
        ({"jobs.alert.steps.1.with.modules": True}, "of every module in it"),
        ({"jobs.check.steps.1.with.modules": True}, "of every module in it"),
    ),
    "CONTRIBUTING.md": (
        ({"<!-- map: ci -->": ""}, "has no place for the map: ci"),
        ({"## When a Check Fails": "## Red"}, "has no section When a Check"),
        ({"| Benchmark (boot) /": "| Boot /"}, "the table of failures"),
    ),
    "Taskfile.yml": (
        *unheld("Taskfile.yml"),
        ({"includes.armorer": GONE}, "no include of Taskfile.yml"),
        *(
            (edits, f"lose its failure, by [{what}]")
            for what, edits in (
                ("set at the top", {"set": ["pipefail"]}),
                ("the include armorer", {"includes.armorer.optional": True}),
                ("the include armorer", {"includes.armorer": "./armorer"}),
                (
                    "the include armorer",
                    {"includes.armorer.taskfile": "./armorer/tasks.yml"},
                ),
                ("the var NEW", {"vars.NEW": "true {{.TASKFILE_DIR}}/a"}),
                ("the var NEW", {"vars.NEW": f"{PROGRAM} || true"}),
                ("the var SCRIPTS", {"vars.SCRIPTS": PROGRAM}),
                ("the var SCRIPTS", {"vars.SCRIPTS": {"sh": "echo true"}}),
                ("ignore_error of check", {"tasks.check.ignore_error": True}),
                ("if of check", {"tasks.check.if": "false"}),
                ("platforms of check", {"tasks.check.platforms": ["windows"]}),
                ("status of check", {"tasks.check.status": ["true"]}),
                ("dir of check", {"tasks.check.dir": "armorer"}),
                ("vars of check", {"tasks.check.vars": {"SCRIPTS": "true"}}),
                ("no command of check", {"tasks.check": "true"}),
                ("no command of check", {"tasks.check.cmds": []}),
                ("no command of check", {"tasks.check.cmds": GONE}),
            )
        ),
        *(
            (
                {"tasks.lock:check.cmds.0": command},
                "lose its failure, by [command 1 of lock:check]",
            )
            for command in (
                "true",
                f"! {LOCK}",
                f"{LOCK} &",
                f"{LOCK} || true",
                f"{LOCK}; true",
                f"{LOCK} | cat",
                f"{LOCK}\ntrue",
                f"{LOCK} >/dev/null",
                f"{LOCK} $(false)",
                f"{LOCK} `false`",
                f'{LOCK} "${{A:-$(false)}}"',
                "task --list --sort alphanumeric",
                {"cmd": LOCK, "ignore_error": True},
                {"defer": {"task": "checks:lock:check"}},
                {"task": "default"},
                {"task": "checks:default"},
                {"task": "checks:lock:check", "if": "false"},
                {"task": "checks:lock:check", "vars": {"MODULE": "true"}},
                {"task": "checks:lock:check", "vars": {"SCRIPTS": PROGRAM}},
            )
        ),
        (
            {"tasks.lint.cmds.1": GONE},
            "no task of Taskfile.yml calls armorer:lint",
        ),
        *(
            (edits, "do not run, between them, what test:unit does")
            for edits in (
                {"tasks.test:unit.cmds.+": {"task": "maps:docs"}},
                {"tasks.test:unit:nix.cmds.0": GONE},
                {"tasks.test:unit:builds.cmds.+": {"task": "maps:test"}},
                {"tasks.test:unit:builds.silent": True},
                {"tasks.test:unit:longest": GONE},
                {"tasks.test:unit:longest.silent": True},
                {"tasks.test:unit:python": GONE},
                {"tasks.test:unit:python.silent": True},
            )
        ),
    ),
    CONFIG: (
        ({"rules.type-enum": GONE}, "has no rule type-enum"),
        ({"rules.type-enum.2": []}, "lists no type"),
    ),
    "mise.toml": (
        ({'"armorer",': ""}, "does not list armorer"),
        ({'"armorer",': '"armorer", "gone",'}, "where git tracks no mise.toml"),
        (
            {"[settings]": '[env]\nTASK_DRY = "1"\n\n[settings]'},
            "mise.toml sets a variable of Task, such as TASK_DRY",
        ),
    ),
    "tools/checks/Taskfile.go.yml": (
        (
            {"tasks.check.ignore_error": True},
            "tools/checks/Taskfile.go.yml can turn a task green",
        ),
    ),
    "tools/checks/Taskfile.yml": (
        *unheld("tools/checks/Taskfile.yml"),
        *(
            (
                {"tasks.refusals:check.cmds.0": command},
                "lose its failure, by [command 1 of refusals:check]",
            )
            for command in (f"! {SUITE}", f"{SUITE} || true")
        ),
    ),
    "monados/scripts/pinned.bash": (
        (
            {"readonly TRIES=3": "readonly TRIES=1"},
            "monados/scripts/pinned.bash is not tools/checks/scripts/pinned",
        ),
        (GONE, "monados/scripts/pinned.bash is not tools/checks/scripts/"),
    ),
    "tools/commits/Taskfile.yml": unheld("tools/commits/Taskfile.yml"),
    "tools/maps/Taskfile.yml": (
        *unheld("tools/maps/Taskfile.yml"),
        ({"tasks.lock:check": GONE}, "does not run mise:lock:check of Task"),
    ),
    "Taskfile.mise.yml": tuple(
        (edits, f"{task} of Taskfile.mise.yml, which every module runs, is")
        for task, edits in (
            ("bootstrap", {"tasks.bootstrap.cmds.0": "{{.SCRIPTS}}/bootstrap"}),
            ("lock", {"tasks.lock.cmds.0": LOCK}),
            (
                "lock:check",
                {"tasks.lock:check.cmds.0": "{{.SCRIPTS}}/lock {{.MODULE}}"},
            ),
            ("lock:check", {"tasks.lock:check.cmds.0": LOCK}),
            ("lock:check", {"tasks.lock:check.requires": GONE}),
            ("lock:check", {"tasks.lock:check": GONE}),
        )
    ),
    "scripts/ci/label": (
        (
            {"readonly TYPES='build chore": "readonly TYPES='build"},
            "does not list the types of commitlint",
        ),
        (
            {"readonly PRODUCTS='armorer monados'": "readonly PRODUCTS='a'"},
            "have a, which commitlint does not allow as a scope",
        ),
        (
            {"PRODUCTS='armorer monados'": "PRODUCTS='armorer monados repo'"},
            "the labels armorer, repo and no other",
        ),
    ),
    "tools/checks/flake.lock": (
        (
            {"nodes.root.inputs.disko": "disko"},
            "with no release age, which only nixpkgs may do",
        ),
        (
            {"nodes.nixpkgs.locked.lastModified": 9999999999},
            "holds a newer nixpkgs than monados/flake.lock",
        ),
    ),
    "monados/Taskfile.yml": (
        *unheld("monados/Taskfile.yml"),
        ({"tasks.bench:new": {}}, "the benchmarks of the tasks bench:<name>"),
        ({"tasks.bench.cmds.0": GONE}, "the benchmarks of the task bench of"),
        (
            {"tasks.test:unit:builds.cmds.0": LOCK},
            "test:unit:builds of monados/Taskfile.yml is not test:unit",
        ),
        (
            {"tasks.test:unit:longest.cmds.0": LOCK},
            "test:unit:longest of monados/Taskfile.yml is not test:unit",
        ),
        (
            {"tasks.test:unit:python.cmds.0": LOCK},
            "test:unit:python of monados/Taskfile.yml is not test:unit",
        ),
        *(
            (edits, f"lose its failure, by [{what}]")
            for what, edits in (
                ("command 1 of lint", {"tasks.lint.cmds.0.for": []}),
                ("command 1 of lint", {"tasks.lint.cmds.0.for.var": "GONE"}),
                ("command 1 of lint", {"tasks.lint.cmds.0.vars": GONE}),
                ("command 1 of lint", {"tasks.lint.cmds.0.task": GONE}),
                ("command 1 of lint", {"tasks.lint.vars": GONE}),
                (
                    "vars of lint, command 1 of lint",
                    {"tasks.lint.vars.PROGRAMS.sh": "git ls-files"},
                ),
            )
        ),
        *(
            (edits, "clocks:check of monados/Taskfile.yml does not run")
            for edits in (
                {"tasks.clocks:check": GONE},
                {"tasks.clocks:check.cmds.0": LOCK},
                {"tasks.clocks:check.silent": True},
            )
        ),
        *(
            (
                {f"tasks.{name}.cmds.+": {"task": "clocks:check"}},
                "something else runs clocks:check",
            )
            for name in ("check", "verify")
        ),
    ),
}


def program(name: str) -> str:
    found = shutil.which(name)
    if found is None:
        message = f"{name} not found in PATH"
        raise FileNotFoundError(message)
    return found


def place(data: Tree, key: str) -> str | int:
    if isinstance(data, dict):
        return key
    if key.removeprefix("-").isdigit():
        return int(key)
    return next(i for i, item in enumerate(data) if key in item)


def edit(data: Tree, path: str, value: object) -> None:
    *way, last = path.split(".")
    for key in way:
        data = data[place(data, key)]
    if last == "+":
        data.append(value)
    elif value is GONE:
        del data[place(data, last)]
    else:
        data[place(data, last)] = value


class Docs(unittest.TestCase):
    env: dict[str, str]
    commitlint: Path
    repo: Path

    @classmethod
    def setUpClass(cls) -> None:
        folder = TemporaryDirectory()
        cls.addClassCleanup(folder.cleanup)
        cls.repo = Path(folder.name) / "repo"
        cls.commitlint = Path(folder.name) / "commitlint"
        cls.env = {
            **{k: v for k, v in os.environ.items() if not k.startswith("GIT_")},
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "MISE_TRUSTED_CONFIG_PATHS": f"{ROOT}:{folder.name}",
            "XDG_CONFIG_HOME": "/dev/null",
        }
        tracked = cls.run_in(ROOT, "git", "ls-files", "--", *READ)
        for name in tracked.splitlines():
            (cls.repo / name).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(ROOT / name, cls.repo / name)
        cls.run_in(cls.repo, "git", "init", "--quiet")
        cls.run_in(cls.repo, "git", "add", ".")
        cls.write_as_json()
        cls.write_commitlint()

    @classmethod
    def run_in(cls, folder: Path, name: str, *arguments: str) -> str:
        return subprocess.run(
            [program(name), *arguments],
            check=True,
            cwd=folder,
            env=cls.env,
            stdout=subprocess.PIPE,
            text=True,
        ).stdout

    @classmethod
    def write_as_json(cls) -> None:
        module = str(ROOT / "tools/maps")
        gomplate = cls.run_in(ROOT, "mise", "-C", module, "which", "gomplate")
        for name in BREACHES:
            if name.endswith(".yml"):
                file = cls.repo / name
                text = cls.run_in(
                    cls.repo,
                    gomplate.strip(),
                    "--context",
                    f".={file}",
                    "--in",
                    "{{ data.ToJSON . }}",
                )
                file.write_text(text)

    @classmethod
    def write_commitlint(cls) -> None:
        release = json.loads((cls.repo / ".github/release.yml").read_text())
        labels = {
            label
            for category in release["changelog"]["categories"]
            for label in category["labels"]
        }
        types = sorted(labels - {"*", "dependencies"})
        config = {
            "rules": {
                "scope-enum": [2, "always", ["armorer", "monados", "repo"]],
                "type-enum": [2, "always", types],
            }
        }
        (cls.repo / CONFIG).write_text(json.dumps(config))
        cls.commitlint.write_text(PRINT_CONFIG)
        cls.commitlint.chmod(0o700)

    def docs(self) -> tuple[int, str]:
        done = subprocess.run(
            [
                self.repo / "tools/maps/scripts/docs",
                "--check",
                "--commitlint",
                self.commitlint,
            ],
            capture_output=True,
            check=False,
            env=self.env,
            text=True,
        )
        return done.returncode, done.stderr.replace(r"\"", '"')

    def broken(self, name: str, edits: Edits) -> tuple[int, str]:
        file = self.repo / name
        before = file.read_bytes()
        if not isinstance(edits, dict):
            file.unlink()
        elif file.suffix in {"", ".bash", ".md", ".toml"}:
            text = before.decode()
            for old, new in edits.items():
                self.assertEqual(text.count(old), 1, old)
                text = text.replace(old, new)
            file.write_text(text)
        else:
            data = json.loads(before)
            for path, value in edits.items():
                edit(data, path, value)
            file.write_text(json.dumps(data))
        try:
            return self.docs()
        finally:
            file.write_bytes(before)

    def test_the_files_of_today_pass(self) -> None:
        status, said = self.docs()
        self.assertEqual(status, 0, said)

    def test_what_the_alert_leaves_free_passes(self) -> None:
        status, said = self.broken(
            ".github/workflows/settings.yml",
            {
                "jobs.alert.runs-on": "ubuntu-28.04",
                "jobs.alert.steps.0.uses": f"actions/checkout@{'0' * 40}",
            },
        )
        self.assertEqual(status, 0, said)

    def test_a_new_task_like_the_others_passes(self) -> None:
        said = '"${WHY:?say why}" "${HOW:-}"'
        status, told = self.broken(
            "monados/Taskfile.yml",
            {
                "tasks.new": {
                    "cmds": [
                        f"{{{{.SCRIPTS}}}}/new/it --a-b ./c_1 {said}",
                        "{{.SCRIPTS}}/new {{.CLI_ARGS}} .",
                        f'{SUITE[:-1]}/new"',
                        {"task": "go:test", "vars": {"MODULE": PROGRAM}},
                    ],
                    "desc": "Do it",
                    "dir": "{{.ROOT_DIR}}",
                    "interactive": True,
                    "requires": {"vars": ["MODULE"]},
                    "silent": True,
                },
                "vars.NEW": PROGRAM,
            },
        )
        self.assertEqual(status, 0, told)

    def test_what_an_update_of_renovate_moves_passes(self) -> None:
        moved = "0" * 40
        for name, edits in (
            (
                "monados-release.yml",
                {
                    "jobs.choose.steps.0.uses": f"actions/checkout@{moved}",
                    "jobs.publish.steps.0.uses": f"actions/checkout@{moved}",
                },
            ),
            (
                "renovate.yml",
                {
                    "jobs.renovate.steps.-1.uses": (
                        f"renovatebot/github-action@{moved}"
                    ),
                    IMAGE: f"renovate/renovate:45.0.1@sha256:{'0' * 64}",
                },
            ),
            (
                "settings.yml",
                {
                    "jobs.check.steps.2.uses": (
                        f"actions/create-github-app-token@{moved}"
                    ),
                },
            ),
        ):
            with self.subTest(file=name):
                status, said = self.broken(f".github/workflows/{name}", edits)
                self.assertEqual(status, 0, said)

    def test_a_job_that_runs_another_task_leaves_the_map(self) -> None:
        status, said = self.broken(
            ".github/workflows/ci.yml", {"jobs.check.steps.2.run": "true"}
        )
        self.assertEqual(status, 1)
        self.assertIn("are not in line: run task docs", said)

    def test_each_rule_refuses_what_breaks_it(self) -> None:
        refusals = []
        for name, breaches in BREACHES.items():
            for edits, rule in breaches:
                with self.subTest(file=name, rule=rule):
                    status, said = self.broken(name, edits)
                    refusals.append(said)
                    self.assertIn(rule, said)
                    self.assertEqual(status, 65)
        templates = "".join(
            path.read_text()
            for path in sorted((ROOT / "tools/maps/templates").iterdir())
        )
        rules = RULE.findall(templates)
        self.assertEqual(len(rules), templates.count("test.Assert"))
        for rule in rules:
            words = re.escape(json.loads(f'"{rule}"'))
            said = re.compile(re.sub(r"%[ds]", ".*", words))
            with self.subTest("a rule that nothing here breaks", rule=rule):
                self.assertTrue(any(map(said.search, refusals)))
