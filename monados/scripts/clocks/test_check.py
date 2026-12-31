# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

MODULE = Path(__file__).resolve().parents[2]
CLOCKS = "modules/network/clocks.json"
FILES = (
    "flake.lock",
    "scripts/clocks/check",
    "scripts/frame.bash",
    "scripts/pinned.bash",
)
ADDRESSES = {
    "one.example": ["192.0.2.12", "2001:db8::12"],
    "named.example": [],
    "two.example": ["198.51.100.1"],
}
NIX = """#!/usr/bin/env bash
[[ $* == *" --inputs-from path:${WORK}/monados nixpkgs#"* ]] || exit 3
case ${!#} in
  'nixpkgs#jq^bin' | 'nixpkgs#bind^dnsutils') echo "${WORK}/pinned" ;;
  *) exit 3 ;;
esac
"""
DIG = """#!/usr/bin/env bash
echo "$*" >>"${WORK}/asked"
question=${*: -3:1}.${!#}
nth=$(grep --count --fixed-strings -- "-t ${*: -3:1} -q ${!#}" "${WORK}/asked")
said=${WORK}/said/${question}.${nth}
[[ -e ${said} ]] || said=${WORK}/said/${question}
cat -- "${said}"
[[ $(<"${said}") != *'no servers could be reached' ]] || exit 9
"""
SLEEP = """#!/usr/bin/env bash
echo "sleep $*" >>"${WORK}/asked"
"""
SILENT = """\
;; Connection to 9.9.9.9#853(9.9.9.9) for one.example failed: timed out.
;; no servers could be reached
"""
FORGED = """\
;; TLS peer certificate verification for 9.9.9.9#853 failed: hostname mismatch
"""


def answer(*records: str, status: str = "NOERROR") -> str:
    head = (
        ";; Got answer:\n"
        f";; ->>HEADER<<- opcode: QUERY, status: {status}, id: 47536\n"
        f";; flags: qr rd ra; QUERY: 1, ANSWER: {len(records)}, ADDITIONAL: 1\n"
        "\n;; OPT PSEUDOSECTION:\n; EDNS: version: 0, flags:; udp: 1232\n"
    )
    return "\n".join((f"{head};; ANSWER SECTION:", *records, ""))


def asked(resolver: str, name: str, kind: str) -> str:
    address, host = resolver.split()
    return (
        f"-r @{address} +tls +tls-ca +tls-hostname={host} +tries=1 +time=5 "
        f"+noall +comments +answer -t {kind} -q {name}"
    )


QUAD9 = "9.9.9.9 dns.quad9.net"
CLOUDFLARE = "1.1.1.1 cloudflare-dns.com"
ONE = answer("one.example.\t5\tIN\tA\t192.0.2.12")
QUESTIONS = (
    ("one.example", "A"),
    ("one.example", "AAAA"),
    ("two.example", "A"),
)
EACH_ONCE = [asked(QUAD9, *question) for question in QUESTIONS]


class CheckTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        self.module = self.work / "monados"
        for name in FILES:
            file = self.module / name
            file.parent.mkdir(exist_ok=True, parents=True)
            shutil.copy(MODULE / name, file)
        self.clocks = self.module / CLOCKS
        self.clocks.parent.mkdir(parents=True)
        self.clocks.write_text(json.dumps(ADDRESSES))
        for name in ("bin", "pinned/bin", "said"):
            (self.work / name).mkdir(parents=True)
        for name, text in (
            ("bin/nix", NIX),
            ("bin/sleep", SLEEP),
            ("pinned/bin/dig", DIG),
        ):
            (self.work / name).write_text(text)
            (self.work / name).chmod(0o755)
        (self.work / "pinned/bin/jq").symlink_to(str(shutil.which("jq")))
        self.says("A.one.example", ONE)
        self.says(
            "AAAA.one.example",
            answer(
                "one.example.\t5\tIN\tAAAA\t2001:db8::ff",
                "one.example.\t5\tIN\tAAAA\t2001:db8::12",
            ),
        )
        self.says(
            "A.two.example",
            answer(
                "two.example.\t5\tIN\tCNAME\tthree.example.",
                "three.example.\t5\tIN\tA\t198.51.100.1",
            ),
        )

    def says(self, question: str, text: str) -> None:
        (self.work / "said" / question).write_text(text)

    def ends(self, status: int, *arguments: str) -> tuple[str, str]:
        before = self.clocks.read_bytes()
        ended = subprocess.run(
            [self.module / "scripts/clocks/check", *arguments],
            capture_output=True,
            check=False,
            env={
                "PATH": f"{self.work}/bin:{os.environ['PATH']}",
                "WORK": str(self.work),
            },
            text=True,
            timeout=60,
        )
        self.assertEqual(ended.returncode, status, ended.stderr)
        self.assertEqual(self.clocks.read_bytes(), before)
        return ended.stdout, ended.stderr

    def asked(self) -> list[str]:
        file = self.work / "asked"
        return file.read_text().splitlines() if file.exists() else []

    def test_each_address_in_its_answer_is_green(self) -> None:
        got, said = self.ends(0)
        self.assertIn("still gives each address", got)
        self.assertEqual(said, "")
        self.assertEqual(self.asked(), EACH_ONCE)

    def test_an_address_that_is_gone_is_red_at_once(self) -> None:
        given = answer("one.example.\t5\tIN\tA\t192.0.2.123")
        for question, gone, text, now in (
            ("A.one.example", "192.0.2.12", given, "192.0.2.123"),
            ("A.one.example", "192.0.2.12", answer(), "none"),
            ("AAAA.one.example", "2001:db8::12", answer(), "none"),
            (
                "A.two.example",
                "198.51.100.1",
                answer(status="NXDOMAIN"),
                "none",
            ),
        ):
            with self.subTest(question, now=now):
                self.setUp()
                self.says(question, text)
                name = question.split(".", 1)[1]
                got, said = self.ends(1)
                self.assertEqual(got, "")
                self.assertIn(
                    f"{gone} is no longer an address of {name}: "
                    f"the DNS gives {now}.",
                    said,
                )
                proof = f"-servername {name} -verify_hostname {name} -"
                self.assertIn(proof, said)
                self.assertEqual(said.count("error:"), 1)
                self.assertNotIn("no answer", said)
                self.assertEqual(self.asked(), EACH_ONCE)

    def test_no_answer_goes_to_the_other_resolver_alone(self) -> None:
        for silence in (
            SILENT,
            FORGED,
            answer(status="SERVFAIL"),
            answer(status="REFUSED"),
        ):
            with self.subTest(silence):
                self.setUp()
                self.says("A.one.example.1", silence)
                said = self.ends(0)[1]
                self.assertIn("no answer from dns.quad9.net for one", said)
                self.assertNotIn("error:", said)
                again = asked(CLOUDFLARE, "one.example", "A")
                self.assertEqual(self.asked(), [*EACH_ONCE, "sleep 30", again])

    def test_no_answer_at_all_is_not_an_address_gone(self) -> None:
        for silence in (SILENT, FORGED, answer(status="SERVFAIL")):
            with self.subTest(silence):
                self.setUp()
                self.says("A.one.example", silence)
                got, said = self.ends(69)
                self.assertEqual(got, "")
                self.assertIn("error: no answer for one.example in 4", said)
                self.assertIn("whether 192.0.2.12 is still", said)
                self.assertNotIn("no longer", said)
                again = [
                    line
                    for resolver in (CLOUDFLARE, QUAD9, CLOUDFLARE)
                    for line in (
                        "sleep 30",
                        asked(resolver, "one.example", "A"),
                    )
                ]
                self.assertEqual(self.asked(), [*EACH_ONCE, *again])

    def test_an_address_gone_is_told_beside_a_silence(self) -> None:
        self.says("A.one.example", SILENT)
        self.says("A.two.example", answer())
        said = self.ends(1)[1]
        self.assertIn("198.51.100.1 is no longer an address of two", said)
        self.assertIn("error: no answer for one.example in 4", said)

    def test_the_second_resolver_can_say_that_it_is_gone(self) -> None:
        self.says("A.one.example.1", SILENT)
        self.says("A.one.example", answer("one.example.\t5\tIN\tA\t192.0.2.1"))
        said = self.ends(1)[1]
        self.assertIn("the DNS gives 192.0.2.1.", said)

    def test_a_file_with_nothing_to_check_is_red(self) -> None:
        for text, why in (
            ("{}", "no address to check"),
            ('{"one.example": []}', "no address to check"),
            ('{"one.example": "192.0.2.12"}', "one.example has no list"),
            ('{"one.example": null}', "one.example has no list"),
            ("", "no address to check"),
            ("{", "cannot read"),
        ):
            with self.subTest(text):
                self.clocks.write_text(text)
                self.assertIn(why, self.ends(78)[1])
        self.assertEqual(self.asked(), [])

    def test_a_word_too_many_is_refused(self) -> None:
        self.assertIn("argument: x\n", self.ends(64, "x")[1])


if __name__ == "__main__":
    unittest.main()
