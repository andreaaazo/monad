# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, re

J = os.environ["WORK"] + "/"
P = J + "pkg/"
S = {
    "lucide": P + "lucide-static/package/icons/%s.svg",
    "tabler": P + "_tabler_icons/package/icons/outline/%s.svg",
    "phosphor": P + "_phosphor-icons_core/package/assets/regular/%s.svg",
    "iconoir": P + "iconoir/package/icons/regular/%s.svg",
    "heroicons": P + "heroicons/package/24/outline/%s.svg",
    "remix": P + "remixicon/package/icons/%s-line.svg",
    "bootstrap": P + "bootstrap-icons/package/icons/%s.svg",
    "carbon": P + "_carbon_icons/package/svg/32/%s.svg",
    "fluent": P + "_fluentui_svg-icons/package/icons/%s_20_regular.svg",
    "octicons": P + "_primer_octicons/package/build/svg/%s-16.svg",
    "radix": J + "src/radix/packages/radix-icons/icons/%s.svg",
    "atlassian": P + "_atlaskit_icon/package/svgs/core/%s.svg",
    "polaris": P + "_shopify_polaris-icons/package/dist/svg/%sIcon.svg",
    "spectrum2": J
    + "src/spectrum2/packages/@react-spectrum/s2/s2wf-icons/S2_Icon_%s_20_N.svg",
    "cloudscape": J + "src/cloudscape/src/icon/icons/%s.svg",
    "codex": P + "_wikimedia_codex-icons/package/dist/images/%s.svg",
}
C = "search settings close check chevron-down arrow-right download copy trash info warning file external calendar code lock".split()
M = {
    "lucide": "search settings x check chevron-down arrow-right download copy trash-2 info triangle-alert file-text external-link calendar code lock",
    "tabler": "search settings x check chevron-down arrow-right download copy trash info-circle alert-triangle file-text external-link calendar code lock",
    "phosphor": "magnifying-glass gear x check caret-down arrow-right download-simple copy trash info warning file-text arrow-square-out calendar-blank code lock",
    "iconoir": "search settings xmark check nav-arrow-down arrow-right download copy trash info-circle warning-triangle page open-new-window calendar code lock",
    "heroicons": "magnifying-glass cog-6-tooth x-mark check chevron-down arrow-right arrow-down-tray square-2-stack trash information-circle exclamation-triangle document-text arrow-top-right-on-square calendar code-bracket lock-closed",
    "remix": "System/search System/settings-3 System/close System/check Arrows/arrow-down-s Arrows/arrow-right System/download Document/file-copy System/delete-bin System/information System/alert Document/file-text System/external-link Business/calendar Development/code System/lock",
    "bootstrap": "search gear x-lg check-lg chevron-down arrow-right download copy trash info-circle exclamation-triangle file-text box-arrow-up-right calendar code lock",
    "carbon": "search settings close checkmark chevron--down arrow--right download copy trash-can information warning--alt document launch calendar code locked",
    "fluent": "search settings dismiss checkmark chevron_down arrow_right arrow_download copy delete info warning document_text open calendar code lock_closed",
    "octicons": "search gear x check chevron-down arrow-right download copy trash info alert file link-external calendar code lock",
    "radix": "magnifying-glass gear cross-2 check chevron-down arrow-right download copy trash info-circled exclamation-triangle file-text external-link calendar code lock-closed",
    "atlassian": "search settings cross check-mark chevron-down arrow-right download copy delete status-information status-warning file link-external calendar angle-brackets lock-locked",
    "polaris": "Search Settings X Check ChevronDown ArrowRight ArrowDown Duplicate Delete Info AlertTriangle Note External Calendar Code Lock",
    "spectrum2": "Search Settings Close Checkmark ChevronDown - Download Copy Delete InfoCircle AlertTriangle FileText OpenIn Calendar Code Lock",
    "cloudscape": "search settings close check angle-down arrow-right download copy remove status-info status-warning file external calendar script lock-private",
    "codex": "search settings close check expand arrowNext download copy trash info alert article linkExternal calendar code lock",
}
if __name__ == "__main__":
    for s, f in S.items():
        d = os.path.dirname(f % "x")
        names = M[s].split()
        assert len(names) == 16, s
        for c, n in zip(C, names):
            p = f % n
            if not os.path.exists(p):
                base = re.split(r"[-_ ]", n.lower().split("/")[-1])[0][:6]
                pre = os.path.dirname(p)
                cand = [x for x in os.listdir(pre) if base in x.lower()][:14]
                print(s, c, n, "MISSING", cand)
