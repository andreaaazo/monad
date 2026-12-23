// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package firmwaretest makes the variables of a firmware for the tests.
//
//nolint:maintidx // Each list is made by one explicit function.
package firmwaretest

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"math/big"
	"testing"
	"testing/fstest"
)

const (
	headerSize = 28
	ownerSize  = 16
	serial     = 1
)

const (
	folder       = "sys/firmware/efi/efivars/"
	certificates = "\xa1\x59\xc0\xa5\xe4\x94\xa7\x4a\x87\xb5\xab\x15\x5c\x2b\xf0\x72"
	hashes       = "\x26\x16\xc4\xc1\x4c\x50\x92\x40\xac\xa9\x41\xf9\x36\x93\x43\x28"
	attributes   = "\x27\x00\x00\x00"
	hash         = "0123456789abcdef0123456789abcdef"
)

// Maker owns the entries a PC is shipped with, and Custom the ones that sbctl adds from a
// file.
const (
	Maker  = "\xbd\x9a\xfa\x77\x59\x03\x32\x4d\xbd\x60\x28\xf4\xe7\x8f\x78\x4b"
	Custom = "\x75\x97\xa6\x88\xd7\x5a\xd9\x45\x9f\x34\xce\xc4\x3e\x1f\x19\x89"
)

// Variables is a firmware that has these variables, by the names they have in Linux.
type Variables map[string]string

// Certificate returns a certificate with this name.
func Certificate(t *testing.T, name string) string {
	t.Helper()

	public, private, keyErr := ed25519.GenerateKey(rand.Reader)
	if keyErr != nil {
		t.Fatal(keyErr)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name},
	}
	authority := &x509.Certificate{Subject: pkix.Name{CommonName: "The authority of " + name}}
	made, makeErr := x509.CreateCertificate(rand.Reader, template, authority, public, private)
	if makeErr != nil {
		t.Fatal(makeErr)
	}

	return string(made)
}

// Hashes returns the list of one hash, as dbx holds it.
func Hashes() string {
	return listOf(hashes, Maker, hash)
}

// Kind returns the list of one entry of any kind.
func Kind(kind, content string) string {
	return listOf(kind, Maker, content)
}

// List returns the list of one certificate.
func List(owner, certificate string) string {
	return listOf(certificates, owner, certificate)
}

// Shipped returns the variables of a PC as its maker ships it, once its PK is deleted.
func Shipped(t *testing.T) Variables {
	t.Helper()

	return Variables{
		"KEK-8be4df61-93ca-11d2-aa0d-00e098032b8c": List(Maker, Certificate(t, "The maker")) +
			List(Maker, Certificate(t, "Microsoft Corporation KEK CA 2011")),
		"SetupMode-8be4df61-93ca-11d2-aa0d-00e098032b8c": "\x01",
		"db-d719b2cb-3d3a-4596-a3bc-dad00e67656f": List(
			Maker, Certificate(t, "Microsoft Windows Production PCA 2011"),
		),
		"dbx-d719b2cb-3d3a-4596-a3bc-dad00e67656f": Hashes(),
	}
}

// Write puts the variables in the files of a machine.
func (variables Variables) Write(system fstest.MapFS) {
	for name, content := range variables {
		system[folder+name] = &fstest.MapFile{Data: []byte(attributes + content)}
	}
}

func listOf(kind, owner, content string) string {
	header := []byte(kind)
	//nolint:gosec // G115: the entries of the tests are short.
	for _, size := range []uint32{
		uint32(headerSize + ownerSize + len(content)), 0, uint32(ownerSize + len(content)),
	} {
		header = binary.LittleEndian.AppendUint32(header, size)
	}

	return string(header) + owner + content
}
