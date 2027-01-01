// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the program of the disks of a server.
//
//nolint:maintidx // The command line stays linear and explicit.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/turn"
)

const (
	exitConfig   = 78
	exitNoRoot   = 77
	exitNotWhole = 1
	exitRefused  = 65
	exitSoftware = 70
	exitStale    = 3
	exitUsage    = 64
	exitWhole    = 0

	boots     = "run/booted-system/sw/bin/monad-boot"
	broke     = "%s: %w"
	checkName = "check-array"
	endName   = "end-check"
	closeName = "close-disk"
	joined    = " is in its sets. monad-disks status shows what is still being copied.\n"
	joinName  = "join"
	joinWords = 2
	keepName  = "keep"
	keeping   = " is kept: md copies it onto what was set aside, and monad-disks status says how " +
		"far it is.\nIf that was the system, run nh os switch --continue-on-activation-failure " +
		"once it says whole: until then an erased disk may not start this server.\nIf you made a " +
		"new key stick, or closed the older ones, after the disks parted, run monad-disks stick " +
		"again: the disk kept may not know it, and the older ones may open it.\n"
	lookName    = "look"
	missingName = "missing-from"
	openName    = "open-disk"
	prefix      = "monad-disks: "
	noSpace     = "No space left on device"
	onTrial     = "an update is not over: the server may start another version, in the middle " +
		"of the copy or after it. Type the command that monad-boot names above, and this one " +
		"again once nothing is left"
	tooOld = "the version that started the server cannot say whether the one that runs stays. " +
		"Restart the server, then type this command again"
	readName     = "read-disks"
	recordName   = "record-scrub"
	replaced     = " took the place of the disk it replaces.\n"
	replaceName  = "replace"
	replaceWords = 3
	resumeName   = "resume-replace"
	returnName   = "return-disks"
	root         = "/"
	scrubbing    = "scrub is in progress"
	stickName    = "stick"
	tryName      = "try-stick"
	sticking     = " opens the system of this server: leave it in the server.\nRestart once near " +
		"its screen: if it asks for the recovery passphrase, type it, then run this again with " +
		"another stick.\n"
	writeName = "write-disk"
	writing   = "--write"
	unshare   = "unshare"
	unread    = "A btrfs skips what it cannot read: keep the old disk until monad-disks " +
		"status exits 0.\n"
	older = "A monadOS from before %s was declared starts without it: an older one of the " +
		"start menu, or one that nh writes once you type monad-boot without. The data of its " +
		"sets may stay unmounted, as its monad-disks status says: they are still there. To go " +
		"back, when nh brought the older one, run nh os test on the commit that declares the " +
		"disk, then nh os switch over a new connection from another machine; then sudo " +
		"systemctl reboot, and choose nothing in the menu. The disk enters its sets again by " +
		"itself, which can take hours; if status still names it, see monad-disks --help.\n"

	usage = `Usage: monad-disks status
       monad-disks join <disk>
       monad-disks replace <old> <new>
       monad-disks look [--write] <disk>
       monad-disks keep <disk>
       monad-disks stick <USB stick>
       monad-disks check-array <array>
       monad-disks end-check <array>
       monad-disks record-scrub <mount point> <exit status>
       monad-disks return-disks
       monad-disks resume-replace
       monad-disks read-disks
       monad-disks open-disk <MiB> <disk>
       monad-disks write-disk <MiB> <disk>
       monad-disks close-disk
       monad-disks try-stick
       monad-disks lets-update
       monad-disks missing-from <version> <known version>...

status says whether each set of the disks of this server is whole: the system, with the start
partition of each disk mounted, the fast data and the large data; and whether the key stick is
there, and opened the system when it was last tried. Under a set that is not, it names each disk
and what is wrong with it; first, when disks ran one without the other or a set is closed, any
warning, what became of the files and what to do. For the system it then says which disks this
start took, why, and when each was last written. It needs no privilege. What a disk missed while
its btrfs was mounted without it shows only once a read or a scrub meets it. Whether a start
partition holds the last version, it does not say: systemctl --failed names the
monad-boot-align-<n> that could not write it. A scrub that it asks for takes hours on a large
disk, and what follows it in the same command is lost with the session: type the command again.

Disks of a set that ran one without the other may each hold files that the others lack. The
server goes on with those that status calls in use, and writes nothing on one set aside. look
shows its files. The last line of the menu starts from it instead, for that start alone. Copy out
of the server what only one of them holds, then choose with keep. Take a disk out only when
status says so, as another set may use it, and run replace for the new one.

After a restart, a btrfs that misses a disk stays closed. Never mount it by hand with the option
degraded, on one disk and then on the other: once they are together, files of both are lost.

Under each set it says when the monthly scrub of its btrfs last read every block, and, on
md, when the monthly check last read both copies of each. Where they differed, a bad copy was
written again from the good one. Two good copies stay as they are, as in free space. A disk that
gave a program a block that did not read, or either of them one that was not as it was written, is
named beside the set, whole all the same, until a full check meets no more. One that the check
alone could not read at all is only counted there.

keep takes a disk in use, and erases for good what is set aside of the sets where it works, the
system or the fast data: md copies the disks in use over it. What else is on that disk stays. To
keep the disk set aside instead, start from it in the menu, and run keep there. It needs root and
a terminal.

First it reads all that the disks in use hold, unless two of them hold it whole, which can take
hours: until it ends, nothing is erased. Stopped, it goes on from there when run again before a
restart. When a file does not read, it erases nothing: the journal names the file, and look may
show it whole on the disk set aside. What reads can still hold old files: compare the two with
look before you choose. Then keep shows what status says, names what it erases, and does nothing
until erase is typed. Before it erases, the disks kept take the next starts too. Fast data that
stayed closed open by themselves after it. When it stops halfway, it says how to go on.

join formats a blank disk, declared at the end of the list and deployed before, and adds
it to its sets, which stay in use. It refuses a disk that does not read, which may hold
data, and says what to do. It needs root. It writes whole each partition that md mirrors,
and shows no progress; then md copies the data by itself. When it stops halfway, run it
again.

For a disk of a btrfs, which must be mounted, join asks the recovery passphrase, and ends
once the data are spread on the disk too, which can take hours and stops with the
session. Each run spreads them from the start, and status does not see data that are not
spread. A btrfs with no room stops it after the disk is in: free some space there, then
run it again.

replace gives a blank disk the place of a dead one, or of one set aside, taken out of the server
before: declare <new> in the place of <old> and deploy, which waits for the ESP of <new> and fails
on that alone, then run it. It needs root, and asks and formats as join does. The data stay in
use, and those that a reboot left unmounted come back. The copy can take hours, and stops with the
session: run it again, and it goes on. So does the next start of the server, by itself, once <new>
is formatted: status says so, and when it cannot. Cut before, it formats <new> again once you run
it. At its end it reads the sets as status does. A btrfs with no room for the copy stops it. One
with no room for two copies of all it holds keeps the new disk and gives the data back, but ends
in error. Both say how to make room. Change a dead battery of the board before a disk: from then
on, a start tells by the time of their last write which disks ran together.

Both start from a deploy that fails, on the start partition of a disk still blank: type nh
os test, then, over a new connection from another machine, nh os switch, then restart, and
confirm the version as it says. Until then the server goes back alone to the one before: join,
replace and keep refuse, and name the command that is missing.

stick makes a new key stick, when the one that lets the server start alone is broken or lost.
Name it as /dev/disk/by-id/usb-*. It asks the recovery passphrase, shows what the stick holds,
and erases it once erase is typed. It writes a new key there, reads it back, then lets it open
the system. A stick that opens the system already is left as it is. The server stays in use, and
nothing is declared or deployed. It needs root and a terminal, and any other key stick of this
server pulled out.

Then it says how many older keys still open the system, and closes them once close is typed: no
older stick, nor a copy of one, opens a disk in use after it, and nothing brings one back. The
recovery passphrase always stays. With any other answer, or when the terminal closes, the older
keys stay: run it again with the new stick, which closes them. Do so also when the power goes
halfway. A disk that is out keeps the keys that it had.

An update, a join, a replace, a keep and a stick run one at a time: the second stops at once,
and names the first. One that ended, however it ended, holds back nothing. Only a monadOS from
before this check starts all the same: do not switch to one, nor roll back, until the copy ends.

look opens a shell in which a disk that is out of its arrays shows what it holds, as on the day
it went out, in old/system and old/fast; and the fast data, in fast, while they stay closed. Each
is read only, and no disk changes: what an opening changes stays in memory, in at most half of
what is free. One that does not open is named, and the others are shown. Copy a file out of
there with cp --archive. No other session sees them, and they close with the shell, however it
ends. It needs root, and the recovery passphrase when the stick is not there or a disk that is
out does not know it. It stops read-disks, and says how to go on.

look --write does it to put a file back in the fast data while they stay closed: in place of fast,
it shows a copy of them, in copy, to write in. The data themselves stay as they are. On exit it
lists each file added, changed and removed in the copy, and asks. keep makes the copy the data, in
one step that nothing undoes; drop removes it. With any other answer, or none, as when the terminal
closes or the power goes, the copy waits: status says so, no disk comes back, and look --write goes
on with it. What the copy takes is room of the fast data: on a full disk a keep can be refused, and
the data are then as before. It refuses data with a btrfs subvolume inside, which a copy leaves out.

While a copy waits, join, replace and the command keep stop too. When a dead disk keeps the array of
the fast data stopped, no answer can be given: look --write then says how to go on without one, and
what that loses. Changes that stay in the data are in the subvolume look-fast. To reach it, once the
data are in use: sudo mount --mkdir --options subvolid=5,nosuid,nodev /dev/mapper/fast /mnt shows it
in /mnt/look-fast. When a cut came right after a keep, the copy is the data already, and look-fast
holds them as they were before. Copy out what you need, then free its room: sudo btrfs subvolume
delete /mnt/look-fast, and sudo umount /mnt.

join and replace end by mounting the start partition of the new disk. When it does not mount,
they fail, and say how to finish. The server starts from that disk alone once its start is
written there, which waits for md to copy the system.

After both, a monadOS from before the disk was declared starts without it: the data of its sets may
stay unmounted, and lose nothing. The start menu still offers it, and nh refuses to write it. Once
the newer one starts again, the disk comes back by itself, and a spare that took its place gives it
back once the disk is copied. When it stays out, as it can when another disk entered its set
meanwhile, the journal of monad-disks-return says why: leave it as it is, take it out, and replace
it with a new one.

check-array, end-check, record-scrub, try-stick, return-disks, resume-replace and read-disks are
for the units of the monthly check, scrub and try of the key stick, and of each start, which a
person starts instead, by the name that status gives; open-disk, write-disk and close-disk are for
the unit of look. return-disks adds again each disk that the start left out, once a disk in use
shows that it holds nothing of its own, unless it is a spare on which a copy may have been cut. Any
other disk that is out stays as it is, and it says why. One that is not open waits for a start of
the server: it says what to do first. resume-replace goes on with a replace that was cut. It never
formats nor asks, and while something refuses the replace it waits, and tries again by itself.

A disk that had a place, whose return copies the disk in use over it, waits for read-disks when
no two disks in use are whole: it reads each block that the system holds, then those of the fast
data, 16 GiB at a time, and goes on from there after a restart: status says how much is left. With
one that does not read, the disk stays out, as it may be the only one that still has it: status
says what to do.

The fast data stay closed until each place of their array has a disk. read-disks opens them for
itself alone and writes nothing on them: what their opening changes goes to 1 GiB of the disk of
the system, under a key that only the memory holds. At its end it opens them, and starts what
waited for them.

lets-update and missing-from are for the update of a server. lets-update is refused while a
join, a replace, a keep or a stick runs. missing-from prints each disk that a set of a known
version holds now, and that <version>, the store path of a system, does not declare.

Exit status: 0 when every set is whole and was read in the last 35 days, the disk is in its
sets, the stick opens the system, or the shell of look ended; 1 when a set is not whole, or the
stick is gone or does not open; 3 when every set is whole, and a scrub, a check or a try of the
stick is missing, cut or old; 64 for wrong arguments; 65 when the disk, the stick, the set or
the update is refused; 70 when the kernel cannot be read or a step fails; 77 without root; 78
when this machine declares no server disks.
`
)

// deaf goes on when its terminal is gone: else a step that did its work would count as failed for
// what it said.
type deaf struct{ io.Writer }

func (lost deaf) Write(text []byte) (int, error) {
	//nolint:dogsled,errcheck // Only what the step says is lost.
	_, _ = lost.Writer.Write(text)

	return len(text), nil
}

func main() {
	if failure := secludes(os.Args[1:]); failure != nil {
		log.New(os.Stderr, prefix, 0).Print(failure)
		os.Exit(exitSoftware)
	}
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGHUP, syscall.SIGTERM,
	)
	text, code := run(ctx, os.Args[1:], thisServer(), os.Geteuid())
	stop()
	output := os.Stdout
	if code > exitStale {
		output = os.Stderr
	}
	if _, writeErr := output.WriteString(text); text != "" && writeErr != nil {
		code = exitSoftware
	}
	os.Exit(code)
}

func ask(terminal io.Reader, output io.Writer) sets.Asker {
	return func(ctx context.Context, words ...string) (string, error) {
		return execute(ctx, terminal, output, words)
	}
}

func change(ctx context.Context, host *sets.Host, words []string) (text string, code int) {
	layout, layoutErr := sets.Declared(host.Files)
	if layoutErr != nil {
		return prefix + layoutErr.Error() + "\n", exitConfig
	}
	device, work := words[len(words)-1], openName
	if slices.Contains(words, writing) {
		work = writeName
	}
	enter := map[string]func() error{
		checkName: func() error { return host.CheckArray(ctx, layout, device) },
		endName:   func() error { return host.EndCheck(ctx, layout, device) },
		closeName: func() error { return host.CloseDisk(ctx) },
		joinName: func() error {
			return enters(ctx, host, func() error { return host.Join(ctx, layout, device) })
		},
		keepName: func() error {
			return enters(ctx, host, func() error { return host.KeepDisk(ctx, layout, device) })
		},
		lookName:   func() error { return host.Look(ctx, layout, device, work) },
		openName:   func() error { return host.OpenDisk(ctx, layout, device, words[1]) },
		readName:   func() error { return host.ReadDisks(ctx, layout) },
		recordName: func() error { return host.RecordScrub(ctx, layout, words[1], device) },
		replaceName: func() error {
			return enters(ctx, host, func() error {
				return host.Replace(ctx, layout, words[1], device)
			})
		},
		resumeName: func() error { return takesUp(ctx, host, layout) },
		returnName: func() error { return host.ReturnDisks(ctx, layout) },
		stickName: func() error {
			return alone(host, func() error { return host.MakeStick(ctx, layout, device) })
		},
		tryName:   func() error { return host.TryStick(ctx, layout) },
		writeName: func() error { return host.WriteDisk(ctx, layout, device, words[1]) },
	}[words[0]]
	changeErr, warned := enter(), ""
	if refusal := sets.RefusalError(""); errors.As(changeErr, &refusal) {
		return prefix + changeErr.Error() + "\n", exitRefused
	}
	if slices.Contains([]string{joinName, replaceName}, words[0]) {
		warned = inside(host, layout, device)
	}
	if changeErr != nil && (words[0] != replaceName || !errors.Is(changeErr, sets.ErrOneCopy)) {
		return prefix + changeErr.Error() + "\n" + warned, exitSoftware
	}
	if words[0] != replaceName {
		return map[string]string{
			joinName: device + joined + warned, keepName: device + keeping,
			stickName: device + sticking,
		}[words[0]], exitWhole
	}
	text, code = status(host, sets.Read)
	text += unread + warned
	if changeErr != nil {
		return prefix + changeErr.Error() + "\n" + text, exitSoftware
	}

	return device + replaced + text, code
}

func claim(device string) error {
	//nolint:gosec // The layout names the disk.
	held, claimErr := os.OpenFile(device, os.O_RDONLY|syscall.O_EXCL, 0)
	if claimErr == nil {
		claimErr = held.Close()
	}
	if claimErr != nil {
		return fmt.Errorf("claim the disk: %w", claimErr)
	}

	return nil
}

func command(output io.Writer) sets.Runner {
	return func(ctx context.Context, given string, words ...string) (string, error) {
		said := &strings.Builder{}
		printed, runErr := execute(
			ctx, strings.NewReader(given), io.MultiWriter(deaf{output}, said), words,
		)
		for text, reason := range map[string]error{
			noSpace: syscall.ENOSPC, scrubbing: syscall.EINPROGRESS,
		} {
			if runErr != nil && strings.Contains(said.String(), text) {
				runErr = fmt.Errorf("%w: %w", runErr, reason)
			}
		}

		return printed, runErr
	}
}

func execute(
	ctx context.Context, input io.Reader, output io.Writer, words []string,
) (string, error) {
	program := prepare(ctx, input, output, words)
	printed, runErr := program.Output()
	if runErr != nil {
		return "", fmt.Errorf(broke, strings.Join(words, " "), runErr)
	}

	return string(printed), nil
}

func fits(words []string) bool {
	takes := map[string]int{
		checkName: joinWords, endName: joinWords, closeName: 1, joinName: joinWords,
		keepName: joinWords,
		lookName: joinWords,
		openName: replaceWords, readName: 1, recordName: replaceWords, replaceName: replaceWords,
		resumeName: 1, returnName: 1, stickName: joinWords, tryName: 1, updateName: 1,
		writeName: replaceWords,
	}
	if len(words) == replaceWords && words[0] == lookName && words[1] == writing {
		return true
	}

	return len(words) > 0 && takes[words[0]] == len(words)
}

func hand(input io.Reader, shown, output io.Writer) sets.Hander {
	return func(ctx context.Context, words ...string) error {
		program := prepare(ctx, input, output, words)
		program.Stdout = shown
		if runErr := program.Run(); runErr != nil {
			return fmt.Errorf(broke, strings.Join(words, " "), runErr)
		}

		return nil
	}
}

// prepare takes a step that nothing may cut out of the group of the terminal, whose Ctrl+C reaches
// the whole group.
func prepare(
	ctx context.Context, input io.Reader, output io.Writer, words []string,
) *exec.Cmd {
	log.New(output, prefix, 0).Print(strings.Join(words, " "))
	//nolint:gosec // The layout gives the words, and no shell reads them.
	program := exec.CommandContext(ctx, words[0], words[1:]...)
	program.Cancel = func() error { return program.Process.Signal(syscall.SIGTERM) }
	program.Stdin, program.Stderr = input, output
	program.SysProcAttr = &syscall.SysProcAttr{Setpgid: ctx.Done() == nil}

	return program
}

func inside(host *sets.Host, layout *sets.Layout, device string) string {
	if !host.Holds(layout, device) {
		return ""
	}

	return fmt.Sprintf(older, device)
}

func missing(host *sets.Host, version string, known []string) (text string, code int) {
	disks, readErr := host.Missing(version, known...)
	if readErr != nil {
		return prefix + readErr.Error() + "\n", exitSoftware
	}

	return strings.Join(append(disks, ""), "\n"), exitWhole
}

// quiet says what a command said once it failed, unless its status is one of the answers.
func quiet(output io.Writer, answers ...int) sets.Runner {
	return func(ctx context.Context, given string, words ...string) (string, error) {
		said := &strings.Builder{}
		printed, runErr := command(said)(ctx, given, words...)
		ended := &exec.ExitError{}
		isAnswer := errors.As(runErr, &ended) && slices.Contains(answers, ended.ExitCode())
		if runErr != nil && !isAnswer {
			_, sayErr := io.WriteString(output, said.String())
			runErr = errors.Join(runErr, sayErr)
		}

		return printed, runErr
	}
}

func run(ctx context.Context, words []string, host *sets.Host, user int) (text string, code int) {
	switch {
	case slices.Equal(words, []string{"--help"}):
		return usage, exitWhole
	case slices.Equal(words, []string{"status"}):
		return status(host, sets.ReadAll)
	case len(words) >= replaceWords && words[0] == missingName:
		return missing(host, words[1], words[2:])
	case !fits(words):
		return usage, exitUsage
	case user != 0:
		return prefix + words[0] + " needs root: run it through sudo\n", exitNoRoot
	case words[0] == updateName:
		return update(host)
	default:
		return change(ctx, host, words)
	}
}

func stays(ctx context.Context, host *sets.Host) error {
	if _, findErr := fs.Stat(host.Files, boots); errors.Is(findErr, fs.ErrNotExist) {
		return nil
	}
	_, trialErr := host.Read(ctx, "", "/"+boots, "stays")
	why, exit := sets.RefusalError(""), &exec.ExitError{}
	if errors.As(trialErr, &exit) {
		why = map[int]sets.RefusalError{exitRefused: onTrial, exitUsage: tooOld}[exit.ExitCode()]
	}
	if why != "" {
		return fmt.Errorf("no disk can enter now: %w", why)
	}
	if trialErr != nil {
		return fmt.Errorf("find whether the version that runs stays: %w", trialErr)
	}

	return nil
}

// secludes starts keep again in a mount namespace of its own: no service sees the closed data that
// it reads, and the kernel lets go of them however it ends.
func secludes(words []string) error {
	if len(words) != joinWords || words[0] != keepName || os.Geteuid() != 0 {
		return nil
	}
	own, ownErr := os.Readlink("/proc/self/ns/mnt")
	shared, sharedErr := os.Readlink("/proc/1/ns/mnt")
	self, selfErr := os.Executable()
	program, pathErr := exec.LookPath(unshare)
	failure := errors.Join(ownErr, sharedErr, selfErr, pathErr)
	if failure != nil || own != shared {
		return failure
	}

	again := append([]string{unshare, "--mount", "--propagation", "slave", self}, words...)

	//nolint:gosec,wrapcheck // It is this program again, with the same words.
	return syscall.Exec(program, again, os.Environ())
}

func status(
	host *sets.Host, read func(fs.FS, sets.Namer, *sets.Layout, time.Time) ([]sets.Set, error),
) (text string, code int) {
	layout, layoutErr := sets.Declared(host.Files)
	if layoutErr != nil {
		return prefix + layoutErr.Error() + "\n", exitConfig
	}
	found, readErr := read(host.Files, host.Namer, layout, host.Now())
	if readErr != nil {
		return prefix + readErr.Error() + "\n", exitSoftware
	}

	lines := make([]string, 0, len(found))
	for _, set := range found {
		verdict := set.Name + ": whole" + set.Remark
		if len(set.Faults) > 0 {
			code, verdict = exitNotWhole, set.Name+": not whole"
		} else if code == exitWhole && !set.Fresh {
			code = exitStale
		}
		said := slices.Concat([]string{verdict}, set.Faults, set.Reads)
		lines = append(lines, strings.Join(said, "\n  ")+"\n")
	}

	return strings.Join(lines, ""), code
}

func thisServer() *sets.Host {
	return &sets.Host{
		Files:   os.DirFS(root),
		Namer:   sets.NameDevice,
		Claim:   claim,
		Compare: sets.Compare,
		Empty:   func() error { return sets.Empty(os.Stdin) },
		Hide:    sets.Hide,
		Ask:     ask(os.Stdin, os.Stderr),
		Hand:    hand(os.Stdin, os.Stdout, os.Stderr),
		Now:     time.Now,
		Probe:   quiet(os.Stderr, sets.WrongKey),
		Read:    quiet(os.Stderr),
		Run:     command(os.Stderr),
		Scrub:   sets.ScrubPart,
		Self:    os.Executable,
		Say:     log.New(os.Stderr, prefix, 0).Print,
		Disks:   func() (string, error) { return turn.Disks(root) },
		Take:    func() (func() error, string, error) { return turn.Take(root) },
	}
}
