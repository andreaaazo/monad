// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
window.ARMORER_CASES = [
  {
    id: "landing",
    name: "Product landing",
    states: [
      {
        name: "As it opens",
        query: "view=full",
      },
      {
        name: "Dialog: get it",
        query: "view=full&open=image",
      },
      {
        name: "A menu on the dark screen",
        query: "view=full&open=guides",
      },
      {
        name: "Buttons held: pointer and focus",
        query: "view=full&force=hover:first,focus:button",
      },
    ],
  },
  {
    id: "article",
    name: "Technical article",
    states: [
      {
        name: "As it opens",
        query: "view=full",
      },
      {
        name: "A link and a button held",
        query: "view=full&force=hover:link,hover:quiet",
      },
    ],
  },
  {
    id: "benchmark",
    name: "Benchmark page",
    states: [
      {
        name: "As it opens",
        query: "view=full",
      },
      {
        name: "A list of choices open",
        query: "view=full&open=against",
      },
      {
        name: "Nothing found",
        query: "view=empty",
      },
      {
        name: "Controls held: pointer, focus, press",
        query: "view=full&force=hover:tab,focus:field,hover+pressed:button",
      },
    ],
  },
  {
    id: "dashboard",
    name: "Dashboard",
    states: [
      {
        name: "As it opens",
        query: "view=full",
      },
      {
        name: "Dialog: retry a run",
        query: "view=full&open=retry",
      },
      {
        name: "Dialog: delete the logs",
        query: "view=full&open=delete-logs",
      },
      {
        name: "Menu of a row",
        query: "view=full&open=run-more",
      },
      {
        name: "Popover of the filters",
        query: "view=full&open=outcome",
      },
      {
        name: "Reading",
        query: "view=loading",
      },
      {
        name: "Nothing found",
        query: "view=empty",
      },
      {
        name: "The forge does not answer",
        query: "view=error",
      },
      {
        name: "A row under the pointer",
        query: "view=full&force=hover:row,hover:quiet",
      },
      {
        name: "Controls held: pointer, focus, press",
        query: "view=full&force=hover:segment,focus:field,hover+pressed:first",
      },
      {
        name: "An entry of a menu under the pointer",
        query: "view=full&open=run-more&force=hover:item",
      },
    ],
  },
  {
    id: "settings",
    name: "Settings",
    states: [
      {
        name: "Changes not applied",
        query: "view=full",
      },
      {
        name: "Dialog: review the changes",
        query: "view=full&open=review",
      },
      {
        name: "A menu in a dialog",
        query: "view=full&open=review,review-more",
      },
      {
        name: "Dialog: forget the machine",
        query: "view=full&open=forget-machine",
      },
      {
        name: "A tip",
        query: "view=full&open=apply-why",
      },
      {
        name: "Applied",
        query: "view=saved",
      },
      {
        name: "Found by a search",
        query: "view=found",
      },
      {
        name: "Nothing found",
        query: "view=nothing",
      },
      {
        name: "Controls held: pointer, focus, press",
        query:
          "view=full&force=hover:switch,hover+pressed:segment,focus:field,hover:row",
      },
      {
        name: "A menu at the pointer",
        query: "view=full&open=kept-more&at=pointer",
      },
    ],
  },
  {
    id: "desktop",
    name: "Desktop application",
    states: [
      {
        name: "A token open",
        query: "view=full",
      },
      {
        name: "Two windows and a menu",
        query: "view=full&open=ramp,compare,compare-more",
      },
      {
        name: "A menu of the bar",
        query: "view=full&open=edit-menu",
      },
      {
        name: "A long list of choices",
        query: "view=full&open=light-step",
      },
      {
        name: "The menu of a row",
        query: "view=full&open=token-more",
      },
      {
        name: "Dialog: delete a token",
        query: "view=full&open=delete-token",
      },
      {
        name: "A value to correct",
        query: "view=fault",
      },
      {
        name: "Nothing chosen",
        query: "view=unchosen",
      },
      {
        name: "Nothing found",
        query: "view=nomatch",
      },
      {
        name: "Controls held: pointer, focus, press",
        query: "view=full&force=hover:row,focus:branch,hover+pressed:tab",
      },
      {
        name: "An entry of a menu under the pointer",
        query: "view=full&open=token-more&force=hover:item",
      },
    ],
  },
  {
    id: "form",
    name: "Complex form",
    states: [
      {
        name: "With errors",
        query: "view=errors",
      },
      {
        name: "A list of choices in a dialog",
        query: "view=full&open=find-disk,find-kind",
      },
      {
        name: "The menu of a row in a dialog",
        query: "view=full&open=find-disk,found-more",
      },
      {
        name: "Dialog: choose a disk",
        query: "view=full&open=find-disk",
      },
      {
        name: "A menu and its submenu",
        query: "view=full&open=disk-more,disk-set",
      },
      {
        name: "Dialog: discard",
        query: "view=full&open=discard",
      },
      {
        name: "Filled",
        query: "view=full",
      },
      {
        name: "Empty",
        query: "view=empty",
      },
      {
        name: "Sending",
        query: "view=sending",
      },
      {
        name: "Done",
        query: "view=done",
      },
      {
        name: "Controls held: pointer, focus, press",
        query:
          "view=full&force=focus:field,hover:segment,hover:quiet,hover+pressed:first",
      },
      {
        name: "An entry of a menu under the pointer",
        query: "view=full&open=disk-more&force=hover:item",
      },
    ],
  },
  {
    id: "controls",
    name: "Every control",
    states: [
      {
        name: "Every state",
        query: "",
      },
      {
        name: "A menu open",
        query: "open=more",
      },
      {
        name: "A popover open",
        query: "open=legend",
      },
      {
        name: "A tip open",
        query: "open=tip",
      },
      {
        name: "A dialog open",
        query: "open=confirm",
      },
    ],
  },
];
