# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json

from fragments import escape, icon, state

FOLDER = "/dev/disk/by-id/"
FOUND = [
    (
        "nvme-Samsung_SSD_990_PRO_2TB_EXAMPLE0001",
        "nvme",
        "2.0 TB",
        "Blank",
        "used",
    ),
    (
        "nvme-WD_BLACK_SN850X_2000GB_EXAMPLE0002",
        "nvme",
        "2.0 TB",
        "Blank",
        "used",
    ),
    ("ata-WDC_WD40EFPX-68C6CN0_EXAMPLE0003", "hdd", "4.0 TB", "Blank", "used"),
    (
        "ata-ST4000VN006-3CW104_EXAMPLE0004",
        "hdd",
        "4.0 TB",
        "Holds partitions of a monadOS",
        "chosen",
    ),
    (
        "ata-CT2000MX500SSD1_EXAMPLE0005",
        "ssd",
        "2.0 TB",
        "Holds one partition of 2.0 TB, exFAT",
        "free",
    ),
    (
        "usb-SanDisk_Ultra_Fit_EXAMPLE0006-0:0",
        "ssd",
        "62 GB",
        "The stick this program runs from",
        "stick",
    ),
]
KINDS = {"nvme": "NVMe", "ssd": "SSD, or eMMC", "hdd": "HDD"}
DISKS = [
    {"device": FOUND[0][0], "kind": "nvme", "set": "fast"},
    {
        "device": FOUND[1][0],
        "kind": "nvme",
        "set": "fast",
        "errors": {
            "kind": "ssd",
            "set": "The fast disks are of two kinds, NVMe and SSD. Give this one to the large data, or to none.",
        },
    },
    {
        "device": FOUND[2][0],
        "kind": "hdd",
        "set": "large",
        "errors": {
            "set": "The large data has one disk, so it would have no copy. Choose none until a second one joins."
        },
    },
    {
        "device": FOUND[3][0],
        "kind": "hdd",
        "set": "large",
        "errors": {
            "device": FOUND[2][0],
            "device_error": "Disk 2 already has this name.",
            "chosen": "none",
        },
    },
]
SETS = {"fast": "Fast", "large": "Large", "none": "None"}


def within(view, changes):
    return f" data-in-{view}='{escape(json.dumps(changes))}'"


def error(name, words):
    return f'<p class="error" id="{name}" data-when="errors" hidden>{icon("error")}<span class="word">{escape(words)}</span></p>'


def device_field(index, disk, faults):
    name = f"disk-{index}-device"
    more, said = "", ""
    if "device" in faults:
        more = within(
            "errors",
            {
                "value": FOLDER + faults["device"],
                "aria-invalid": "true",
                "aria-describedby": f"{name}-error",
            },
        )
        said = error(f"{name}-error", faults["device_error"])
    empty = within("empty", {"value": ""})
    return (
        f'<div class="field" data-width="full"><label for="{name}">Path of the whole disk</label>'
        f'<div class="pair"><input class="in" id="{name}" value="{FOLDER}{escape(disk["device"])}" spellcheck="false"{more}{empty}>'
        f'<button class="btn" type="button" commandfor="find-disk" command="show-modal" data-subject="{name}"{" data-example" if index == 3 else ""} aria-label="Choose the disk {index} among those of the machine"><span class="word">Choose</span></button></div>{said}</div>'
    )


def kind_field(index, disk, faults):
    name = f"disk-{index}-kind"
    options = "".join(
        f'<option value="{kind}"{" selected" if kind == disk["kind"] else ""}>{words}</option>'
        for kind, words in KINDS.items()
    )
    more = (
        within("errors", {"value": faults["kind"]}) if "kind" in faults else ""
    )
    return f'<div class="field" data-width="half"><label for="{name}">Kind</label><span class="choice"><select class="select" id="{name}"{more}>{options}</select>{icon("expand")}</span></div>'


def set_field(index, disk, faults):
    name = f"disk-{index}-set"
    chosen = faults.get("chosen", disk["set"])
    items = []
    for value, words in SETS.items():
        attributes = " checked" if value == disk["set"] else ""
        changes = {"checked": value == chosen}
        if "set" in faults and value == chosen:
            changes |= {
                "aria-invalid": "true",
                "aria-describedby": f"{name}-error",
            }
        items.append(
            f'<label class="seg-item" data-control><input type="radio" name="{name}" value="{value}"{attributes}{within("errors", changes) if faults else ""}><span class="word">{words}</span></label>'
        )
    said = error(f"{name}-error", faults["set"]) if "set" in faults else ""
    return f'<div class="field" data-width="half"><span class="label" id="{name}">Data it holds</span><div class="seg" role="radiogroup" aria-labelledby="{name}">{"".join(items)}</div>{said}</div>'


def disk_entries():
    entries = []
    for index, disk in enumerate(DISKS):
        faults = disk.get("errors", {})
        seen = ' data-when="full errors sending"' if index else ""
        example = " data-example" if index == 1 else ""
        entries.append(
            f'<li class="entry" role="group" aria-labelledby="disk-{index}" data-menu="disk-more" data-subject="disk-{index}"{example}{seen}>\n'
            f'<div class="entry-head"><h3 class="t-strong" id="disk-{index}">Disk {index}</h3>'
            f'<button class="btn quiet" type="button" popovertarget="disk-more" aria-haspopup="menu" aria-label="More about the disk {index}"><span class="word">More</span>{icon("expand")}</button></div>\n'
            f'<div class="fields">{device_field(index, disk, faults)}\n{kind_field(index, disk, faults)}\n{set_field(index, disk, faults)}</div></li>'
        )
    return "\n".join(entries)


def found_rows():
    rows = []
    for name, kind, size, holds, use in FOUND:
        taken = {
            "used": "Already in the list",
            "stick": "Not a disk to install on",
        }.get(use)
        chosen = use == "chosen"
        key = name.rsplit("EXAMPLE", 1)[1][:4]
        rows.append(
            f'<tr aria-selected="{str(chosen).lower()}" data-menu="found-more">'
            f'<td><label class="opt"><input class="ring" type="radio" name="found" aria-labelledby="found-{key}"{" checked" if chosen else ""}{" disabled" if taken else ""}></label></td>'
            f'<th scope="row" id="found-{key}"><code>{escape(name)}</code></th><td>{KINDS[kind].split(",")[0]}</td><td class="num">{size.replace(" ", "&nbsp;")}</td>'
            f"<td>{state('warning', holds) if use in {'chosen', 'free'} else escape(taken or holds)}</td>"
            f'<td><button class="btn quiet" type="button" popovertarget="found-more" aria-haspopup="menu" aria-label="More about {escape(name)}"><span class="word">More</span>{icon("expand")}</button></td></tr>'
        )
    return "\n".join(rows)
