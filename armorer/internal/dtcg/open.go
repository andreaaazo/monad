// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here is already an *Error.
package dtcg

import "io/fs"

func (reader *documentReader) open(files fs.FS) (*Document, error) {
	document := &Document{name: reader.faults.file}

	for _, named := range reader.order {
		if named.set != "" {
			opened, err := reader.openAll(files, reader.members.Sets[named.set].Sources)
			if err != nil {
				return nil, err
			}

			document.sets = append(document.sets, opened...)

			continue
		}

		opened, err := reader.openModifier(files, named.modifier)
		if err != nil {
			return nil, err
		}

		document.modifiers = append(document.modifiers, opened)
	}

	err := checkDeclaredOnce(document.sets)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (reader *documentReader) openAll(
	files fs.FS,
	sources []sourceMembers,
) ([]*tokenFile, error) {
	opened := make([]*tokenFile, 0, len(sources))

	for _, source := range sources {
		named, _, _ := parseReference(*source.Ref)

		file, err := openTokenFile(files, reader.locate(named.file))
		if err != nil {
			return nil, err
		}

		opened = append(opened, file)
	}

	return opened, nil
}

func (reader *documentReader) openModifier(files fs.FS, name string) (modifier, error) {
	declared := reader.members.Modifiers[name]
	opened := modifier{name: name, contexts: make(map[string][]*tokenFile)}

	if declared.Default != nil {
		opened.fallback = *declared.Default
	}

	for _, context := range sortedKeys(declared.Contexts) {
		sources, err := reader.openAll(files, declared.Contexts[context])
		if err != nil {
			return modifier{}, err
		}

		opened.contexts[context] = sources
	}

	return opened, nil
}

func checkDeclaredOnce(files []*tokenFile) error {
	declared := make(map[string]struct{})

	for _, file := range files {
		for _, path := range sortedKeys(file.tokens) {
			if _, found := declared[path]; found {
				return &Error{
					Kind:   Unsupported,
					File:   file.name,
					Path:   path,
					Detail: "token of two set files",
				}
			}

			declared[path] = struct{}{}
		}
	}

	return nil
}

func openTokenFile(files fs.FS, name string) (*tokenFile, error) {
	content, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, &Error{Kind: Read, File: name, Err: err}
	}

	return readTokenFile(name, content)
}
