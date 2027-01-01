// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main takes the folder of an owner's machines and people back from a stick.
//
//nolint:maintidx // The usage is its longest part.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/restore"
)

const (
	exitData  = 65
	exitUsage = 64
	most      = 2
	usage     = `Usage: restore [-h | --help] STICK [DEVICE]

Take the folder of your machines back from the USB stick of its copies, into the
current folder. STICK is the folder where the stick is mounted, or one copy on it.

It asks the passphrase of the stick once, and takes the newest copy that a device
of yours signed: one that was in the folder when the stick was made, or that such
a device let in since. It says the day and the device of its last change. Whoever
had the stick may have left an older copy, but none of their own. What the folder
already holds stays as it is.

It looks for a newer one on the servers that the copy names, which carry the folder
sealed: an SSH key of yours, in the agent, enters them. One that does not answer
only adds a line. When two copies changed apart it takes none, and names them:
DEVICE is then the one that changed last the copy that you want.

Exit status: 0 when the folder is back, 64 when the words are wrong, 65 when no
copy is taken: the lines say why, and what to do.
`
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("restore: ")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout)

	stop()
	os.Exit(code)
}

func run(ctx context.Context, words []string, out io.Writer) int {
	if len(words) == 1 && (words[0] == "-h" || words[0] == "--help") {
		return tells(out, usage)
	}
	if len(words) == 0 || len(words) > most || strings.HasPrefix(words[0], "-") {
		log.Printf("the folder of one stick is needed\n\n%s", usage)

		return exitUsage
	}
	given := &restore.Settings{
		Age: "age", Agent: "SSH_AUTH_SOCK", Folder: ".", From: words[0], Git: "git",
		Keygen: "ssh-keygen", Of: strings.Join(words[1:], ""),
	}
	if err := json.Unmarshal([]byte(os.Getenv("MONAD_FOLDER_DOOR")), &given.Door); err != nil {
		log.Printf("how the servers are entered does not read: %v", err)

		return 1
	}
	said, err := restore.Take(ctx, given)
	if err != nil {
		log.Print(err)

		return exitData
	}

	return tells(out, strings.Join(said, "\n")+"\n")
}

func tells(out io.Writer, said string) int {
	if _, err := fmt.Fprint(out, said); err != nil {
		log.Print(err)

		return 1
	}

	return 0
}
