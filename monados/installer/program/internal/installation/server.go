// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package installation

import "github.com/andreaaazo/monad/monados/installer/program/internal/layout"

type server struct {
	Layout   *layout.Layout `json:"layout"`
	Identity string         `json:"identity"`
	Readable string         `json:"readable"`
	Recovery string         `json:"recovery"`
	Arrays   []string       `json:"arrays"`
}
