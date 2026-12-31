// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each check stays explicit; Look names the step that failed.
package remote

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	hashName   = "SHA256:"
	keyKind    = "ssh-ed25519"
	folderMode = 0o700
	knownMode  = 0o600
	lastOnes   = 12
)

const askIdentity = `Open the console of the machine on the page of the provider, and find its SSH
identity: a line with SHA256: and (ED25519), printed at its first start. If it is gone, start
the rescue system on that page, log in on its console, by the password that the page or the
console shows, or choose the shell of its menu, and run there:
  ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub
Never read it from anywhere else: who sits between you and the machine would show you their
own. Paste it, or type its last 12 characters: `

var (
	errNoKey    = errors.New("no SSH identity of the kind ed25519 answers there")
	errTooShort = errors.New("paste the whole SHA256: line, or type its last 12 characters")
	errStranger = errors.New("what answers there is not the machine of that console, or a letter " +
		"is wrong: nothing was sent to it. Read the console again, and if the letters are right, " +
		"do not use this machine")
	errUnreadKey = errors.New("its SSH identity is not a key")
)

// identity is the public key by which a machine proves who it is.
type identity struct {
	key string
}

// scan asks the machine for its identity, which nothing proves yet.
func scan(ctx context.Context, programs Programs, address string) (identity, error) {
	printed, scanErr := programs.Read(ctx, "", scanner, "-T", "10", "-t", algorithm, address)
	if scanErr != nil {
		return identity{}, scanErr
	}
	for line := range strings.Lines(string(printed)) {
		_, public, _ := strings.Cut(line, " ")
		if found, isKey := parseKey(public); isKey {
			return found, nil
		}
	}

	return identity{}, errNoKey
}

// parseKey reads the kind and the key of a public key.
func parseKey(public string) (identity, bool) {
	fields := strings.Fields(public)
	if len(fields) < 2 || fields[0] != keyKind {
		return identity{}, false
	}

	return identity{key: fields[1]}, true
}

// keep writes the identity where ssh looks for it, alone.
func (known identity) keep(folder, name, address string) (string, error) {
	if folderErr := os.MkdirAll(folder, folderMode); folderErr != nil {
		return "", folderErr
	}
	file := filepath.Join(folder, name)
	//nolint:gosec // The address was parsed, and the names are constants.
	writeErr := os.WriteFile(file, []byte(known.line(address)), knownMode)
	if writeErr != nil {
		return "", writeErr
	}

	return file, nil
}

// typed takes from what the person pasted the part to compare: the word with SHA256:, or the
// only word.
func typed(answer string) (string, error) {
	fields := strings.Fields(answer)
	for _, field := range fields {
		if strings.HasPrefix(field, hashName) {
			return field, nil
		}
	}
	if len(fields) != 1 || len(fields[0]) != lastOnes {
		return "", errTooShort
	}

	return fields[0], nil
}

func (known identity) line(address string) string {
	return address + " " + keyKind + " " + known.key + "\n"
}

// matches says whether this is what the person typed, whole or by its end.
func (known identity) matches(answer string) (bool, error) {
	blob, decodeErr := base64.StdEncoding.DecodeString(known.key)
	if decodeErr != nil {
		return false, fmt.Errorf("%w: %w", errUnreadKey, decodeErr)
	}
	sum := sha256.Sum256(blob)
	whole := hashName + base64.RawStdEncoding.EncodeToString(sum[:])
	if strings.HasPrefix(answer, hashName) {
		return answer == whole, nil
	}

	return len(answer) == lastOnes && strings.HasSuffix(whole, answer), nil
}
