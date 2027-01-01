// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package meet_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const opening = "opens"

var errSocket = errors.New("the door gives no socket")

// carries is a device with what its round needs.
type carries struct {
	*pc

	by     *meet.Carrier
	other  *carries
	server *carrier
}

// beside is another server of this device, before the first: it lets this one in alone.
func (one *carries) beside(first *carrier) *carrier {
	one.tb.Helper()

	where := netip.MustParseAddrPort(first.at)
	next := netip.AddrPortFrom(where.Addr().Next(), where.Port())
	other := &carrier{Device: trial.New(one.tb), at: next.String(), tb: one.tb}
	other.does = "internal-sftp -d " + other.Folder
	other.opens(one.device.Key)
	one.tb.Cleanup(other.closes)
	one.by.Way = func(context.Context, string) bool { return true }
	one.knows(map[string]*device.Device{
		"bb8": {Address: next.Addr().String(), Identity: other.Key},
	})

	return other
}

// key is the file of the key that opens what the others seal, as systemd opens it.
func (one *carries) key() *os.File {
	one.tb.Helper()

	opened, err := os.Open(one.opens())
	if err != nil {
		one.tb.Fatal(err)
	}
	one.tb.Cleanup(func() {
		if closeErr := opened.Close(); closeErr != nil {
			one.tb.Error(closeErr)
		}
	})

	return opened
}

// knew is how many files and servers its last round remembers.
func (one *carries) knew() (done, servers int) {
	one.tb.Helper()

	var last struct {
		Done    map[string]time.Time      `json:"done"`
		Servers map[string]map[string]any `json:"servers"`
	}
	content, err := os.ReadFile(filepath.Join(one.device.State, "carried.json"))
	if err == nil {
		err = json.Unmarshal(content, &last)
	}
	if err != nil {
		one.tb.Fatal(err)
	}

	return len(last.Done), len(last.Servers)
}

// knows writes the devices of the house in the folder of one.
func (one *carries) knows(files map[string]*device.Device) {
	one.tb.Helper()

	for name, file := range files {
		content, err := file.Content()
		if err != nil {
			one.tb.Fatal(err)
		}
		one.device.Write(device.Place(name), string(content))
	}
	one.signs("a server")
}

// later is a time after the last round.
func (one *carries) later(passed time.Duration) {
	one.tb.Helper()

	for _, file := range []string{
		filepath.Join(one.device.State, "carried.json"), filepath.Join(one.Run, "carried"),
	} {
		content, err := os.ReadFile(file)
		if err != nil {
			one.tb.Fatal(err)
		}
		var last map[string]any
		if err = json.Unmarshal(content, &last); err == nil {
			content, err = json.Marshal(ago(last, passed))
		}
		if err == nil {
			err = os.WriteFile(file, content, 0o600)
		}
		if err != nil {
			one.tb.Fatal(err)
		}
	}
}

// leaves is a disk with that many bytes left.
func (one *carries) leaves(bytes int64) {
	one.by.Free = func(string) (int64, error) { return bytes, nil }
}

// leavesAhead leaves on the server what this device gives, sealed for desk under a note of
// that much later.
func (one *carries) leavesAhead(ahead time.Duration) {
	one.tb.Helper()

	when := strconv.FormatInt(time.Now().Add(ahead).Unix(), 10) + " +0000"
	note := exec.CommandContext(one.tb.Context(), "git", "-c", "gpg.format=ssh",
		"-c", "user.signingKey=key::"+one.device.Key, "-c", "user.name=lap", "-c", "user.email=lap",
		"commit-tree", "-S", "-m", "packed", "-p", shared, shared+"^{tree}")
	note.Dir = one.device.Folder
	note.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_COMMITTER_DATE="+when,
		"GIT_AUTHOR_DATE="+when, "SSH_AUTH_SOCK="+one.device.Agent)
	one.device.Git("update-ref", "refs/monad/packed", strings.TrimSpace(output(one.tb, note)))
	pack := filepath.Join(one.tb.TempDir(), "pack")
	one.device.Git("bundle", "create", "--quiet", pack, "refs/monad/packed")
	content := output(one.tb, exec.CommandContext(one.tb.Context(), "age", "--encrypt",
		"--recipient", one.other.public(), pack))
	mark := digest(one.device.Key)[:32]
	one.server.Write(mark+"-"+digest(content), content)
}

// losesEach is a server that loses each file, seen after some rounds, and most of a day after it.
func (one *carries) losesEach(rounds int) {
	one.tb.Helper()

	one.server.empties()
	for range rounds {
		one.rounds()
	}
	one.later(20 * time.Hour)
}

// opens is the file of the key that opens what the others seal.
func (one *carries) opens() string { return filepath.Join(one.device.State, opening) }

// public is the half of that key which the others know.
func (one *carries) public() string {
	one.tb.Helper()

	return strings.TrimSpace(output(one.tb,
		exec.CommandContext(one.tb.Context(), "age-keygen", "-y", one.opens())))
}

func (one *carries) rounds() {
	one.tb.Helper()

	if err := one.by.Round(one.tb.Context()); err != nil {
		one.tb.Fatal(err)
	}
}

// says is what the owner reads of the servers.
func (one *carries) says() []string {
	one.tb.Helper()

	said, err := one.by.Notices(one.tb.Context())
	if err != nil {
		one.tb.Fatal(err)
	}

	texts := make([]string, 0, len(said))
	for _, silent := range said {
		texts = append(texts,
			string(silent.Kind)+", "+strings.Join(silent.Files, " ")+": "+silent.Text)
	}

	return texts
}

// saysOnly is all that the owner reads of the servers.
func (one *carries) saysOnly(when string, wanted ...string) {
	one.tb.Helper()

	if said := one.says(); !slices.Equal(said, wanted) {
		one.tb.Errorf("%s it says %q, not %q", when, said, wanted)
	}
}

// sealsFor is a file that this device makes by hand for another one: a pack as it should
// be, noise, the history without a note, or a small one that opens to 300 MiB.
func (one *carries) sealsFor(other *carries, what string) string {
	one.tb.Helper()

	const note = "refs/monad/packed"

	folder := one.tb.TempDir()
	pack, zeros := filepath.Join(folder, "pack"), filepath.Join(folder, "zeros")
	trial.Fill(one.tb, folder, map[string]string{"pack": "noise", "zeros": ""})
	switch what {
	case "pack":
		if err := one.History.Pack(one.tb.Context(), one.gives(), pack); err != nil {
			one.tb.Fatal(err)
		}
	case "folder":
		one.device.Git("update-ref", note, shared)
	case "bomb":
		if err := os.Truncate(zeros, 300*mebi); err != nil {
			one.tb.Fatal(err)
		}
		one.device.Git("update-ref", note, one.device.Git("hash-object", "-w", zeros))
	default:
	}
	if what == "folder" || what == "bomb" {
		one.device.Git("bundle", "create", "--quiet", pack, note)
		one.device.Git("update-ref", "-d", note)
	}

	return output(one.tb, exec.CommandContext(one.tb.Context(),
		"age", "--encrypt", "--recipient", other.public(), pack))
}

// shuts are those that another device put out, and that the folder still has here.
func (one *carries) shuts(names ...string) {
	one.tb.Helper()

	shuts := make(place.Shut)
	for _, name := range names {
		shuts[name] = &place.Out{
			By: map[string]string{r2d2: ""}, Key: one.keyOf(name),
		}
	}
	if err := shuts.Keep(one.device.State); err != nil {
		one.tb.Fatal(err)
	}
}

// took is this device with the last change of another one.
func (one *carries) took(other *carries, when string) {
	one.tb.Helper()

	if tip := one.has(other.part.Name); tip != other.gives() {
		one.tb.Errorf("%s it has %q of %s", when, tip, other.part.Name)
	}
}

const (
	broken = " Its disk may be failing: enter it, and read its first lines. If they say nothing, " +
		"someone may be in with the key of a device that you lost: put each of those out, with: " +
		"sudo monad-folder put-out <its name>"
	comesCut  = " does not come whole from there, since "
	neverLeft = "silent, devices/r2d2.json: This machine never left the folder on r2d2. Turn " +
		"it on. If it has another address, or another SSH key since it was installed again, " +
		"write it in devices/r2d2.json."
	letsNotIn = "silent, devices/r2d2.json: r2d2 does not let this machine in yet, so it " +
		"carries the folder for the others alone. From a machine that it lets in, update it: " +
		"\"Update a Server\" of monados/README.md says how."
	keepsNone = "silent, devices/r2d2.json: r2d2 lets this machine in and does not write its " +
		"file, so it has an older one or none. Its disk may be full: enter it, and type: " +
		"df --human-readable /persist"
	nearlyFull = "failed, : This machine does not take all that the others left on its servers: " +
		"the disk of this machine is nearly full. Once that is mended, it goes on by itself."
)

// carrier is a server: a folder behind an sshd, with a door that the others know. One that has
// most is off as soon as so many came in.
type carrier struct {
	*trial.Device

	door net.Listener
	tb   testing.TB
	at   string
	does string
	most int
}

func (server *carrier) closes() {
	server.tb.Helper()

	if err := server.door.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		server.tb.Error(err)
	}
}

func (server *carrier) empties() {
	server.tb.Helper()

	for _, name := range server.names() {
		server.Delete(name)
	}
}

func (server *carrier) files() map[string]string {
	server.tb.Helper()

	found := make(map[string]string)
	for _, name := range server.names() {
		found[name] = server.Read(name)
	}

	return found
}

// hears is the sshd that answers one that comes.
func (server *carrier) hears(comes net.Conn) error {
	server.most--
	if server.most == 0 {
		server.closes()
	}
	socket, is := comes.(*net.TCPConn)
	if !is {
		return errSocket
	}
	file, err := socket.File()
	if err != nil {
		return fmt.Errorf("the socket of the server: %w", err)
	}
	hear := exec.CommandContext(server.tb.Context(), os.Args[0])
	hear.Env = append(os.Environ(), "ROLE=server", "AGENT="+server.Agent,
		"DOES="+server.does, "STATE="+server.State)
	hear.Stdin, hear.Stdout = file, file

	return errors.Join(hear.Run(), file.Close(), comes.Close())
}

// lets is who may read a file that is there.
func (server *carrier) lets(name string, mode os.FileMode) {
	server.tb.Helper()

	if err := os.Chmod(filepath.Join(server.Folder, name), mode); err != nil {
		server.tb.Fatal(err)
	}
}

func (server *carrier) names() []string {
	server.tb.Helper()

	entries, err := os.ReadDir(server.Folder)
	if err != nil {
		server.tb.Fatal(err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

// openedBy says whether a key opens a file that is there.
func (server *carrier) openedBy(key string) bool {
	server.tb.Helper()

	return slices.ContainsFunc(server.names(), func(name string) bool {
		opens := exec.CommandContext(server.tb.Context(), "age", "--decrypt", "--identity", key,
			filepath.Join(server.Folder, name))

		return opens.Run() == nil
	})
}

// opens lets in who has one of the keys, to the folder alone. A program that starts at that
// moment may hold the door that just closed, until it runs.
func (server *carrier) opens(keys ...string) {
	server.tb.Helper()

	trial.Fill(server.tb, server.State, map[string]string{
		"known": "restrict " + strings.Join(keys, "\nrestrict ") + "\n", "own.pub": server.Key,
	})
	for tries := 0; ; tries++ {
		door, err := (&net.ListenConfig{}).Listen(server.tb.Context(), "tcp", server.at)
		if server.door = door; err == nil {
			break
		}
		if !errors.Is(err, syscall.EADDRINUSE) || tries > 100 {
			server.tb.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	go func(door net.Listener) {
		for comes, closed := door.Accept(); closed == nil; comes, closed = door.Accept() {
			go func() { log.Println("the server heard:", server.hears(comes)) }()
		}
	}(server.door)
}

// refuses is a server that lets others in, for some rounds of one.
func (server *carrier) refuses(one *carries) {
	server.tb.Helper()

	server.closes()
	server.opens(server.Key)
	for range 4 {
		one.rounds()
	}
}

// stands is a server that lets a device in and never answers, and a file that is there from then
// on. Its shell does it alone: in a build it finds no program.
func (server *carrier) stands() string {
	server.tb.Helper()

	reached := filepath.Join(server.tb.TempDir(), "reached")
	server.does = ": >'" + reached + "'; read never"

	return reached
}

// ago is a record as it was made some time before.
func ago(what map[string]any, passed time.Duration) map[string]any {
	moved := make(map[string]any, len(what))
	for name, value := range what {
		moved[name] = value
		if inner, holds := value.(map[string]any); holds {
			moved[name] = ago(inner, passed)
		}
		if text, isText := value.(string); isText {
			if when, err := time.Parse(time.RFC3339, text); err == nil && !when.IsZero() {
				moved[name] = when.Add(-passed)
			}
		}
	}

	return moved
}

func digest(content string) string {
	sum := sha256.Sum256([]byte(content))

	return hex.EncodeToString(sum[:])
}

func output(tb testing.TB, run *exec.Cmd) string {
	tb.Helper()

	said, err := run.Output()
	if err != nil {
		tb.Fatalf("%v: %v", run.Args, err)
	}

	return string(said)
}

// served is a house whose devices have a server too. Each test has it at an address of its
// own, so that none takes the door of another.
func served(t *testing.T, names ...string) (map[string]*carries, *carrier) {
	t.Helper()

	const hosts = 254

	of := sha256.Sum256([]byte(t.Name()))
	address := fmt.Sprintf("127.%d.%d.%d", 1+of[0]%hosts, of[1], 1+of[2]%hosts)
	free := listen(t, address+":0")
	there := &carrier{Device: trial.New(t), at: free.Addr().String(), tb: t}
	there.does = "internal-sftp -d " + there.Folder
	if err := free.Close(); err != nil {
		t.Fatal(err)
	}

	pcs, keys := make(map[string]*carries), make([]string, 0, len(names))
	files := map[string]*device.Device{r2d2: {Address: address, Identity: there.Key}}
	for name, one := range house(t, names...) {
		pcs[name] = &carries{pc: one, by: &meet.Carrier{
			Door: meet.Door{
				Account: person(t),
				Port:    int(netip.MustParseAddrPort(there.at).Port()),
			},
			Far:     meet.IsFar,
			Free:    func(string) (int64, error) { return 8 * mebi, nil },
			Largest: 2 * mebi,
			Meet:    one.Meet,
			Way:     func(_ context.Context, to string) bool { return to == address },
			Room:    history.Room{Largest: 2 * mebi, Memory: 256 * mebi, Time: time.Minute},
		}}
		secret := output(t, exec.CommandContext(t.Context(), "age-keygen", "-pq"))
		trial.Fill(t, one.device.State, map[string]string{opening: secret})
		pcs[name].by.Opens = pcs[name].key()
		keys = append(keys, one.device.Key)
		files[name] = &device.Device{
			Meets: places()[name].meets, Opens: pcs[name].public(), Person: person(t),
			Signs: one.device.Key,
		}
	}
	for _, one := range pcs {
		one.knows(files)
		one.other, one.server = pcs[desk], there
	}
	there.opens(keys...)
	t.Cleanup(there.closes)

	return pcs, there
}

// endsAt is a round that ends once a file is there, which it takes away: by a stop, or for want
// of time.
func endsAt(tb testing.TB, file string, why error) context.Context {
	tb.Helper()

	ends := &ending{Context: tb.Context(), done: make(chan struct{}), why: why}
	go func() {
		for tb.Context().Err() == nil {
			if os.Remove(file) == nil {
				close(ends.done)

				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()

	return ends
}

// ending is a context that ends for a reason of its own.
type ending struct {
	context.Context //nolint:containedctx // It is one.

	done chan struct{}
	why  error
}

// Done is closed at its end.
func (ends *ending) Done() <-chan struct{} { return ends.done }

// Err is why it ended.
func (ends *ending) Err() error {
	select {
	case <-ends.done:
		return ends.why
	default:
		return nil
	}
}

// serves becomes the sshd of a server, as its settings make it, with no root to change.
func serves() error {
	state := os.Getenv("STATE")
	options := []string{
		"AuthorizedKeysFile=" + filepath.Join(state, "known"),
		"ForceCommand=" + os.Getenv("DOES"),
		"HostKey=" + filepath.Join(state, "own.pub"), "HostKeyAgent=" + os.Getenv("AGENT"),
		"PasswordAuthentication=no", "PidFile=none", "StrictModes=no",
		"Subsystem=sftp internal-sftp", "UsePAM=no",
	}
	words := slices.Grow([]string{"sshd", "-i", "-e", "-f", os.DevNull}, 2*len(options))
	for _, option := range options {
		words = append(words, "-o", option)
	}
	sshd, err := exec.LookPath("sshd")
	if err != nil {
		return fmt.Errorf("sshd: %w", err)
	}

	return fmt.Errorf("sshd: %w", syscall.Exec(sshd, words, os.Environ()))
}

// fault is a round that fails, and what the owner then reads.
type fault struct {
	round func(one *carries, server *carrier, left string)
	says  string
}

// faults is each thing that fails on a machine with no room, by who is to blame.
func faults() map[string]fault {
	return map[string]fault{
		"a server that is off": {func(one *carries, server *carrier, _ string) {
			server.closes()
			one.rounds()
		}, neverLeft},
		"a server that stands still": {func(one *carries, server *carrier, _ string) {
			still := endsAt(one.tb, server.stands(), context.DeadlineExceeded)
			if err := one.by.Round(still); !errors.Is(err, context.DeadlineExceeded) {
				one.tb.Errorf("the round ends with %v", err)
			}
		}, neverLeft},
		"a server that says no": {func(one *carries, server *carrier, _ string) {
			server.refuses(one)
		}, letsNotIn},
		"a server that keeps nothing": {func(one *carries, server *carrier, _ string) {
			server.lets(".", 0o500)
			one.rounds()
		}, keepsNone},
		"a file that the server does not give": {
			func(one *carries, server *carrier, left string) {
				one.leaves(8 * mebi)
				server.lets(left, 0)
				for range 3 {
					one.rounds()
					one.later(25 * time.Hour)
				}
				one.leaves(0)
			}, "silent, devices/r2d2.json: What lap left on r2d2" + comesCut +
				time.Now().Add(-75*time.Hour).Format(time.DateOnly) + "." + broken,
		},
		"a file that the disk stops, once it is let in": {
			func(one *carries, server *carrier, left string) {
				server.refuses(one)
				server.closes()
				server.opens(one.device.Key)
				server.lets(left, 0)
				one.rounds()
			}, nearlyFull,
		},
	}
}
