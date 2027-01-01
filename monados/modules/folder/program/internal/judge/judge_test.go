// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,goconst,gosec,maintidx // Names and fixtures are the specification.
package judge_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestAsksNixForEachMachine is each word that Nix gets, as a literal.
func TestAsksNixForEachMachine(t *testing.T) {
	t.Parallel()

	nix, said := stand(t, `case "$*" in *attrNames*) echo '["bed","desk"]' ;; `+
		`*.bed.*) echo /nix/store/1-bed ;; *) echo /nix/store/2-desk ;; esac`)
	made, err := nix.Makes(t.Context(), "/some/copy")
	want := map[string]string{"bed": "/nix/store/1-bed", "desk": "/nix/store/2-desk"}
	if err != nil || !maps.Equal(made, want) {
		t.Fatalf("the machines are %v, not %v: %v", made, want, err)
	}
	const always = "--extra-experimental-features nix-command flakes eval --read-only " +
		"--no-update-lock-file --no-eval-cache "
	system := ".config.system.build.toplevel\n"
	words := always + "--json path:/some/copy#nixosConfigurations --apply builtins.attrNames\n" +
		always + "--raw path:/some/copy#nixosConfigurations.bed" + system +
		always + "--raw path:/some/copy#nixosConfigurations.desk" + system
	if typed := said(); typed != words {
		t.Fatalf("Nix was asked\n%s\nnot\n%s", typed, words)
	}
}

// TestReadsTheFolderAlone is the true Nix on a folder that names another one, which its lock
// does not hold.
func TestReadsTheFolderAlone(t *testing.T) {
	t.Parallel()

	other, folder := t.TempDir(), t.TempDir()
	flake := `{
  inputs.seen = { url = "path:` + other + `"; flake = false; };
  outputs = { seen, ... }: {
    nixosConfigurations.bed.config.system.build.toplevel.outPath =
      builtins.readFile (seen + "/said");
  };
}`
	err := errors.Join(
		os.WriteFile(filepath.Join(other, "said"), []byte("read"), 0o600),
		os.WriteFile(filepath.Join(folder, "flake.nix"), []byte(flake), 0o600),
	)
	if err != nil {
		t.Fatal(err)
	}
	nix := &judge.Judge{Home: t.TempDir(), Nix: trial.Nix(t)}
	made, err := nix.Makes(t.Context(), folder)
	const want = "the folder does not evaluate: flake.lock does not match flake.nix"
	if !errors.Is(err, judge.ErrMachine) || err.Error() != want {
		t.Fatalf("it makes %v, and says %v", made, err)
	}
	if _, err = os.Stat(filepath.Join(folder, "flake.lock")); err == nil {
		t.Fatal("it wrote a lock")
	}
}

// TestTakesNoDataThatDoesNotReadByItself is the true Nix on a person whom a machine reads, by
// what its own flake.nix gives them, and nobody else can.
func TestTakesNoDataThatDoesNotReadByItself(t *testing.T) {
	t.Parallel()

	folder, nix := t.TempDir(), &judge.Judge{Home: t.TempDir(), Nix: trial.Nix(t)}
	trial.Fill(t, folder, map[string]string{
		"flake.nix":               `{ outputs = _: { nixosConfigurations = { }; }; }`,
		"people/alice/person.nix": `{ sshKeys = import ./keys.nix; }`,
		"people/alice/keys.nix":   `{ }`,
	})
	if made, err := nix.Makes(t.Context(), folder); err != nil || len(made) > 0 {
		t.Fatalf("it makes %v: %v", made, err)
	}
	for keys, why := range map[string]string{
		"{ lib }: { }": "error: ", "{ lap = 5; }": "it is no data of a machine or of a person: ",
	} {
		trial.Fill(t, folder, map[string]string{"people/alice/keys.nix": keys})
		_, err := nix.Makes(t.Context(), folder)
		if !errors.Is(err, judge.ErrMachine) ||
			!strings.HasPrefix(err.Error(), "people/alice/person.nix does not evaluate: "+why) {
			t.Errorf("with %s it says %v", keys, err)
		}
	}
}

// TestSaysWhatASwitchBuilds is the true Nix on machines that say one thing of themselves and are
// built as another, or as more than one.
func TestSaysWhatASwitchBuilds(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	err := os.WriteFile(filepath.Join(folder, "flake.nix"), []byte(`{
  outputs = _: let
    makes = name: more: derivation ({
      inherit name; builder = "/bin/sh"; system = "x86_64-linux";
    } // more);
    runs = makes "runs" { };
  in {
    nixosConfigurations = builtins.mapAttrs (_: made: { config.system.build.toplevel = made; }) {
      bed = runs;
      desk = makes "another" { } // {
        outPath = builtins.unsafeDiscardStringContext runs.outPath;
      };
      lamp = makes (import (makes "built" { })) { };
      mute = builtins.trace "cannot connect to socket" (makes (import (makes "built" { })) { });
      sofa = makes "two" { outputs = [ "out" "more" ]; } // {
        meta.outputsToInstall = [ "out" "more" ];
      };
    };
  };
}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	nix := &judge.Judge{Home: t.TempDir(), Nix: trial.Nix(t)}
	for machine, want := range map[string]string{"bed": "-runs", "desk": "-another"} {
		if built, buildErr := nix.Builds(t.Context(), folder, machine); buildErr != nil ||
			!strings.HasSuffix(built, want) {
			t.Errorf("of %s it says %q: %v", machine, built, buildErr)
		}
	}
	for machine, want := range map[string]string{
		"lamp":   "'allow-import-from-derivation' is disabled",
		"mute":   "mute does not evaluate: ",
		"nobody": "nobody does not evaluate: ",
		"sofa":   "sofa does not evaluate: it is no one system",
	} {
		if built, buildErr := nix.Builds(t.Context(), folder, machine); buildErr == nil ||
			!errors.Is(buildErr, judge.ErrMachine) || !strings.Contains(buildErr.Error(), want) {
			t.Errorf("of %s it says %q: %v", machine, built, buildErr)
		}
	}
}

// TestTakesASystemByItsPlace is a machine that is a system of the store, and no derivation.
func TestTakesASystemByItsPlace(t *testing.T) {
	t.Parallel()

	nix, said := stand(t, `echo '["/nix/store/1-bed"]'`)
	built, err := nix.Builds(t.Context(), "/some/copy", "bed")
	if err != nil || built != "/nix/store/1-bed" {
		t.Fatalf("it says %q: %v", built, err)
	}
	const words = "--extra-experimental-features nix-command flakes build --dry-run --no-link " +
		"--option allow-import-from-derivation false --option substitute false " +
		"--no-update-lock-file --no-eval-cache --json " +
		"path:/some/copy#nixosConfigurations.bed.config.system.build.toplevel\n"
	if typed := said(); typed != words {
		t.Errorf("Nix was asked %q", typed)
	}
}

// TestMovesOneInputToItsNewest is the true Nix on a lock of before: monadOS comes with what its own
// lock says, and another input stays where it was, though it has a newer one too.
func TestMovesOneInputToItsNewest(t *testing.T) {
	t.Parallel()

	root, nix := t.TempDir(), &judge.Judge{Home: t.TempDir(), Nix: trial.Nix(t)}
	flake := func(name, inputs, is string) {
		trial.Fill(t, root, map[string]string{name + "/flake.nix": "{\n  inputs = { " + inputs +
			" };\n  outputs = _: { is = \"" + is + "\"; };\n}\n"})
	}
	input := func(name string) string {
		return name + ".url = \"path:" + root + "/" + name + "\"; "
	}
	hashes := func() map[string]string {
		t.Helper()

		var lock struct {
			Nodes map[string]map[string]any `json:"nodes"`
		}
		content, err := os.ReadFile(filepath.Join(root, "folder", "flake.lock"))
		if err == nil {
			err = json.Unmarshal(content, &lock)
		}
		if err != nil {
			t.Fatal(err)
		}
		found := make(map[string]string)
		for name, node := range lock.Nodes {
			found[name] = fmt.Sprint(node["locked"])
		}

		return found
	}
	flake("deep", "", "the first")
	flake("monad", input("deep"), "the first")
	flake("other", "", "the first")
	flake("folder", input("monad")+input("other"), "")
	renews := func(input string) map[string]string {
		t.Helper()

		if err := nix.Renews(t.Context(), filepath.Join(root, "folder"), input); err != nil {
			t.Fatal(err)
		}

		return hashes()
	}
	before := renews("monad")
	flake("monad", input("deep"), "the newest")
	flake("other", "", "the newest")
	after := renews("monad")
	if !strings.Contains(before["monad"], "narHash") || after["monad"] == before["monad"] ||
		after["other"] != before["other"] || after["deep"] != before["deep"] ||
		!strings.Contains(after["deep"], "narHash") {
		t.Fatalf("of\n%v\nit makes\n%v", before, after)
	}
}

// TestAsksForTheNewestInAHomeOfItsOwn is each word that Nix gets, and a home that holds nothing:
// what
// it heard there before would pass for the newest with no network.
func TestAsksForTheNewestInAHomeOfItsOwn(t *testing.T) {
	t.Parallel()

	log := filepath.Join(t.TempDir(), "log")
	nix := &judge.Judge{Home: t.TempDir(), Nix: trial.Stand(t, "nix", "../trial/testdata/stand",
		"echo \"$HOME|$(ls -A \"$HOME\")|$*\" >"+log+"\n")}
	trial.Fill(t, nix.Home, map[string]string{"heard": ""})
	if err := nix.Renews(t.Context(), "/some/copy", "monad"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	words := strings.SplitN(string(content), "|", 3)
	if words[0] == nix.Home || words[1] != "" || words[2] != "--extra-experimental-features "+
		"nix-command flakes flake update monad --flake path:/some/copy\n" {
		t.Fatalf("Nix is asked %q", words)
	}
	if _, err = os.Stat(words[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("its home stays: %v", err)
	}
	for story, want := range map[string]error{
		"echo 'error: unable to download x' >&2; exit 1": judge.ErrFetch,
		"echo 'error: syntax error' >&2; exit 1":         judge.ErrMachine,
	} {
		wrong, _ := stand(t, story)
		if err = wrong.Renews(t.Context(), "/some/copy", "monad"); !errors.Is(err, want) {
			t.Errorf("of %s it says %v", story, err)
		}
	}
}

// TestTellsWhoEntersAMachine is the true Nix on the users of a server: each key of each one, also
// of a
// file.
func TestTellsWhoEntersAMachine(t *testing.T) {
	t.Parallel()

	folder, nix := t.TempDir(), &judge.Judge{Home: t.TempDir(), Nix: trial.Nix(t)}
	trial.Fill(t, folder, map[string]string{"key": "ssh-ed25519 C\n", "flake.nix": `{
  outputs = _: {
    nixosConfigurations.vader.config.users.users = {
      alice.openssh.authorizedKeys = { keyFiles = [ ./key ]; keys = [ "ssh-ed25519 A" ]; };
      monad.openssh.authorizedKeys = { keyFiles = [ ]; keys = [ "restrict ssh-ed25519 B" ]; };
    };
  };
}`})
	keys, err := nix.Enters(t.Context(), folder, "vader")
	want := map[string][]string{
		"alice": {"ssh-ed25519 A", "ssh-ed25519 C\n"}, "monad": {"restrict ssh-ed25519 B"},
	}
	if err != nil || !maps.EqualFunc(keys, want, slices.Equal) {
		t.Fatalf("it lets in %q: %v", keys, err)
	}
	if _, err = nix.Enters(t.Context(), folder, "leia"); !errors.Is(err, judge.ErrMachine) {
		t.Fatalf("of a machine that is not there it says %v", err)
	}
}

// TestSaysWhatIsWrong is what Nix 2.35 prints for each fault, and the line that the owner reads.
func TestSaysWhatIsWrong(t *testing.T) {
	t.Parallel()

	for said, want := range map[string]string{
		`error: syntax error, unexpected ';'
       at /nix/store/crjcjq5k6v05cm63h55hjqdg7ixvzmrl-source/flake.nix:1:48:
            1| { outputs = _: { nixosConfigurations.a = { b = ; }; }; }
             |                                                ^
            2|`: "error: syntax error, unexpected ';' at flake.nix:1:48:",
		`error:
       … while calling the 'throw' builtin
         at /nix/store/f3zh1ip1yl17xs6najxrf46fpnqgnp5h-source/flake.nix:1:103:
            1| { outputs = _: { t = throw "Failed assertions:\n- one\n- two"; }; }
             |                      ^
            2|

       error: Failed assertions:
       - one
       - two`: "error: Failed assertions: - one - two",
		"error: " + strings.Repeat("x", 500): "error: " + strings.Repeat("x", 393),
	} {
		nix, _ := stand(t, `case "$*" in *attrNames*) echo '["bed"]' ;; *) cat >&2 <<'END'
`+said+`
END
exit 1 ;; esac`)
		_, err := nix.Makes(t.Context(), "/x")
		if !errors.Is(err, judge.ErrMachine) || err.Error() != "bed does not evaluate: "+want {
			t.Errorf("it says %v", err)
		}
	}
}

// TestGivesNoVerdictWithoutAnAnswer is a Nix with no network, and one that cannot work for now.
func TestGivesNoVerdictWithoutAnAnswer(t *testing.T) {
	t.Parallel()

	for said, want := range map[string]error{
		"Could not resolve host: github.com":                                       judge.ErrFetch,
		"cannot connect to socket at '/nix/var/nix/daemon-socket/socket': refused": judge.ErrLater,
		"cannot open connection: Couldn't connect to server":                       judge.ErrFetch,
		"unable to download 'https://x': HTTP error 503":                           judge.ErrFetch,
		"writing to file: No space left on device":                                 judge.ErrLater,
	} {
		nix, _ := stand(t, `echo "error: `+said+`" >&2; exit 1`)
		_, err := nix.Makes(t.Context(), "/x")
		if !errors.Is(err, want) || !judge.IsLater(err) || errors.Is(err, judge.ErrMachine) {
			t.Errorf("%s: %v", said, err)
		}
	}
}

// TestGivesNoVerdictOfANixThatEnds is one that was stopped, that ends by itself otherwise, or that
// is not there.
func TestGivesNoVerdictOfANixThatEnds(t *testing.T) {
	t.Parallel()

	for _, end := range []string{"kill -TERM $$", "kill -KILL $$", "exit 2"} {
		nix, _ := stand(t, end)
		_, err := nix.Makes(t.Context(), "/x")
		if !judge.IsLater(err) || !errors.Is(err, judge.ErrStopped) ||
			!strings.Contains(err.Error(), "Nix was stopped") {
			t.Errorf("%s: %v", end, err)
		}
	}
	missing := &judge.Judge{Nix: filepath.Join(t.TempDir(), "nix")}
	if _, err := missing.Makes(t.Context(), "/x"); err == nil || errors.Is(err, judge.ErrMachine) {
		t.Errorf("without Nix: %v", err)
	}
}

// TestEachAnswerOfNixHasItsTime is a folder of three machines which each take two thirds of the
// time
// of one, as on an old PC: all of it counts. One answer that never ends is refused in its own time,
// whatever Nix was asked.
func TestEachAnswerOfNixHasItsTime(t *testing.T) {
	t.Parallel()

	nix, _ := stand(
		t,
		`case "$*" in *attrNames*) echo '["a","b","c"]' ;; *) sleep 2; echo /x ;; esac`,
	)
	nix.Wait = 3 * time.Second
	if made, err := nix.Makes(t.Context(), "/x"); err != nil || len(made) != 3 {
		t.Errorf("an honest folder makes %v: %v", made, err)
	}
	nix, _ = stand(t, `case "$*" in *attrNames*) echo '["a","b"]' ;; *) exec sleep 60 ;; esac`)
	nix.Wait = time.Second
	for what, asks := range map[string]func() error{
		"a":          func() error { return failure(nix.Makes(t.Context(), "/x")) },
		"b":          func() error { return failure(nix.Enters(t.Context(), "/x", "b")) },
		"c":          func() error { return failure(nix.Builds(t.Context(), "/x", "c")) },
		"the folder": func() error { return nix.Renews(t.Context(), "/x", "monad") },
	} {
		begun := time.Now()
		err := asks()
		if want := what + " cannot be judged now: Nix did not end in 1s"; err == nil ||
			err.Error() != want || !errors.Is(err, judge.ErrStopped) ||
			time.Since(begun) > 10*time.Second {
			t.Errorf("in %s it says %v", time.Since(begun), err)
		}
	}
}

// TestKeepsTheSystemOfTheProfile is the end of the links of a switch.
func TestKeepsTheSystemOfTheProfile(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	system := filepath.Join(folder, "1-system")
	profile := filepath.Join(folder, "system")
	err := errors.Join(os.Mkdir(system, 0o700), os.Symlink("1-system", profile+"-7-link"),
		os.Symlink("system-7-link", profile))
	if err != nil {
		t.Fatal(err)
	}
	end, err := filepath.EvalSymlinks(system)
	if err != nil {
		t.Fatal(err)
	}
	if kept, keptErr := (&judge.Judge{Kept: profile}).Keeps(); keptErr != nil || kept != end {
		t.Fatalf("it keeps %s, not %s: %v", kept, end, keptErr)
	}
	if _, err = (&judge.Judge{Kept: folder + "/none"}).Keeps(); err == nil {
		t.Fatal("a machine that keeps no system says nothing")
	}
}

// stand is a judge whose Nix is a story, and the words that it got.
func stand(t *testing.T, story string) (nix *judge.Judge, said func() string) {
	t.Helper()

	log := filepath.Join(t.TempDir(), "log")
	file := trial.Stand(t, "nix", "../trial/testdata/stand", "echo \"$*\" >>"+log+"\n"+story+"\n")

	return &judge.Judge{Home: filepath.Dir(file), Nix: file}, func() string {
		words, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}

		return string(words)
	}
}

func failure[Any any](_ Any, err error) error { return err }
