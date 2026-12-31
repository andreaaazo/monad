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
[[ ${SECONDS_LEFT:-} == 6 ]] || exit 3
echo "$*" >>"${WORK}/asked"
question=${*: -3:1}.${!#}
nth=$(grep --count --line-regexp --fixed-strings -- "$*" "${WORK}/asked")
for said in "${question}${2}.${nth}" "${question}${2}" "${question}"; do
  [[ ! -e ${WORK}/said/${said} ]] || break
done
cat -- "${WORK}/said/${said}"
[[ $(<"${WORK}/said/${said}") != *'no servers could be reached' ]] || exit 9
"""
TIMEOUT = """#!/usr/bin/env bash
SECONDS_LEFT=${1} exec "${@:2}"
"""
SLEEP = """#!/usr/bin/env bash
echo "sleep $*" >>"${WORK}/asked"
"""
SILENT = """\
;; Connection to 9.9.9.9#443(9.9.9.9) for one.example failed: timed out.
;; no servers could be reached
"""
FORGED = """\
;; TLS peer certificate verification for 9.9.9.9#443 failed: hostname mismatch
"""


def answer(*records: str, status: str = "NOERROR", why: str = "") -> str:
    head = (
        ";; Got answer:\n"
        f";; ->>HEADER<<- opcode: QUERY, status: {status}, id: 47536\n"
        f";; flags: qr rd ra; QUERY: 1, ANSWER: {len(records)}, ADDITIONAL: 1\n"
        "\n;; OPT PSEUDOSECTION:\n; EDNS: version: 0, flags:; udp: 1232\n"
        f"; EDE: 22 (No Reachable Authority): ({why})\n"
    )
    return "\n".join((f"{head};; ANSWER SECTION:", *records, ""))


def asked(resolver: str, name: str, kind: str) -> str:
    address, host = resolver.split()
    return (
        f"-r @{address} +https +tls-ca +tls-hostname={host} +tries=1 +time=5 "
        f"+noall +comments +answer -t {kind} -q {name}"
    )


QUAD9 = "9.9.9.9 dns.quad9.net"
CLOUDFLARE = "1.1.1.1 cloudflare-dns.com"
WORDS = "::error::a ##[error]b, status: NOERROR, $(touch c)"
BROKEN = f";; Got bad packet: FORMERR\n12 bytes\n00 01  {WORDS}\n"
SILENCES = (
    BROKEN,
    SILENT,
    FORGED,
    "",
    answer(status="SERVFAIL", why=WORDS),
    answer(status="REFUSED"),
)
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
            ("bin/timeout", TIMEOUT),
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

    def test_an_address_that_both_resolvers_lost_is_red_at_once(self) -> None:
        given = answer("one.example.\t5\tIN\tA\t192.0.2.123")
        missing = answer(status="NXDOMAIN")
        moved = answer("two.example.\t5\tIN\tCNAME\tcafe.de.")
        for name, kind, gone, text, now in (
            ("one.example", "A", "192.0.2.12", given, "192.0.2.123"),
            ("one.example", "A", "192.0.2.12", answer(), "none"),
            ("one.example", "AAAA", "2001:db8::12", answer(), "none"),
            ("two.example", "A", "198.51.100.1", missing, "none"),
            ("two.example", "A", "198.51.100.1", moved, "none"),
        ):
            with self.subTest(name, kind=kind, text=text):
                self.setUp()
                self.says(f"{kind}.{name}", text)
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
                again = asked(CLOUDFLARE, name, kind)
                self.assertEqual(self.asked(), [*EACH_ONCE, again])

    def test_an_address_that_one_resolver_hides_is_not_gone(self) -> None:
        for resolver in ("9.9.9.9", "1.1.1.1"):
            for hidden in (answer(), answer(status="NXDOMAIN")):
                with self.subTest(resolver, hidden=hidden):
                    self.setUp()
                    self.says(f"A.one.example@{resolver}", hidden)
                    self.assertEqual(self.ends(0)[1], "")

    def test_no_answer_goes_to_the_other_resolver_alone(self) -> None:
        for silence in SILENCES:
            with self.subTest(silence):
                self.setUp()
                self.says("A.one.example@9.9.9.9", silence)
                said = self.ends(0)[1]
                self.assertIn("no answer from dns.quad9.net for one", said)
                self.assertNotIn("error:", said)
                again = asked(CLOUDFLARE, "one.example", "A")
                self.assertEqual(self.asked(), [*EACH_ONCE, again])

    def test_no_answer_at_all_is_not_an_address_gone(self) -> None:
        for silence in SILENCES:
            with self.subTest(silence):
                self.setUp()
                self.says("A.one.example", silence)
                got, said = self.ends(69)
                self.assertEqual(got, "")
                self.assertIn("error: no answer for one.example in 3", said)
                self.assertIn("whether 192.0.2.12 is still", said)
                self.assertNotIn("no longer", said)
                both = [
                    asked(resolver, "one.example", "A")
                    for resolver in (QUAD9, CLOUDFLARE)
                ]
                self.assertEqual(
                    self.asked(),
                    [*EACH_ONCE, both[1], *(["sleep 30", *both] * 2)],
                )

    def test_a_silence_that_ends_is_green(self) -> None:
        self.says("A.one.example", SILENT)
        self.says("A.one.example@9.9.9.9.2", ONE)
        self.assertIn("try 1 of 3: no answer", self.ends(0)[1])

    def test_one_resolver_alone_does_not_say_that_it_is_gone(self) -> None:
        for silent, other in (
            ("1.1.1.1", "dns.quad9.net"),
            ("9.9.9.9", "cloudflare-dns.com"),
        ):
            with self.subTest(silent):
                self.setUp()
                self.says("A.one.example", answer())
                self.says(f"A.one.example@{silent}", SILENT)
                said = self.ends(69)[1]
                self.assertIn(f"but from {other}, which does not", said)
                self.assertNotIn("no longer", said)

    def test_an_address_gone_is_told_beside_a_silence(self) -> None:
        self.says("A.one.example", SILENT)
        self.says("A.two.example", answer())
        said = self.ends(1)[1]
        self.assertIn("198.51.100.1 is no longer an address of two", said)
        self.assertIn("error: no answer for one.example in 3", said)

    def test_no_word_of_an_answer_reaches_the_log(self) -> None:
        for status, text in (
            (69, BROKEN),
            (69, answer(status="SERVFAIL", why=WORDS)),
            (1, answer(why=WORDS)),
            (1, answer(f"{WORDS}\t5\tIN\tA\t192.0.2.1", why=WORDS)),
            (1, answer(f"one.example.\t5\tIN\tA\t{WORDS}")),
        ):
            with self.subTest(text):
                self.setUp()
                self.says("A.one.example", text)
                said = self.ends(status)[1]
                for word in ("::error", "##[", "touch"):
                    self.assertNotIn(word, said)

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
