# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The seventh list of written faults, in the rules that README.md gives a product: V01 to V04 are
those the critic tried and no test saw, V05 and V06 two more of their kind, and H11 its harmless
change. Written before any of them ran here."""

README = "README.md"
LINK = "a {\n  color: inherit;\n}\n"


def rule(text):
    return [("text", README, LINK, LINK + "\n" + text + "\n")]


# fmt: off
FAULTS = [
    ("V01", "none: a colour of README", "a placeholder has the ink of a disabled control", False, [("text", README, "color: var(--color-text-placeholder);", "color: var(--color-text-disabled);")]),
    ("V02", "none: a colour of README", "the margins of a Brand page have the ink as ground", False, [("text", README, "@page { background-color: var(--color-surface-page); }", "@page { background-color: var(--color-text-primary); }")]),
    ("V03", "TestReadmeRulesHoldUnderTheseConditionsAlone", "whatever is pressed disappears", False, rule(":active { opacity: 0; }")),
    ("V04", "TestReadmeRulesHoldUnderTheseConditionsAlone", "a visited link is red", False, rule(":visited {\n  color: red;\n}")),
    ("V05", "TestReadmeRulesHoldUnderTheseConditionsAlone", "whatever is disabled disappears", False, rule(":disabled { opacity: 0; }")),
    ("V06", "TestReadmeRulesHoldUnderTheseConditionsAlone", "a link loses its ring for the keyboard", False, rule("a:focus-visible {\n  outline: none;\n}")),
    ("H11", "none: harmless", "two selectors of one rule change place", False, [("text", README, "}\n\n.button:disabled,\n.field:disabled {", "}\n\n.field:disabled,\n.button:disabled {")]),
]
