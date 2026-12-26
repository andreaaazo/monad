<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Flags of the solutions

Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.

Measured on the prototypes of commit `e03b7f79` and the cases of `929ee4d3`, by `../source/`.

| Solution | Page | Theme | Mode | Flag | Basis | Where | Value |
| --- | --- | --- | --- | --- | --- | --- | --- |
| a | article | dark | normal@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| a | article | dark | normal@1 | target-under44 | adr | 1440x900 | 22: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| a | article | dark | normal@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| a | article | dark | normal@1 | target-under44 | adr | 390x844 | 25: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| a | article | light | normal@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| a | article | light | normal@1 | target-under44 | adr | 1440x900 | 22: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| a | article | light | normal@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| a | article | light | normal@1 | target-under44 | adr | 390x844 | 25: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| a | article | light | text200@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| a | article | light | text200@1 | target-under44 | adr | 1440x900 | 2: Note 1, Note 2 |
| a | article | light | text200@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| a | article | light | text200@1 | target-under44 | adr | 390x844 | 2: Note 1, Note 2 |
| a | benchmark | dark | normal@1 | target-under44 | adr | 1440x900 | 2: monadOS, Measure |
| a | benchmark | dark | normal@1 | target-under44 | adr | 390x844 | 2: monadOS, Measure |
| a | benchmark | dark | normal@1 | cut | measure | list | 3 |
| a | benchmark | light | normal@1 | target-under44 | adr | 1440x900 | 2: monadOS, Measure |
| a | benchmark | light | normal@1 | target-under44 | adr | 390x844 | 2: monadOS, Measure |
| a | benchmark | light | normal@1 | cut | measure | list | 3 |
| a | benchmark | light | text200@1 | cut | measure | list | 1 |
| a | controls | dark | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| a | controls | dark | forced@1 | no-edge | measure | button btn.quiet plain |  |
| a | controls | dark | forced@1 | focus-lost | measure | button btn.danger.first plain focus+hover+pressed |  |
| a | controls | dark | forced@1 | focus-under-ring | measure | radio opt.ring plain | 0.77 |
| a | controls | dark | forced@1 | focus-under-ring | measure | radio opt.ring selected | 0.77 |
| a | controls | dark | forced@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 0.0 |
| a | controls | dark | forced@1 | same-lines | measure | checkbox opt.tick selected+error hover / pressed | 0.0 |
| a | controls | dark | forced@1 | same-lines | measure | switch opt.switch selected+error hover / pressed | 0.0 |
| a | controls | dark | forced@1 | no-edge | measure | field in readonly |  |
| a | controls | dark | forced@1 | hover-tone-only | measure | field in readonly | 51.7 |
| a | controls | dark | forced@1 | no-edge | measure | field in error+readonly |  |
| a | controls | dark | forced@1 | hover-silent | measure | field in error+readonly |  |
| a | controls | dark | forced@1 | no-edge | measure | field area readonly |  |
| a | controls | dark | forced@1 | hover-tone-only | measure | field area readonly | 51.7 |
| a | controls | dark | forced@1 | no-edge | measure | field area error+readonly |  |
| a | controls | dark | forced@1 | hover-silent | measure | field area error+readonly |  |
| a | controls | dark | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.82 |
| a | controls | dark | forced@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 26.3 |
| a | controls | dark | forced@1 | no-edge | measure | radio seg-item plain |  |
| a | controls | dark | forced@1 | same-lines | measure | radio seg-item plain hover / focus | 107.9 |
| a | controls | dark | forced@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 107.9 |
| a | controls | dark | forced@1 | focus-under-ring | measure | tab tab plain | 0.87 |
| a | controls | dark | forced@1 | focus-under-ring | measure | option row selected | 0.94 |
| a | controls | dark | forced@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 102.7 |
| a | controls | dark | forced@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 102.7 |
| a | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| a | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| a | controls | dark | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| a | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| a | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| a | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| a | controls | dark | forced@1 | state-lost | measure | radio plain pressed / radio error pressed | 0 |
| a | controls | dark | forced@1 | states-same-form | measure | radio plain rest / radio selected rest | 107.9 |
| a | controls | dark | forced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 107.9 |
| a | controls | dark | forced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 107.9 |
| a | controls | dark | forced@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| a | controls | dark | forced@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| a | controls | dark | forced@1 | states-alike | measure | field plain rest / field disabled rest | 0.0 |
| a | controls | dark | forced@1 | states-same-form | measure | field plain rest / field disabled rest | 25.9 |
| a | controls | dark | forced@1 | states-same-form | measure | select plain rest / select disabled rest | 25.9 |
| a | controls | dark | forced@1 | states-same-form | measure | tab plain rest / tab disabled rest | 107.9 |
| a | controls | dark | forced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 107.9 |
| a | controls | dark | normal@1 | hover-tone-only | measure | button btn plain | 46.1 |
| a | controls | dark | normal@1 | no-edge | measure | button btn.quiet plain |  |
| a | controls | dark | normal@1 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| a | controls | dark | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| a | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| a | controls | dark | normal@1 | edge-under-45 | adr | checkbox opt.tick plain | 37.8 |
| a | controls | dark | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| a | controls | dark | normal@1 | edge-under-45 | adr | switch opt.switch plain | 42.4 |
| a | controls | dark | normal@1 | hover-tone-only | measure | switch opt.switch plain | 46.1 |
| a | controls | dark | normal@1 | hover-tone-only | measure | field in plain | 46.1 |
| a | controls | dark | normal@1 | no-edge | measure | field in readonly |  |
| a | controls | dark | normal@1 | hover-tone-only | measure | field in readonly | 42.9 |
| a | controls | dark | normal@1 | no-edge | measure | field in error+readonly |  |
| a | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| a | controls | dark | normal@1 | hover-tone-only | measure | field area plain | 46.1 |
| a | controls | dark | normal@1 | no-edge | measure | field area readonly |  |
| a | controls | dark | normal@1 | hover-tone-only | measure | field area readonly | 42.9 |
| a | controls | dark | normal@1 | no-edge | measure | field area error+readonly |  |
| a | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| a | controls | dark | normal@1 | hover-tone-only | measure | select select plain | 46.1 |
| a | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.82 |
| a | controls | dark | normal@1 | no-edge | measure | radio seg-item plain |  |
| a | controls | dark | normal@1 | same-lines | measure | radio seg-item plain hover / focus | 96.4 |
| a | controls | dark | normal@1 | focus-under-ring | measure | tab tab plain | 0.91 |
| a | controls | dark | normal@1 | focus-under-ring | measure | option row selected | 0.94 |
| a | controls | dark | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 96.0 |
| a | controls | dark | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 96.0 |
| a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 96.0 |
| a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 34.0 |
| a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 73.8 |
| a | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 94.7 |
| a | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| a | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| a | controls | dark | normal@1 | states-same-form | measure | tab plain rest / tab disabled rest | 15.8 |
| a | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 34.0 |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | button btn plain | 46.1 |
| a | controls | dark | normal@1.5 | no-edge | measure | button btn.quiet plain |  |
| a | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain hover | size 0.67 |
| a | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain focus+hover | size 0.67 |
| a | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain pressed | size 0.67 |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| a | controls | dark | normal@1.5 | edge-under-45 | adr | radio opt.ring plain | 31.7 |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| a | controls | dark | normal@1.5 | edge-under-45 | adr | switch opt.switch plain | 31.7 |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | switch opt.switch plain | 46.1 |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | field in plain | 46.1 |
| a | controls | dark | normal@1.5 | no-edge | measure | field in readonly |  |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | field in readonly | 42.9 |
| a | controls | dark | normal@1.5 | no-edge | measure | field in error+readonly |  |
| a | controls | dark | normal@1.5 | hover-silent | measure | field in error+readonly |  |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | field area plain | 46.1 |
| a | controls | dark | normal@1.5 | no-edge | measure | field area readonly |  |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | field area readonly | 42.9 |
| a | controls | dark | normal@1.5 | shift | measure | field area error hover | neighbours 0.67 |
| a | controls | dark | normal@1.5 | shift | measure | field area error hover | size 0.67 |
| a | controls | dark | normal@1.5 | shift | measure | field area error focus+hover | neighbours 0.67 |
| a | controls | dark | normal@1.5 | shift | measure | field area error focus+hover | size 0.67 |
| a | controls | dark | normal@1.5 | shift | measure | field area error pressed | neighbours 0.67 |
| a | controls | dark | normal@1.5 | shift | measure | field area error pressed | size 0.67 |
| a | controls | dark | normal@1.5 | no-edge | measure | field area error+readonly |  |
| a | controls | dark | normal@1.5 | hover-silent | measure | field area error+readonly |  |
| a | controls | dark | normal@1.5 | hover-tone-only | measure | select select plain | 46.1 |
| a | controls | dark | normal@1.5 | focus-under-ring | measure | radio seg-item selected | 0.85 |
| a | controls | dark | normal@1.5 | no-edge | measure | radio seg-item plain |  |
| a | controls | dark | normal@2 | hover-tone-only | measure | button btn plain | 46.1 |
| a | controls | dark | normal@2 | no-edge | measure | button btn.quiet plain |  |
| a | controls | dark | normal@2 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| a | controls | dark | normal@2 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| a | controls | dark | normal@2 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| a | controls | dark | normal@2 | hover-tone-only | measure | field in plain | 46.1 |
| a | controls | dark | normal@2 | no-edge | measure | field in readonly |  |
| a | controls | dark | normal@2 | hover-tone-only | measure | field in readonly | 42.9 |
| a | controls | dark | normal@2 | no-edge | measure | field in error+readonly |  |
| a | controls | dark | normal@2 | hover-silent | measure | field in error+readonly |  |
| a | controls | dark | normal@2 | hover-tone-only | measure | field area plain | 46.1 |
| a | controls | dark | normal@2 | no-edge | measure | field area readonly |  |
| a | controls | dark | normal@2 | hover-tone-only | measure | field area readonly | 42.9 |
| a | controls | dark | normal@2 | no-edge | measure | field area error+readonly |  |
| a | controls | dark | normal@2 | hover-silent | measure | field area error+readonly |  |
| a | controls | dark | normal@2 | hover-tone-only | measure | select select plain | 46.1 |
| a | controls | dark | normal@2 | focus-under-ring | measure | radio seg-item selected | 0.85 |
| a | controls | dark | normal@2 | no-edge | measure | radio seg-item plain |  |
| a | controls | dark | normal@2 | focus-under-ring | measure | option row selected | 0.94 |
| a | controls | light | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| a | controls | light | forced@1 | no-edge | measure | button btn.quiet plain |  |
| a | controls | light | forced@1 | focus-lost | measure | button btn.danger.first plain focus+hover+pressed |  |
| a | controls | light | forced@1 | pressed-is-hover | measure | radio opt.ring selected+error |  |
| a | controls | light | forced@1 | pressed-is-hover | measure | checkbox opt.tick selected+error |  |
| a | controls | light | forced@1 | pressed-is-hover | measure | switch opt.switch selected+error |  |
| a | controls | light | forced@1 | no-edge | measure | field in readonly |  |
| a | controls | light | forced@1 | hover-tone-only | measure | field in readonly | 15.4 |
| a | controls | light | forced@1 | no-edge | measure | field in error+readonly |  |
| a | controls | light | forced@1 | hover-silent | measure | field in error+readonly |  |
| a | controls | light | forced@1 | no-edge | measure | field area readonly |  |
| a | controls | light | forced@1 | hover-tone-only | measure | field area readonly | 15.4 |
| a | controls | light | forced@1 | no-edge | measure | field area error+readonly |  |
| a | controls | light | forced@1 | hover-silent | measure | field area error+readonly |  |
| a | controls | light | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.87 |
| a | controls | light | forced@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 35.1 |
| a | controls | light | forced@1 | no-edge | measure | radio seg-item plain |  |
| a | controls | light | forced@1 | same-lines | measure | radio seg-item plain hover / focus | 107.9 |
| a | controls | light | forced@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 107.9 |
| a | controls | light | forced@1 | focus-under-ring | measure | option row selected | 0.94 |
| a | controls | light | forced@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 101.4 |
| a | controls | light | forced@1 | same-lines | measure | link link-alone plain hover / pressed | 101.4 |
| a | controls | light | forced@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 101.4 |
| a | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| a | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| a | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| a | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| a | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| a | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| a | controls | light | forced@1 | state-lost | measure | radio plain pressed / radio error pressed | 0 |
| a | controls | light | forced@1 | states-same-form | measure | radio plain rest / radio selected rest | 107.9 |
| a | controls | light | forced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 107.9 |
| a | controls | light | forced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 107.9 |
| a | controls | light | forced@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| a | controls | light | forced@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| a | controls | light | forced@1 | states-alike | measure | field plain rest / field disabled rest | 0.0 |
| a | controls | light | forced@1 | states-alike | measure | field plain rest / field disabled rest | 0.0 |
| a | controls | light | forced@1 | states-alike | measure | select plain rest / select disabled rest | 0.0 |
| a | controls | light | forced@1 | states-same-form | measure | tab plain rest / tab disabled rest | 107.9 |
| a | controls | light | forced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 107.9 |
| a | controls | light | normal@1 | hover-tone-only | measure | button btn plain | 37.5 |
| a | controls | light | normal@1 | no-edge | measure | button btn.quiet plain |  |
| a | controls | light | normal@1 | hover-tone-only | measure | button btn.danger plain | 20.2 |
| a | controls | light | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 37.5 |
| a | controls | light | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.5 |
| a | controls | light | normal@1 | hover-tone-only | measure | switch opt.switch plain | 37.5 |
| a | controls | light | normal@1 | hover-tone-only | measure | field in plain | 37.5 |
| a | controls | light | normal@1 | no-edge | measure | field in readonly |  |
| a | controls | light | normal@1 | hover-tone-only | measure | field in readonly | 39.3 |
| a | controls | light | normal@1 | no-edge | measure | field in error+readonly |  |
| a | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| a | controls | light | normal@1 | hover-tone-only | measure | field area plain | 37.5 |
| a | controls | light | normal@1 | no-edge | measure | field area readonly |  |
| a | controls | light | normal@1 | hover-tone-only | measure | field area readonly | 39.3 |
| a | controls | light | normal@1 | no-edge | measure | field area error+readonly |  |
| a | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| a | controls | light | normal@1 | hover-tone-only | measure | select select plain | 37.5 |
| a | controls | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.86 |
| a | controls | light | normal@1 | no-edge | measure | radio seg-item plain |  |
| a | controls | light | normal@1 | same-lines | measure | radio seg-item plain hover / focus | 104.7 |
| a | controls | light | normal@1 | focus-under-ring | measure | option row selected | 0.94 |
| a | controls | light | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| a | controls | light | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 98.2 |
| a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 85.5 |
| a | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| a | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| a | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| a | controls | light | normal@1 | state-lost | measure | tab selected pressed / tab plain pressed | 9.3 |
| a | controls | light | normal@1 | states-alike | measure | tab plain rest / tab disabled rest | 13.7 |
| a | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| a | controls | light | normal@1.5 | hover-tone-only | measure | button btn plain | 37.5 |
| a | controls | light | normal@1.5 | no-edge | measure | button btn.quiet plain |  |
| a | controls | light | normal@1.5 | shift | measure | button btn.quiet plain hover | size 0.67 |
| a | controls | light | normal@1.5 | shift | measure | button btn.quiet plain focus+hover | size 0.67 |
| a | controls | light | normal@1.5 | shift | measure | button btn.quiet plain pressed | size 0.67 |
| a | controls | light | normal@1.5 | hover-tone-only | measure | button btn.danger plain | 20.3 |
| a | controls | light | normal@1.5 | hover-tone-only | measure | button btn.icon-only plain | 37.5 |
| a | controls | light | normal@1.5 | edge-under-45 | adr | radio opt.ring plain | 44.6 |
| a | controls | light | normal@1.5 | hover-tone-only | measure | checkbox opt.tick plain | 36.0 |
| a | controls | light | normal@1.5 | edge-under-45 | adr | switch opt.switch plain | 44.6 |
| a | controls | light | normal@1.5 | hover-tone-only | measure | switch opt.switch plain | 36.4 |
| a | controls | light | normal@1.5 | hover-tone-only | measure | field in plain | 37.5 |
| a | controls | light | normal@1.5 | no-edge | measure | field in readonly |  |
| a | controls | light | normal@1.5 | hover-tone-only | measure | field in readonly | 39.5 |
| a | controls | light | normal@1.5 | no-edge | measure | field in error+readonly |  |
| a | controls | light | normal@1.5 | hover-silent | measure | field in error+readonly |  |
| a | controls | light | normal@1.5 | hover-tone-only | measure | field area plain | 37.5 |
| a | controls | light | normal@1.5 | no-edge | measure | field area readonly |  |
| a | controls | light | normal@1.5 | hover-tone-only | measure | field area readonly | 39.5 |
| a | controls | light | normal@1.5 | shift | measure | field area error hover | neighbours 0.67 |
| a | controls | light | normal@1.5 | shift | measure | field area error hover | size 0.67 |
| a | controls | light | normal@1.5 | shift | measure | field area error focus+hover | neighbours 0.67 |
| a | controls | light | normal@1.5 | shift | measure | field area error focus+hover | size 0.67 |
| a | controls | light | normal@1.5 | shift | measure | field area error pressed | neighbours 0.67 |
| a | controls | light | normal@1.5 | shift | measure | field area error pressed | size 0.67 |
| a | controls | light | normal@1.5 | no-edge | measure | field area error+readonly |  |
| a | controls | light | normal@1.5 | hover-silent | measure | field area error+readonly |  |
| a | controls | light | normal@1.5 | hover-tone-only | measure | select select plain | 37.5 |
| a | controls | light | normal@1.5 | focus-under-ring | measure | radio seg-item selected | 0.87 |
| a | controls | light | normal@1.5 | no-edge | measure | radio seg-item plain |  |
| a | controls | light | normal@2 | hover-tone-only | measure | button btn plain | 38.3 |
| a | controls | light | normal@2 | no-edge | measure | button btn.quiet plain |  |
| a | controls | light | normal@2 | hover-tone-only | measure | button btn.danger plain | 21.1 |
| a | controls | light | normal@2 | hover-tone-only | measure | button btn.icon-only plain | 38.3 |
| a | controls | light | normal@2 | hover-tone-only | measure | checkbox opt.tick plain | 37.4 |
| a | controls | light | normal@2 | hover-tone-only | measure | field in plain | 37.6 |
| a | controls | light | normal@2 | no-edge | measure | field in readonly |  |
| a | controls | light | normal@2 | hover-tone-only | measure | field in readonly | 39.4 |
| a | controls | light | normal@2 | no-edge | measure | field in error+readonly |  |
| a | controls | light | normal@2 | hover-silent | measure | field in error+readonly |  |
| a | controls | light | normal@2 | hover-tone-only | measure | field area plain | 37.6 |
| a | controls | light | normal@2 | no-edge | measure | field area readonly |  |
| a | controls | light | normal@2 | hover-tone-only | measure | field area readonly | 39.3 |
| a | controls | light | normal@2 | no-edge | measure | field area error+readonly |  |
| a | controls | light | normal@2 | hover-silent | measure | field area error+readonly |  |
| a | controls | light | normal@2 | hover-tone-only | measure | select select plain | 38.3 |
| a | controls | light | normal@2 | focus-under-ring | measure | radio seg-item selected | 0.86 |
| a | controls | light | normal@2 | no-edge | measure | radio seg-item plain |  |
| a | controls | light | normal@2 | focus-under-ring | measure | option row selected | 0.94 |
| a | controls | light | reduced@1 | hover-tone-only | measure | button btn plain | 37.5 |
| a | controls | light | reduced@1 | no-edge | measure | button btn.quiet plain |  |
| a | controls | light | reduced@1 | hover-tone-only | measure | button btn.danger plain | 20.2 |
| a | controls | light | reduced@1 | hover-tone-only | measure | button btn.icon-only plain | 37.5 |
| a | controls | light | reduced@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.5 |
| a | controls | light | reduced@1 | hover-tone-only | measure | switch opt.switch plain | 37.5 |
| a | controls | light | reduced@1 | hover-tone-only | measure | field in plain | 37.5 |
| a | controls | light | reduced@1 | no-edge | measure | field in readonly |  |
| a | controls | light | reduced@1 | hover-tone-only | measure | field in readonly | 39.3 |
| a | controls | light | reduced@1 | no-edge | measure | field in error+readonly |  |
| a | controls | light | reduced@1 | hover-silent | measure | field in error+readonly |  |
| a | controls | light | reduced@1 | hover-tone-only | measure | field area plain | 37.5 |
| a | controls | light | reduced@1 | no-edge | measure | field area readonly |  |
| a | controls | light | reduced@1 | hover-tone-only | measure | field area readonly | 39.3 |
| a | controls | light | reduced@1 | no-edge | measure | field area error+readonly |  |
| a | controls | light | reduced@1 | hover-silent | measure | field area error+readonly |  |
| a | controls | light | reduced@1 | hover-tone-only | measure | select select plain | 37.5 |
| a | controls | light | reduced@1 | focus-under-ring | measure | radio seg-item selected | 0.86 |
| a | controls | light | reduced@1 | no-edge | measure | radio seg-item plain |  |
| a | controls | light | reduced@1 | same-lines | measure | radio seg-item plain hover / focus | 104.7 |
| a | controls | light | reduced@1 | focus-under-ring | measure | option row selected | 0.94 |
| a | controls | light | reduced@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| a | controls | light | reduced@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| a | controls | light | reduced@1 | states-same-form | measure | button plain rest / button disabled rest | 98.2 |
| a | controls | light | reduced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| a | controls | light | reduced@1 | states-same-form | measure | button plain rest / button disabled rest | 85.5 |
| a | controls | light | reduced@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| a | controls | light | reduced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| a | controls | light | reduced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| a | controls | light | reduced@1 | state-lost | measure | tab selected pressed / tab plain pressed | 9.3 |
| a | controls | light | reduced@1 | states-alike | measure | tab plain rest / tab disabled rest | 13.7 |
| a | controls | light | reduced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| a | controls | light | text200@1 | hover-tone-only | measure | button btn plain | 37.6 |
| a | controls | light | text200@1 | no-edge | measure | button btn.quiet plain |  |
| a | controls | light | text200@1 | hover-tone-only | measure | button btn.danger plain | 20.6 |
| a | controls | light | text200@1 | hover-tone-only | measure | button btn.icon-only plain | 37.8 |
| a | controls | light | text200@1 | same-lines | measure | radio opt.ring error focus+hover / focus+pressed | 79.8 |
| a | controls | light | text200@1 | same-lines | measure | radio opt.ring selected+error focus+hover / focus+pressed | 79.8 |
| a | controls | light | text200@1 | hover-tone-only | measure | checkbox opt.tick selected | 98.2 |
| a | controls | light | text200@1 | pressed-tone-only | measure | checkbox opt.tick selected | 98.3 |
| a | controls | light | text200@1 | hover-tone-only | measure | switch opt.switch plain | 36.8 |
| a | controls | light | text200@1 | hover-tone-only | measure | field in plain | 37.5 |
| a | controls | light | text200@1 | no-edge | measure | field in readonly |  |
| a | controls | light | text200@1 | hover-tone-only | measure | field in readonly | 39.1 |
| a | controls | light | text200@1 | no-edge | measure | field in error+readonly |  |
| a | controls | light | text200@1 | hover-silent | measure | field in error+readonly |  |
| a | controls | light | text200@1 | hover-tone-only | measure | field area plain | 37.5 |
| a | controls | light | text200@1 | no-edge | measure | field area readonly |  |
| a | controls | light | text200@1 | hover-tone-only | measure | field area readonly | 39.1 |
| a | controls | light | text200@1 | no-edge | measure | field area error+readonly |  |
| a | controls | light | text200@1 | hover-silent | measure | field area error+readonly |  |
| a | controls | light | text200@1 | hover-tone-only | measure | select select plain | 37.6 |
| a | controls | light | text200@1 | focus-under-ring | measure | radio seg-item selected | 0.82 |
| a | controls | light | text200@1 | no-edge | measure | radio seg-item plain |  |
| a | controls | light | text200@1 | same-lines | measure | radio seg-item plain hover / focus | 104.7 |
| a | controls | light | text200@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| a | controls | light | text200@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| a | controls | light | text200@1 | states-same-form | measure | button plain rest / button disabled rest | 98.2 |
| a | controls | light | text200@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| a | controls | light | text200@1 | states-same-form | measure | button plain rest / button disabled rest | 85.5 |
| a | controls | light | text200@1 | states-same-form | measure | radio plain rest / radio disabled rest | 61.2 |
| a | controls | light | text200@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| a | controls | light | text200@1 | states-same-form | measure | radio disabled rest / radio selected rest | 98.2 |
| a | controls | light | text200@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| a | controls | light | text200@1 | states-same-form | measure | checkbox disabled rest / checkbox selected+disabled rest | 74.3 |
| a | controls | light | text200@1 | states-same-form | measure | switch plain rest / switch disabled rest | 63.6 |
| a | controls | light | text200@1 | states-same-form | measure | switch plain hover / switch disabled rest | 98.2 |
| a | controls | light | text200@1 | states-alike | measure | tab plain rest / tab disabled rest | 13.7 |
| a | controls | light | text200@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| a | controls-covers | dark | forced@1 | cut | measure | menu | 2 |
| a | controls-covers | dark | forced@1 | cut | measure | popover | 2 |
| a | controls-covers | dark | forced@1 | cut | measure | dialog | 2 |
| a | controls-covers | dark | normal@1 | cut | measure | menu | 2 |
| a | controls-covers | dark | normal@1 | cut | measure | popover | 2 |
| a | controls-covers | dark | normal@1 | cut | measure | dialog | 2 |
| a | controls-covers | light | forced@1 | cut | measure | menu | 2 |
| a | controls-covers | light | forced@1 | cut | measure | popover | 2 |
| a | controls-covers | light | forced@1 | cut | measure | dialog | 2 |
| a | controls-covers | light | normal@1 | cut | measure | menu | 2 |
| a | controls-covers | light | normal@1 | cut | measure | popover | 2 |
| a | controls-covers | light | normal@1 | cut | measure | dialog | 2 |
| a | dashboard | dark | normal@1 | target-under44 | adr | 1440x900 | 3: monad, Title or commit, How the pipeline works |
| a | dashboard | dark | normal@1 | target-under44 | adr | 390x844 | 3: monad, Title or commit, How the pipeline works |
| a | dashboard | dark | normal@1 | cut | measure | menu | 6 |
| a | dashboard | dark | normal@1 | cut | measure | dialog | 1 |
| a | dashboard | light | normal@1 | target-under44 | adr | 1440x900 | 3: monad, Title or commit, How the pipeline works |
| a | dashboard | light | normal@1 | target-under44 | adr | 390x844 | 3: monad, Title or commit, How the pipeline works |
| a | dashboard | light | normal@1 | cut | measure | menu | 6 |
| a | dashboard | light | normal@1 | cut | measure | dialog | 1 |
| a | dashboard | light | text200@1 | overflows | measure | 390x844 |  |
| a | dashboard | light | text200@1 | cut | measure | menu | 3 |
| a | dashboard | light | text200@1 | cut | measure | dialog | 2 |
| a | desktop | dark | forced@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| a | desktop | dark | forced@1 | cut | measure | windows | 6 |
| a | desktop | dark | forced@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| a | desktop | dark | forced@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| a | desktop | dark | forced@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| a | desktop | dark | forced@1 | cut | measure | list | 1 |
| a | desktop | dark | normal@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| a | desktop | dark | normal@1 | cut | measure | windows | 6 |
| a | desktop | dark | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| a | desktop | dark | normal@1 | cut | measure | list | 1 |
| a | desktop | light | forced@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| a | desktop | light | forced@1 | cut | measure | windows | 6 |
| a | desktop | light | forced@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| a | desktop | light | forced@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| a | desktop | light | forced@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| a | desktop | light | forced@1 | cut | measure | list | 1 |
| a | desktop | light | normal@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| a | desktop | light | normal@1 | cut | measure | windows | 6 |
| a | desktop | light | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| a | desktop | light | normal@1 | cut | measure | list | 1 |
| a | desktop | light | text200@1 | cut | measure | windows | 14 |
| a | desktop | light | text200@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| a | desktop | light | text200@1 | cut | measure | list | 1 |
| a | form | dark | forced@1 | cut | measure | list-on-dialog | 18 |
| a | form | dark | forced@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| a | form | dark | forced@1 | cut | measure | menu-on-dialog | 14 |
| a | form | dark | forced@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| a | form | dark | forced@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| a | form | dark | normal@1 | cut | measure | list-on-dialog | 18 |
| a | form | dark | normal@1 | cut | measure | menu-on-dialog | 14 |
| a | form | dark | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| a | form | light | forced@1 | cut | measure | list-on-dialog | 18 |
| a | form | light | forced@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| a | form | light | forced@1 | cut | measure | menu-on-dialog | 14 |
| a | form | light | forced@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| a | form | light | forced@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| a | form | light | normal@1 | cut | measure | list-on-dialog | 18 |
| a | form | light | normal@1 | cut | measure | menu-on-dialog | 14 |
| a | form | light | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| a | form | light | text200@1 | cut | measure | list-on-dialog | 2 |
| a | form | light | text200@1 | cut | measure | menu-on-dialog | 2 |
| a | form | light | text200@1 | cut | measure | submenu | 1 |
| a | form | light | text200@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| a | form-errors | dark | forced@1 | hover-silent | measure | link  plain |  |
| a | form-errors | dark | forced@1 | pressed-silent | measure | link  plain |  |
| a | form-errors | dark | forced@1 | no-edge | measure | field in readonly |  |
| a | form-errors | dark | forced@1 | hover-tone-only | measure | field in readonly | 51.7 |
| a | form-errors | dark | forced@1 | no-edge | measure | field in error+readonly |  |
| a | form-errors | dark | forced@1 | hover-silent | measure | field in error+readonly |  |
| a | form-errors | dark | forced@1 | no-edge | measure | button btn.quiet plain |  |
| a | form-errors | dark | forced@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 27.4 |
| a | form-errors | dark | forced@1 | no-edge | measure | radio seg-item plain |  |
| a | form-errors | dark | forced@1 | same-lines | measure | radio seg-item plain hover / focus | 107.9 |
| a | form-errors | dark | forced@1 | same-lines | measure | radio seg-item selected+error focus+hover / focus+pressed | 0.0 |
| a | form-errors | dark | forced@1 | focus-under-ring | measure | radio opt.ring selected | 0.78 |
| a | form-errors | dark | forced@1 | focus-under-ring | measure | radio opt.ring plain | 0.76 |
| a | form-errors | dark | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| a | form-errors | dark | forced@1 | states-same-form | measure | select plain rest / select disabled rest | 25.9 |
| a | form-errors | dark | forced@1 | states-same-form | measure | radio selected rest / radio plain rest | 107.9 |
| a | form-errors | dark | normal@1 | hover-silent | measure | link  plain |  |
| a | form-errors | dark | normal@1 | pressed-silent | measure | link  plain |  |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | button btn plain | 46.1 |
| a | form-errors | dark | normal@1 | no-edge | measure | field in readonly |  |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | field in readonly | 42.9 |
| a | form-errors | dark | normal@1 | no-edge | measure | field in error+readonly |  |
| a | form-errors | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| a | form-errors | dark | normal@1 | no-edge | measure | button btn.quiet plain |  |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | field in plain | 46.1 |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | select select plain | 46.1 |
| a | form-errors | dark | normal@1 | no-edge | measure | radio seg-item plain |  |
| a | form-errors | dark | normal@1 | same-lines | measure | radio seg-item plain hover / focus | 96.0 |
| a | form-errors | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | radio opt.ring plain | 40.3 |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | field in.num plain | 46.1 |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | field area plain | 46.1 |
| a | form-errors | dark | normal@1 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| a | form-errors | dark | normal@1 | states-same-form | measure | radio selected rest / radio plain rest | 94.7 |
| a | form-errors | dark | normal@1 | states-same-form | measure | radio selected rest / radio plain hover | 94.7 |
| a | form-errors | light | forced@1 | hover-silent | measure | link  plain |  |
| a | form-errors | light | forced@1 | pressed-silent | measure | link  plain |  |
| a | form-errors | light | forced@1 | no-edge | measure | field in readonly |  |
| a | form-errors | light | forced@1 | hover-tone-only | measure | field in readonly | 15.4 |
| a | form-errors | light | forced@1 | no-edge | measure | field in error+readonly |  |
| a | form-errors | light | forced@1 | hover-silent | measure | field in error+readonly |  |
| a | form-errors | light | forced@1 | no-edge | measure | button btn.quiet plain |  |
| a | form-errors | light | forced@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 35.1 |
| a | form-errors | light | forced@1 | no-edge | measure | radio seg-item plain |  |
| a | form-errors | light | forced@1 | same-lines | measure | radio seg-item plain hover / focus | 107.9 |
| a | form-errors | light | forced@1 | same-lines | measure | radio seg-item selected+error focus+hover / focus+pressed | 8.9 |
| a | form-errors | light | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| a | form-errors | light | forced@1 | states-alike | measure | select plain rest / select disabled rest | 0.0 |
| a | form-errors | light | forced@1 | states-same-form | measure | radio selected rest / radio plain rest | 107.9 |
| a | form-errors | light | normal@1 | hover-silent | measure | link  plain |  |
| a | form-errors | light | normal@1 | pressed-silent | measure | link  plain |  |
| a | form-errors | light | normal@1 | hover-tone-only | measure | button btn plain | 37.5 |
| a | form-errors | light | normal@1 | no-edge | measure | field in readonly |  |
| a | form-errors | light | normal@1 | hover-tone-only | measure | field in readonly | 39.3 |
| a | form-errors | light | normal@1 | no-edge | measure | field in error+readonly |  |
| a | form-errors | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| a | form-errors | light | normal@1 | no-edge | measure | button btn.quiet plain |  |
| a | form-errors | light | normal@1 | hover-tone-only | measure | field in plain | 37.5 |
| a | form-errors | light | normal@1 | hover-tone-only | measure | select select plain | 37.5 |
| a | form-errors | light | normal@1 | no-edge | measure | radio seg-item plain |  |
| a | form-errors | light | normal@1 | same-lines | measure | radio seg-item plain hover / focus | 104.7 |
| a | form-errors | light | normal@1 | hover-tone-only | measure | radio opt.ring plain | 37.5 |
| a | form-errors | light | normal@1 | hover-tone-only | measure | field in.num plain | 37.5 |
| a | form-errors | light | normal@1 | hover-tone-only | measure | field area plain | 37.5 |
| a | form-errors | light | normal@1 | hover-tone-only | measure | button btn.danger plain | 20.2 |
| a | form-errors | light | normal@1 | states-same-form | measure | radio selected rest / radio plain rest | 104.7 |
| a | form-errors | light | normal@1 | states-same-form | measure | radio selected rest / radio plain hover | 104.7 |
| a | items | dark | forced@1 | focus-lost | measure | menuitem item plain focus+hover+pressed |  |
| a | items | dark | forced@1 | focus-under-ring | measure | menuitem item plain | 0.9 |
| a | items | dark | forced@1 | no-edge | measure | menuitemcheckbox item selected |  |
| a | items | dark | forced@1 | focus-lost | measure | menuitemcheckbox item selected focus+hover+pressed |  |
| a | items | dark | forced@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.85 |
| a | items | dark | normal@1 | focus-under-ring | measure | menuitem item plain | 0.92 |
| a | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| a | items | dark | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.86 |
| a | items | light | forced@1 | focus-lost | measure | menuitem item plain focus+hover+pressed |  |
| a | items | light | forced@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| a | items | light | forced@1 | no-edge | measure | menuitemcheckbox item selected |  |
| a | items | light | forced@1 | focus-lost | measure | menuitemcheckbox item selected focus+hover+pressed |  |
| a | items | light | forced@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.87 |
| a | items | light | normal@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| a | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| a | items | light | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.87 |
| a | landing | dark | normal@1 | target-under44 | adr | 1440x900 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| a | landing | dark | normal@1 | target-under44 | adr | 390x844 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| a | landing | light | normal@1 | target-under44 | adr | 1440x900 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| a | landing | light | normal@1 | target-under44 | adr | 390x844 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| a | landing | light | text200@1 | overflows | measure | 390x844 |  |
| a | rows | dark | forced@1 | focus-under-ring | measure | option row selected | 0.91 |
| a | rows | dark | forced@1 | states-same-form | measure | option plain rest / option selected rest | 107.9 |
| a | rows | dark | normal@1 | focus-under-ring | measure | option row selected | 0.91 |
| a | rows | dark | normal@1 | states-same-form | measure | option plain rest / option selected rest | 96.0 |
| a | rows | light | forced@1 | focus-under-ring | measure | option row selected | 0.91 |
| a | rows | light | forced@1 | states-same-form | measure | option plain rest / option selected rest | 107.9 |
| a | rows | light | normal@1 | focus-under-ring | measure | option row selected | 0.91 |
| a | rows | light | normal@1 | states-same-form | measure | option plain rest / option selected rest | 98.2 |
| a | settings | dark | forced@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| a | settings | dark | forced@1 | target-under44 | adr | 390x844 | 3: atlas, Find a setting, Name of the keyboard 2 |
| a | settings | dark | forced@1 | cut | measure | menu-on-dialog | 15 |
| a | settings | dark | forced@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| a | settings | dark | normal@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| a | settings | dark | normal@1 | target-under44 | adr | 390x844 | 3: atlas, Find a setting, Name of the keyboard 2 |
| a | settings | dark | normal@1 | cut | measure | menu-on-dialog | 15 |
| a | settings | light | forced@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| a | settings | light | forced@1 | target-under44 | adr | 390x844 | 3: atlas, Find a setting, Name of the keyboard 2 |
| a | settings | light | forced@1 | cut | measure | menu-on-dialog | 15 |
| a | settings | light | forced@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| a | settings | light | normal@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| a | settings | light | normal@1 | target-under44 | adr | 390x844 | 3: atlas, Find a setting, Name of the keyboard 2 |
| a | settings | light | normal@1 | cut | measure | menu-on-dialog | 15 |
| a | settings | light | text200@1 | overflows | measure | 390x844 |  |
| a | settings | light | text200@1 | cut | measure | menu-on-dialog | 6 |
| b | article | dark | normal@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| b | article | dark | normal@1 | target-under44 | adr | 1440x900 | 26: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| b | article | dark | normal@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| b | article | dark | normal@1 | target-under44 | adr | 390x844 | 25: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| b | article | light | normal@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| b | article | light | normal@1 | target-under44 | adr | 1440x900 | 26: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| b | article | light | normal@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| b | article | light | normal@1 | target-under44 | adr | 390x844 | 25: monadOS, Search the guides, What stands on each disk, How a switch writes a version, When a disk comes back, Declare the disks |
| b | article | light | text200@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| b | article | light | text200@1 | target-under44 | adr | 1440x900 | 2: Note 1, Note 2 |
| b | article | light | text200@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| b | article | light | text200@1 | target-under44 | adr | 390x844 | 2: Note 1, Note 2 |
| b | benchmark | dark | normal@1 | target-under44 | adr | 1440x900 | 2: monadOS, Measure |
| b | benchmark | dark | normal@1 | target-under44 | adr | 390x844 | 2: monadOS, Measure |
| b | benchmark | dark | normal@1 | cut | measure | list | 2 |
| b | benchmark | light | normal@1 | target-under44 | adr | 1440x900 | 2: monadOS, Measure |
| b | benchmark | light | normal@1 | target-under44 | adr | 390x844 | 2: monadOS, Measure |
| b | benchmark | light | normal@1 | cut | measure | list | 2 |
| b | controls | dark | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| b | controls | dark | forced@1 | no-edge | measure | button btn.quiet plain |  |
| b | controls | dark | forced@1 | focus-lost | measure | button btn.danger.first plain focus+hover+pressed |  |
| b | controls | dark | forced@1 | focus-under-ring | measure | radio opt.ring plain | 0.78 |
| b | controls | dark | forced@1 | focus-under-ring | measure | radio opt.ring selected | 0.78 |
| b | controls | dark | forced@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 0.0 |
| b | controls | dark | forced@1 | same-lines | measure | checkbox opt.tick selected+error hover / pressed | 0.0 |
| b | controls | dark | forced@1 | same-lines | measure | switch opt.switch selected+error hover / pressed | 0.0 |
| b | controls | dark | forced@1 | no-edge | measure | field in readonly |  |
| b | controls | dark | forced@1 | hover-silent | measure | field in readonly |  |
| b | controls | dark | forced@1 | no-edge | measure | field in error+readonly |  |
| b | controls | dark | forced@1 | hover-silent | measure | field in error+readonly |  |
| b | controls | dark | forced@1 | no-edge | measure | field area readonly |  |
| b | controls | dark | forced@1 | hover-silent | measure | field area readonly |  |
| b | controls | dark | forced@1 | no-edge | measure | field area error+readonly |  |
| b | controls | dark | forced@1 | hover-silent | measure | field area error+readonly |  |
| b | controls | dark | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.71 |
| b | controls | dark | forced@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 107.9 |
| b | controls | dark | forced@1 | focus-under-ring | measure | tab tab selected | 0.87 |
| b | controls | dark | forced@1 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | dark | forced@1 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | dark | forced@1 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | dark | forced@1 | hover-tone-only | measure | link  plain | 102.7 |
| b | controls | dark | forced@1 | pressed-tone-only | measure | link  plain | 102.7 |
| b | controls | dark | forced@1 | focus-under-ring | measure | link  plain | 0.84 |
| b | controls | dark | forced@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 102.7 |
| b | controls | dark | forced@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 102.7 |
| b | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| b | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| b | controls | dark | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| b | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| b | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| b | controls | dark | forced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.9 |
| b | controls | dark | forced@1 | state-lost | measure | radio plain pressed / radio error pressed | 0 |
| b | controls | dark | forced@1 | states-same-form | measure | radio plain rest / radio selected rest | 107.9 |
| b | controls | dark | forced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 107.9 |
| b | controls | dark | forced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 107.9 |
| b | controls | dark | forced@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| b | controls | dark | forced@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| b | controls | dark | forced@1 | states-alike | measure | field plain rest / field disabled rest | 0.0 |
| b | controls | dark | forced@1 | states-same-form | measure | field plain rest / field disabled rest | 25.9 |
| b | controls | dark | forced@1 | states-same-form | measure | select plain rest / select disabled rest | 25.9 |
| b | controls | dark | forced@1 | states-same-form | measure | tab plain rest / tab disabled rest | 107.9 |
| b | controls | dark | forced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 107.9 |
| b | controls | dark | normal@1 | hover-tone-only | measure | button btn plain | 46.1 |
| b | controls | dark | normal@1 | no-edge | measure | button btn.quiet plain |  |
| b | controls | dark | normal@1 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| b | controls | dark | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| b | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| b | controls | dark | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| b | controls | dark | normal@1 | edge-under-45 | adr | switch opt.switch plain | 42.4 |
| b | controls | dark | normal@1 | hover-tone-only | measure | switch opt.switch plain | 46.1 |
| b | controls | dark | normal@1 | hover-tone-only | measure | field in plain | 46.1 |
| b | controls | dark | normal@1 | no-edge | measure | field in readonly |  |
| b | controls | dark | normal@1 | hover-silent | measure | field in readonly |  |
| b | controls | dark | normal@1 | no-edge | measure | field in error+readonly |  |
| b | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| b | controls | dark | normal@1 | hover-tone-only | measure | field area plain | 46.1 |
| b | controls | dark | normal@1 | no-edge | measure | field area readonly |  |
| b | controls | dark | normal@1 | hover-silent | measure | field area readonly |  |
| b | controls | dark | normal@1 | no-edge | measure | field area error+readonly |  |
| b | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| b | controls | dark | normal@1 | hover-tone-only | measure | select select plain | 96.4 |
| b | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.71 |
| b | controls | dark | normal@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 94.7 |
| b | controls | dark | normal@1 | hover-tone-only | measure | tab tab selected | 96.0 |
| b | controls | dark | normal@1 | focus-under-ring | measure | tab tab selected | 0.87 |
| b | controls | dark | normal@1 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | dark | normal@1 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | dark | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 96.0 |
| b | controls | dark | normal@1 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | dark | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 96.0 |
| b | controls | dark | normal@1 | hover-tone-only | measure | link  plain | 96.0 |
| b | controls | dark | normal@1 | pressed-tone-only | measure | link  plain | 96.0 |
| b | controls | dark | normal@1 | focus-under-ring | measure | link  plain | 0.88 |
| b | controls | dark | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 96.0 |
| b | controls | dark | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 96.0 |
| b | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 34.0 |
| b | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 94.7 |
| b | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| b | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| b | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 96.0 |
| b | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab disabled rest | 96.0 |
| b | controls | dark | normal@1 | states-same-form | measure | tab plain rest / tab disabled rest | 15.8 |
| b | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 34.0 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | button btn plain | 46.1 |
| b | controls | dark | normal@1.5 | no-edge | measure | button btn.quiet plain |  |
| b | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain hover | size 0.67 |
| b | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain focus+hover | size 0.67 |
| b | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain pressed | size 0.67 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| b | controls | dark | normal@1.5 | edge-under-45 | adr | radio opt.ring plain | 31.7 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| b | controls | dark | normal@1.5 | edge-under-45 | adr | switch opt.switch plain | 31.7 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | switch opt.switch plain | 46.1 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | field in plain | 46.1 |
| b | controls | dark | normal@1.5 | no-edge | measure | field in readonly |  |
| b | controls | dark | normal@1.5 | hover-silent | measure | field in readonly |  |
| b | controls | dark | normal@1.5 | no-edge | measure | field in error+readonly |  |
| b | controls | dark | normal@1.5 | hover-silent | measure | field in error+readonly |  |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | field area plain | 46.1 |
| b | controls | dark | normal@1.5 | no-edge | measure | field area readonly |  |
| b | controls | dark | normal@1.5 | hover-silent | measure | field area readonly |  |
| b | controls | dark | normal@1.5 | shift | measure | field area error hover | neighbours 0.67 |
| b | controls | dark | normal@1.5 | shift | measure | field area error hover | size 0.67 |
| b | controls | dark | normal@1.5 | shift | measure | field area error focus+hover | neighbours 0.67 |
| b | controls | dark | normal@1.5 | shift | measure | field area error focus+hover | size 0.67 |
| b | controls | dark | normal@1.5 | shift | measure | field area error pressed | neighbours 0.67 |
| b | controls | dark | normal@1.5 | shift | measure | field area error pressed | size 0.67 |
| b | controls | dark | normal@1.5 | no-edge | measure | field area error+readonly |  |
| b | controls | dark | normal@1.5 | hover-silent | measure | field area error+readonly |  |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | select select plain | 96.4 |
| b | controls | dark | normal@1.5 | focus-under-ring | measure | radio seg-item selected | 0.71 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | tab tab selected | 96.0 |
| b | controls | dark | normal@1.5 | focus-under-ring | measure | tab tab selected | 0.86 |
| b | controls | dark | normal@1.5 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | dark | normal@1.5 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | dark | normal@1.5 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | dark | normal@1.5 | hover-tone-only | measure | link  plain | 96.0 |
| b | controls | dark | normal@1.5 | pressed-tone-only | measure | link  plain | 96.0 |
| b | controls | dark | normal@1.5 | focus-under-ring | measure | link  plain | 0.89 |
| b | controls | dark | normal@2 | hover-tone-only | measure | button btn plain | 46.1 |
| b | controls | dark | normal@2 | no-edge | measure | button btn.quiet plain |  |
| b | controls | dark | normal@2 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| b | controls | dark | normal@2 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| b | controls | dark | normal@2 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| b | controls | dark | normal@2 | hover-tone-only | measure | field in plain | 46.1 |
| b | controls | dark | normal@2 | no-edge | measure | field in readonly |  |
| b | controls | dark | normal@2 | hover-silent | measure | field in readonly |  |
| b | controls | dark | normal@2 | no-edge | measure | field in error+readonly |  |
| b | controls | dark | normal@2 | hover-silent | measure | field in error+readonly |  |
| b | controls | dark | normal@2 | hover-tone-only | measure | field area plain | 46.1 |
| b | controls | dark | normal@2 | no-edge | measure | field area readonly |  |
| b | controls | dark | normal@2 | hover-silent | measure | field area readonly |  |
| b | controls | dark | normal@2 | no-edge | measure | field area error+readonly |  |
| b | controls | dark | normal@2 | hover-silent | measure | field area error+readonly |  |
| b | controls | dark | normal@2 | hover-tone-only | measure | select select plain | 96.4 |
| b | controls | dark | normal@2 | focus-under-ring | measure | radio seg-item selected | 0.71 |
| b | controls | dark | normal@2 | hover-tone-only | measure | tab tab selected | 96.0 |
| b | controls | dark | normal@2 | focus-under-ring | measure | tab tab selected | 0.86 |
| b | controls | dark | normal@2 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | dark | normal@2 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | dark | normal@2 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | dark | normal@2 | hover-tone-only | measure | link  plain | 96.0 |
| b | controls | dark | normal@2 | pressed-tone-only | measure | link  plain | 96.0 |
| b | controls | dark | normal@2 | focus-under-ring | measure | link  plain | 0.89 |
| b | controls | light | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| b | controls | light | forced@1 | no-edge | measure | button btn.quiet plain |  |
| b | controls | light | forced@1 | focus-lost | measure | button btn.danger.first plain focus+hover+pressed |  |
| b | controls | light | forced@1 | pressed-is-hover | measure | radio opt.ring selected+error |  |
| b | controls | light | forced@1 | pressed-is-hover | measure | checkbox opt.tick selected+error |  |
| b | controls | light | forced@1 | pressed-is-hover | measure | switch opt.switch selected+error |  |
| b | controls | light | forced@1 | no-edge | measure | field in readonly |  |
| b | controls | light | forced@1 | hover-silent | measure | field in readonly |  |
| b | controls | light | forced@1 | no-edge | measure | field in error+readonly |  |
| b | controls | light | forced@1 | hover-silent | measure | field in error+readonly |  |
| b | controls | light | forced@1 | no-edge | measure | field area readonly |  |
| b | controls | light | forced@1 | hover-silent | measure | field area readonly |  |
| b | controls | light | forced@1 | no-edge | measure | field area error+readonly |  |
| b | controls | light | forced@1 | hover-silent | measure | field area error+readonly |  |
| b | controls | light | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.72 |
| b | controls | light | forced@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 107.9 |
| b | controls | light | forced@1 | focus-under-ring | measure | tab tab selected | 0.87 |
| b | controls | light | forced@1 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | light | forced@1 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | light | forced@1 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | light | forced@1 | hover-tone-only | measure | link  plain | 101.4 |
| b | controls | light | forced@1 | pressed-tone-only | measure | link  plain | 101.4 |
| b | controls | light | forced@1 | focus-under-ring | measure | link  plain | 0.88 |
| b | controls | light | forced@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 101.4 |
| b | controls | light | forced@1 | same-lines | measure | link link-alone plain hover / pressed | 101.4 |
| b | controls | light | forced@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 101.4 |
| b | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| b | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| b | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| b | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| b | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| b | controls | light | forced@1 | states-alike | measure | button plain rest / button disabled rest | 0.0 |
| b | controls | light | forced@1 | state-lost | measure | radio plain pressed / radio error pressed | 0 |
| b | controls | light | forced@1 | states-same-form | measure | radio plain rest / radio selected rest | 107.9 |
| b | controls | light | forced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 107.9 |
| b | controls | light | forced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 107.9 |
| b | controls | light | forced@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| b | controls | light | forced@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| b | controls | light | forced@1 | states-alike | measure | field plain rest / field disabled rest | 0.0 |
| b | controls | light | forced@1 | states-alike | measure | field plain rest / field disabled rest | 0.0 |
| b | controls | light | forced@1 | states-alike | measure | select plain rest / select disabled rest | 0.0 |
| b | controls | light | forced@1 | states-same-form | measure | tab plain rest / tab disabled rest | 107.9 |
| b | controls | light | forced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 107.9 |
| b | controls | light | normal@1 | hover-tone-only | measure | button btn plain | 36.9 |
| b | controls | light | normal@1 | no-edge | measure | button btn.quiet plain |  |
| b | controls | light | normal@1 | hover-tone-only | measure | button btn.danger plain | 20.0 |
| b | controls | light | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 36.9 |
| b | controls | light | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.8 |
| b | controls | light | normal@1 | hover-tone-only | measure | switch opt.switch plain | 37.5 |
| b | controls | light | normal@1 | hover-tone-only | measure | field in plain | 36.5 |
| b | controls | light | normal@1 | no-edge | measure | field in readonly |  |
| b | controls | light | normal@1 | hover-silent | measure | field in readonly |  |
| b | controls | light | normal@1 | no-edge | measure | field in error+readonly |  |
| b | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| b | controls | light | normal@1 | hover-tone-only | measure | field area plain | 36.5 |
| b | controls | light | normal@1 | no-edge | measure | field area readonly |  |
| b | controls | light | normal@1 | hover-silent | measure | field area readonly |  |
| b | controls | light | normal@1 | no-edge | measure | field area error+readonly |  |
| b | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| b | controls | light | normal@1 | hover-tone-only | measure | select select plain | 91.8 |
| b | controls | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.72 |
| b | controls | light | normal@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 104.7 |
| b | controls | light | normal@1 | hover-tone-only | measure | tab tab selected | 98.2 |
| b | controls | light | normal@1 | focus-under-ring | measure | tab tab selected | 0.87 |
| b | controls | light | normal@1 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | light | normal@1 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | light | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | normal@1 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | light | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 98.2 |
| b | controls | light | normal@1 | hover-tone-only | measure | link  plain | 98.2 |
| b | controls | light | normal@1 | pressed-tone-only | measure | link  plain | 98.2 |
| b | controls | light | normal@1 | focus-under-ring | measure | link  plain | 0.89 |
| b | controls | light | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| b | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| b | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| b | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| b | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| b | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab disabled rest | 98.2 |
| b | controls | light | normal@1 | states-alike | measure | tab plain rest / tab disabled rest | 13.7 |
| b | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | button btn plain | 37.5 |
| b | controls | light | normal@1.5 | no-edge | measure | button btn.quiet plain |  |
| b | controls | light | normal@1.5 | shift | measure | button btn.quiet plain hover | size 0.67 |
| b | controls | light | normal@1.5 | shift | measure | button btn.quiet plain focus+hover | size 0.67 |
| b | controls | light | normal@1.5 | shift | measure | button btn.quiet plain pressed | size 0.67 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | button btn.danger plain | 20.4 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | button btn.icon-only plain | 37.5 |
| b | controls | light | normal@1.5 | edge-under-45 | adr | radio opt.ring plain | 44.6 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | checkbox opt.tick plain | 36.5 |
| b | controls | light | normal@1.5 | edge-under-45 | adr | switch opt.switch plain | 44.6 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | switch opt.switch plain | 36.4 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | field in plain | 37.5 |
| b | controls | light | normal@1.5 | no-edge | measure | field in readonly |  |
| b | controls | light | normal@1.5 | hover-silent | measure | field in readonly |  |
| b | controls | light | normal@1.5 | no-edge | measure | field in error+readonly |  |
| b | controls | light | normal@1.5 | hover-silent | measure | field in error+readonly |  |
| b | controls | light | normal@1.5 | hover-tone-only | measure | field area plain | 37.5 |
| b | controls | light | normal@1.5 | no-edge | measure | field area readonly |  |
| b | controls | light | normal@1.5 | hover-silent | measure | field area readonly |  |
| b | controls | light | normal@1.5 | shift | measure | field area error hover | neighbours 0.67 |
| b | controls | light | normal@1.5 | shift | measure | field area error hover | size 0.67 |
| b | controls | light | normal@1.5 | shift | measure | field area error focus+hover | neighbours 0.67 |
| b | controls | light | normal@1.5 | shift | measure | field area error focus+hover | size 0.67 |
| b | controls | light | normal@1.5 | shift | measure | field area error pressed | neighbours 0.67 |
| b | controls | light | normal@1.5 | shift | measure | field area error pressed | size 0.67 |
| b | controls | light | normal@1.5 | no-edge | measure | field area error+readonly |  |
| b | controls | light | normal@1.5 | hover-silent | measure | field area error+readonly |  |
| b | controls | light | normal@1.5 | hover-tone-only | measure | select select plain | 91.8 |
| b | controls | light | normal@1.5 | focus-under-ring | measure | radio seg-item selected | 0.72 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | tab tab selected | 98.2 |
| b | controls | light | normal@1.5 | focus-under-ring | measure | tab tab selected | 0.86 |
| b | controls | light | normal@1.5 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | light | normal@1.5 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | light | normal@1.5 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | light | normal@1.5 | hover-tone-only | measure | link  plain | 98.2 |
| b | controls | light | normal@1.5 | pressed-tone-only | measure | link  plain | 98.2 |
| b | controls | light | normal@1.5 | focus-under-ring | measure | link  plain | 0.9 |
| b | controls | light | normal@2 | hover-tone-only | measure | button btn plain | 38.1 |
| b | controls | light | normal@2 | no-edge | measure | button btn.quiet plain |  |
| b | controls | light | normal@2 | hover-tone-only | measure | button btn.danger plain | 21.0 |
| b | controls | light | normal@2 | hover-tone-only | measure | button btn.icon-only plain | 38.1 |
| b | controls | light | normal@2 | hover-tone-only | measure | checkbox opt.tick plain | 37.2 |
| b | controls | light | normal@2 | hover-tone-only | measure | field in plain | 37.6 |
| b | controls | light | normal@2 | no-edge | measure | field in readonly |  |
| b | controls | light | normal@2 | hover-silent | measure | field in readonly |  |
| b | controls | light | normal@2 | no-edge | measure | field in error+readonly |  |
| b | controls | light | normal@2 | hover-silent | measure | field in error+readonly |  |
| b | controls | light | normal@2 | hover-tone-only | measure | field area plain | 37.6 |
| b | controls | light | normal@2 | no-edge | measure | field area readonly |  |
| b | controls | light | normal@2 | hover-silent | measure | field area readonly |  |
| b | controls | light | normal@2 | no-edge | measure | field area error+readonly |  |
| b | controls | light | normal@2 | hover-silent | measure | field area error+readonly |  |
| b | controls | light | normal@2 | hover-tone-only | measure | select select plain | 91.8 |
| b | controls | light | normal@2 | focus-under-ring | measure | radio seg-item selected | 0.72 |
| b | controls | light | normal@2 | hover-tone-only | measure | tab tab selected | 98.2 |
| b | controls | light | normal@2 | focus-under-ring | measure | tab tab selected | 0.86 |
| b | controls | light | normal@2 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | light | normal@2 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | light | normal@2 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | light | normal@2 | hover-tone-only | measure | link  plain | 98.2 |
| b | controls | light | normal@2 | pressed-tone-only | measure | link  plain | 98.2 |
| b | controls | light | normal@2 | focus-under-ring | measure | link  plain | 0.9 |
| b | controls | light | reduced@1 | hover-tone-only | measure | button btn plain | 36.9 |
| b | controls | light | reduced@1 | no-edge | measure | button btn.quiet plain |  |
| b | controls | light | reduced@1 | hover-tone-only | measure | button btn.danger plain | 20.0 |
| b | controls | light | reduced@1 | hover-tone-only | measure | button btn.icon-only plain | 36.9 |
| b | controls | light | reduced@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.8 |
| b | controls | light | reduced@1 | hover-tone-only | measure | switch opt.switch plain | 37.5 |
| b | controls | light | reduced@1 | hover-tone-only | measure | field in plain | 36.5 |
| b | controls | light | reduced@1 | no-edge | measure | field in readonly |  |
| b | controls | light | reduced@1 | hover-silent | measure | field in readonly |  |
| b | controls | light | reduced@1 | no-edge | measure | field in error+readonly |  |
| b | controls | light | reduced@1 | hover-silent | measure | field in error+readonly |  |
| b | controls | light | reduced@1 | hover-tone-only | measure | field area plain | 36.5 |
| b | controls | light | reduced@1 | no-edge | measure | field area readonly |  |
| b | controls | light | reduced@1 | hover-silent | measure | field area readonly |  |
| b | controls | light | reduced@1 | no-edge | measure | field area error+readonly |  |
| b | controls | light | reduced@1 | hover-silent | measure | field area error+readonly |  |
| b | controls | light | reduced@1 | hover-tone-only | measure | select select plain | 91.8 |
| b | controls | light | reduced@1 | focus-under-ring | measure | radio seg-item selected | 0.72 |
| b | controls | light | reduced@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 104.7 |
| b | controls | light | reduced@1 | hover-tone-only | measure | tab tab selected | 98.2 |
| b | controls | light | reduced@1 | focus-under-ring | measure | tab tab selected | 0.87 |
| b | controls | light | reduced@1 | focus-under-ring | measure | tab tab plain | 0.82 |
| b | controls | light | reduced@1 | focus-under-ring | measure | option row plain | 0.94 |
| b | controls | light | reduced@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | reduced@1 | focus-under-ring | measure | option row selected | 0.94 |
| b | controls | light | reduced@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 98.2 |
| b | controls | light | reduced@1 | hover-tone-only | measure | link  plain | 98.2 |
| b | controls | light | reduced@1 | pressed-tone-only | measure | link  plain | 98.2 |
| b | controls | light | reduced@1 | focus-under-ring | measure | link  plain | 0.89 |
| b | controls | light | reduced@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | reduced@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | reduced@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| b | controls | light | reduced@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| b | controls | light | reduced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| b | controls | light | reduced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| b | controls | light | reduced@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| b | controls | light | reduced@1 | states-same-form | measure | tab selected rest / tab disabled rest | 98.2 |
| b | controls | light | reduced@1 | states-alike | measure | tab plain rest / tab disabled rest | 13.7 |
| b | controls | light | reduced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| b | controls | light | text200@1 | hover-tone-only | measure | button btn plain | 37.5 |
| b | controls | light | text200@1 | no-edge | measure | button btn.quiet plain |  |
| b | controls | light | text200@1 | hover-tone-only | measure | button btn.danger plain | 20.8 |
| b | controls | light | text200@1 | hover-tone-only | measure | button btn.icon-only plain | 37.5 |
| b | controls | light | text200@1 | same-lines | measure | radio opt.ring error focus+hover / focus+pressed | 79.8 |
| b | controls | light | text200@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.5 |
| b | controls | light | text200@1 | hover-tone-only | measure | checkbox opt.tick selected | 98.2 |
| b | controls | light | text200@1 | pressed-tone-only | measure | checkbox opt.tick selected | 98.2 |
| b | controls | light | text200@1 | hover-tone-only | measure | switch opt.switch plain | 36.8 |
| b | controls | light | text200@1 | no-edge | measure | switch opt.switch selected |  |
| b | controls | light | text200@1 | hover-tone-only | measure | field in plain | 37.5 |
| b | controls | light | text200@1 | no-edge | measure | field in readonly |  |
| b | controls | light | text200@1 | hover-silent | measure | field in readonly |  |
| b | controls | light | text200@1 | no-edge | measure | field in error+readonly |  |
| b | controls | light | text200@1 | hover-silent | measure | field in error+readonly |  |
| b | controls | light | text200@1 | hover-tone-only | measure | field area plain | 37.5 |
| b | controls | light | text200@1 | no-edge | measure | field area readonly |  |
| b | controls | light | text200@1 | hover-silent | measure | field area readonly |  |
| b | controls | light | text200@1 | no-edge | measure | field area error+readonly |  |
| b | controls | light | text200@1 | hover-silent | measure | field area error+readonly |  |
| b | controls | light | text200@1 | hover-tone-only | measure | select select plain | 91.8 |
| b | controls | light | text200@1 | focus-under-ring | measure | radio seg-item selected | 0.72 |
| b | controls | light | text200@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 104.7 |
| b | controls | light | text200@1 | hover-tone-only | measure | tab tab selected | 98.2 |
| b | controls | light | text200@1 | focus-under-ring | measure | tab tab selected | 0.93 |
| b | controls | light | text200@1 | focus-under-ring | measure | tab tab plain | 0.91 |
| b | controls | light | text200@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | text200@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 98.2 |
| b | controls | light | text200@1 | hover-tone-only | measure | link  plain | 98.2 |
| b | controls | light | text200@1 | pressed-tone-only | measure | link  plain | 98.2 |
| b | controls | light | text200@1 | focus-under-ring | measure | link  plain | 0.87 |
| b | controls | light | text200@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | text200@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| b | controls | light | text200@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| b | controls | light | text200@1 | states-same-form | measure | radio plain rest / radio disabled rest | 61.2 |
| b | controls | light | text200@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| b | controls | light | text200@1 | states-same-form | measure | radio disabled rest / radio selected rest | 98.2 |
| b | controls | light | text200@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| b | controls | light | text200@1 | states-same-form | measure | checkbox disabled rest / checkbox selected+disabled rest | 74.3 |
| b | controls | light | text200@1 | states-same-form | measure | checkbox error rest / checkbox selected+error rest | 104.7 |
| b | controls | light | text200@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| b | controls | light | text200@1 | states-same-form | measure | tab selected rest / tab disabled rest | 98.2 |
| b | controls | light | text200@1 | states-alike | measure | tab plain rest / tab disabled rest | 13.7 |
| b | controls | light | text200@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| b | controls-covers | dark | forced@1 | cut | measure | menu | 1 |
| b | controls-covers | dark | forced@1 | cut | measure | popover | 7 |
| b | controls-covers | dark | forced@1 | cut | measure | dialog | 2 |
| b | controls-covers | dark | normal@1 | cut | measure | menu | 1 |
| b | controls-covers | dark | normal@1 | cut | measure | popover | 7 |
| b | controls-covers | dark | normal@1 | cut | measure | dialog | 2 |
| b | controls-covers | light | forced@1 | cut | measure | menu | 1 |
| b | controls-covers | light | forced@1 | cut | measure | popover | 7 |
| b | controls-covers | light | forced@1 | cut | measure | dialog | 2 |
| b | controls-covers | light | normal@1 | cut | measure | menu | 1 |
| b | controls-covers | light | normal@1 | cut | measure | popover | 7 |
| b | controls-covers | light | normal@1 | cut | measure | dialog | 2 |
| b | dashboard | dark | normal@1 | target-under44 | adr | 1440x900 | 70: monad, Pipeline, Benchmarks, Releases, Updates, Search |
| b | dashboard | dark | normal@1 | target-under44 | adr | 390x844 | 70: monad, Pipeline, Benchmarks, Releases, Updates, Search |
| b | dashboard | dark | normal@1 | cut | measure | menu | 7 |
| b | dashboard | dark | normal@1 | cut | measure | dialog | 7 |
| b | dashboard | light | normal@1 | target-under44 | adr | 1440x900 | 70: monad, Pipeline, Benchmarks, Releases, Updates, Search |
| b | dashboard | light | normal@1 | target-under44 | adr | 390x844 | 70: monad, Pipeline, Benchmarks, Releases, Updates, Search |
| b | dashboard | light | normal@1 | cut | measure | menu | 7 |
| b | dashboard | light | normal@1 | cut | measure | dialog | 7 |
| b | dashboard | light | text200@1 | overflows | measure | 390x844 |  |
| b | dashboard | light | text200@1 | cut | measure | dialog | 6 |
| b | desktop | dark | forced@1 | target-under44 | adr | 1440x900 | 56: File, Edit, View, Token, Find a token, Light |
| b | desktop | dark | forced@1 | cut | measure | windows | 25 |
| b | desktop | dark | forced@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| b | desktop | dark | forced@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| b | desktop | dark | forced@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| b | desktop | dark | forced@1 | cut | measure | list | 2 |
| b | desktop | dark | normal@1 | target-under44 | adr | 1440x900 | 56: File, Edit, View, Token, Find a token, Light |
| b | desktop | dark | normal@1 | cover-under-45 | measure | windows #ramp | 51.2 |
| b | desktop | dark | normal@1 | cut | measure | windows | 25 |
| b | desktop | dark | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| b | desktop | dark | normal@1 | cut | measure | list | 2 |
| b | desktop | light | forced@1 | target-under44 | adr | 1440x900 | 56: File, Edit, View, Token, Find a token, Light |
| b | desktop | light | forced@1 | cut | measure | windows | 25 |
| b | desktop | light | forced@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| b | desktop | light | forced@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| b | desktop | light | forced@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| b | desktop | light | forced@1 | cut | measure | list | 2 |
| b | desktop | light | normal@1 | target-under44 | adr | 1440x900 | 56: File, Edit, View, Token, Find a token, Light |
| b | desktop | light | normal@1 | cover-under-45 | measure | windows #compare | 61.6 |
| b | desktop | light | normal@1 | cut | measure | windows | 25 |
| b | desktop | light | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| b | desktop | light | normal@1 | cut | measure | list | 2 |
| b | desktop | light | text200@1 | cut | measure | windows | 9 |
| b | desktop | light | text200@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| b | desktop | light | text200@1 | cut | measure | list | 1 |
| b | form | dark | forced@1 | cut | measure | list-on-dialog | 4 |
| b | form | dark | forced@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| b | form | dark | forced@1 | cut | measure | menu-on-dialog | 1 |
| b | form | dark | forced@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| b | form | dark | forced@1 | cut | measure | submenu | 1 |
| b | form | dark | forced@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| b | form | dark | normal@1 | cover-under-45 | measure | list-on-dialog #find-disk | 51.6 |
| b | form | dark | normal@1 | cut | measure | list-on-dialog | 4 |
| b | form | dark | normal@1 | cover-under-45 | measure | menu-on-dialog #find-disk | 51.6 |
| b | form | dark | normal@1 | cut | measure | menu-on-dialog | 1 |
| b | form | dark | normal@1 | cut | measure | submenu | 1 |
| b | form | dark | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| b | form | light | forced@1 | cut | measure | list-on-dialog | 4 |
| b | form | light | forced@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| b | form | light | forced@1 | cut | measure | menu-on-dialog | 1 |
| b | form | light | forced@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| b | form | light | forced@1 | cut | measure | submenu | 1 |
| b | form | light | forced@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| b | form | light | normal@1 | cover-under-45 | measure | list-on-dialog #find-disk | 49.9 |
| b | form | light | normal@1 | cut | measure | list-on-dialog | 4 |
| b | form | light | normal@1 | cover-under-45 | measure | menu-on-dialog #find-disk | 49.9 |
| b | form | light | normal@1 | cut | measure | menu-on-dialog | 1 |
| b | form | light | normal@1 | cut | measure | submenu | 1 |
| b | form | light | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| b | form | light | text200@1 | cut | measure | list-on-dialog | 4 |
| b | form | light | text200@1 | cut | measure | menu-on-dialog | 5 |
| b | form | light | text200@1 | cut | measure | submenu | 1 |
| b | form | light | text200@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| b | form-errors | dark | forced@1 | hover-silent | measure | link  plain |  |
| b | form-errors | dark | forced@1 | pressed-silent | measure | link  plain |  |
| b | form-errors | dark | forced@1 | no-edge | measure | field in readonly |  |
| b | form-errors | dark | forced@1 | hover-silent | measure | field in readonly |  |
| b | form-errors | dark | forced@1 | no-edge | measure | field in error+readonly |  |
| b | form-errors | dark | forced@1 | hover-silent | measure | field in error+readonly |  |
| b | form-errors | dark | forced@1 | no-edge | measure | button btn.quiet plain |  |
| b | form-errors | dark | forced@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 107.9 |
| b | form-errors | dark | forced@1 | focus-under-ring | measure | radio opt.ring selected | 0.78 |
| b | form-errors | dark | forced@1 | focus-under-ring | measure | radio opt.ring plain | 0.78 |
| b | form-errors | dark | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| b | form-errors | dark | forced@1 | states-same-form | measure | select plain rest / select disabled rest | 25.9 |
| b | form-errors | dark | forced@1 | states-same-form | measure | radio selected rest / radio plain rest | 107.9 |
| b | form-errors | dark | normal@1 | hover-silent | measure | link  plain |  |
| b | form-errors | dark | normal@1 | pressed-silent | measure | link  plain |  |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | button btn plain | 46.1 |
| b | form-errors | dark | normal@1 | no-edge | measure | field in readonly |  |
| b | form-errors | dark | normal@1 | hover-silent | measure | field in readonly |  |
| b | form-errors | dark | normal@1 | no-edge | measure | field in error+readonly |  |
| b | form-errors | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| b | form-errors | dark | normal@1 | no-edge | measure | button btn.quiet plain |  |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | field in plain | 46.1 |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | select select plain | 96.4 |
| b | form-errors | dark | normal@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 94.7 |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | radio seg-item plain | 50.8 |
| b | form-errors | dark | normal@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 46.1 |
| b | form-errors | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | radio opt.ring plain | 40.3 |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | field in.num plain | 46.1 |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | field area plain | 46.1 |
| b | form-errors | dark | normal@1 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| b | form-errors | dark | normal@1 | states-same-form | measure | radio selected rest / radio plain rest | 94.7 |
| b | form-errors | dark | normal@1 | states-same-form | measure | radio selected rest / radio plain hover | 94.7 |
| b | form-errors | light | forced@1 | hover-silent | measure | link  plain |  |
| b | form-errors | light | forced@1 | pressed-silent | measure | link  plain |  |
| b | form-errors | light | forced@1 | no-edge | measure | field in readonly |  |
| b | form-errors | light | forced@1 | hover-silent | measure | field in readonly |  |
| b | form-errors | light | forced@1 | no-edge | measure | field in error+readonly |  |
| b | form-errors | light | forced@1 | hover-silent | measure | field in error+readonly |  |
| b | form-errors | light | forced@1 | no-edge | measure | button btn.quiet plain |  |
| b | form-errors | light | forced@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 107.9 |
| b | form-errors | light | forced@1 | focus-lost | measure | button btn.first plain focus+hover+pressed |  |
| b | form-errors | light | forced@1 | states-alike | measure | select plain rest / select disabled rest | 0.0 |
| b | form-errors | light | forced@1 | states-same-form | measure | radio selected rest / radio plain rest | 107.9 |
| b | form-errors | light | normal@1 | hover-silent | measure | link  plain |  |
| b | form-errors | light | normal@1 | pressed-silent | measure | link  plain |  |
| b | form-errors | light | normal@1 | hover-tone-only | measure | button btn plain | 36.9 |
| b | form-errors | light | normal@1 | no-edge | measure | field in readonly |  |
| b | form-errors | light | normal@1 | hover-silent | measure | field in readonly |  |
| b | form-errors | light | normal@1 | no-edge | measure | field in error+readonly |  |
| b | form-errors | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| b | form-errors | light | normal@1 | no-edge | measure | button btn.quiet plain |  |
| b | form-errors | light | normal@1 | hover-tone-only | measure | field in plain | 36.5 |
| b | form-errors | light | normal@1 | hover-tone-only | measure | select select plain | 91.8 |
| b | form-errors | light | normal@1 | same-lines | measure | radio seg-item selected focus+hover / focus+pressed | 104.7 |
| b | form-errors | light | normal@1 | hover-tone-only | measure | radio seg-item plain | 39.4 |
| b | form-errors | light | normal@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 36.0 |
| b | form-errors | light | normal@1 | hover-tone-only | measure | radio opt.ring plain | 37.5 |
| b | form-errors | light | normal@1 | hover-tone-only | measure | field in.num plain | 36.5 |
| b | form-errors | light | normal@1 | hover-tone-only | measure | field area plain | 36.5 |
| b | form-errors | light | normal@1 | hover-tone-only | measure | button btn.danger plain | 20.0 |
| b | form-errors | light | normal@1 | states-same-form | measure | radio selected rest / radio plain rest | 104.7 |
| b | form-errors | light | normal@1 | states-same-form | measure | radio selected rest / radio plain hover | 104.7 |
| b | items | dark | forced@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| b | items | dark | forced@1 | no-edge | measure | menuitemcheckbox item selected |  |
| b | items | dark | forced@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.94 |
| b | items | dark | normal@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| b | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| b | items | dark | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.94 |
| b | items | light | forced@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| b | items | light | forced@1 | no-edge | measure | menuitemcheckbox item selected |  |
| b | items | light | forced@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.94 |
| b | items | light | normal@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| b | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| b | items | light | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.94 |
| b | landing | dark | normal@1 | target-under44 | adr | 1440x900 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| b | landing | dark | normal@1 | target-under44 | adr | 390x844 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| b | landing | light | normal@1 | target-under44 | adr | 1440x900 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| b | landing | light | normal@1 | target-under44 | adr | 390x844 | 4: monadOS, The network benchmark, The memory benchmark, The network benchmark |
| b | landing | light | text200@1 | overflows | measure | 390x844 |  |
| b | rows | dark | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 96.0 |
| b | rows | dark | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 96.0 |
| b | rows | light | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| b | rows | light | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 98.2 |
| b | settings | dark | forced@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| b | settings | dark | forced@1 | target-under44 | adr | 390x844 | 2: atlas, Find a setting |
| b | settings | dark | forced@1 | cut | measure | menu-on-dialog | 11 |
| b | settings | dark | forced@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| b | settings | dark | normal@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| b | settings | dark | normal@1 | target-under44 | adr | 390x844 | 2: atlas, Find a setting |
| b | settings | dark | normal@1 | cut | measure | menu-on-dialog | 11 |
| b | settings | light | forced@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| b | settings | light | forced@1 | target-under44 | adr | 390x844 | 2: atlas, Find a setting |
| b | settings | light | forced@1 | cut | measure | menu-on-dialog | 11 |
| b | settings | light | forced@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| b | settings | light | normal@1 | target-under44 | adr | 1440x900 | 2: atlas, Find a setting |
| b | settings | light | normal@1 | target-under44 | adr | 390x844 | 2: atlas, Find a setting |
| b | settings | light | normal@1 | cut | measure | menu-on-dialog | 11 |
| b | settings | light | text200@1 | overflows | measure | 390x844 |  |
| b | settings | light | text200@1 | cut | measure | menu-on-dialog | 8 |
| c | article | dark | normal@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| c | article | dark | normal@1 | target-under44 | adr | 1440x900 | 5: Search the guides, When a disk comes back, monad.disks.server.stick, Note 1, Note 2 |
| c | article | dark | normal@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| c | article | dark | normal@1 | target-under44 | adr | 390x844 | 3: Search the guides, Note 1, Note 2 |
| c | article | light | normal@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| c | article | light | normal@1 | target-under44 | adr | 1440x900 | 5: Search the guides, When a disk comes back, monad.disks.server.stick, Note 1, Note 2 |
| c | article | light | normal@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| c | article | light | normal@1 | target-under44 | adr | 390x844 | 3: Search the guides, Note 1, Note 2 |
| c | article | light | text200@1 | target-under24 | measure | 1440x900 | 2: Note 1, Note 2 |
| c | article | light | text200@1 | target-under44 | adr | 1440x900 | 2: Note 1, Note 2 |
| c | article | light | text200@1 | target-under24 | measure | 390x844 | 2: Note 1, Note 2 |
| c | article | light | text200@1 | target-under44 | adr | 390x844 | 2: Note 1, Note 2 |
| c | benchmark | dark | normal@1 | target-under44 | adr | 1440x900 | 1: Measure |
| c | benchmark | dark | normal@1 | target-under44 | adr | 390x844 | 1: Measure |
| c | benchmark | dark | normal@1 | blanked | measure | list | 24 |
| c | benchmark | light | normal@1 | target-under44 | adr | 1440x900 | 1: Measure |
| c | benchmark | light | normal@1 | target-under44 | adr | 390x844 | 1: Measure |
| c | benchmark | light | normal@1 | blanked | measure | list | 24 |
| c | benchmark | light | text200@1 | blanked | measure | list | 20 |
| c | controls | dark | forced@1 | same-lines | measure | button btn plain focus+hover / pressed | 57.3 |
| c | controls | dark | forced@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 57.3 |
| c | controls | dark | forced@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 57.3 |
| c | controls | dark | forced@1 | focus-under-ring | measure | radio opt.ring plain | 0.78 |
| c | controls | dark | forced@1 | hover-tone-only | measure | radio opt.ring error | 52.5 |
| c | controls | dark | forced@1 | hover-tone-only | measure | radio opt.ring selected | 52.7 |
| c | controls | dark | forced@1 | pressed-tone-only | measure | radio opt.ring selected | 52.7 |
| c | controls | dark | forced@1 | pressed-is-hover | measure | radio opt.ring selected |  |
| c | controls | dark | forced@1 | hover-tone-only | measure | radio opt.ring selected+error | 52.0 |
| c | controls | dark | forced@1 | pressed-tone-only | measure | radio opt.ring selected+error | 52.0 |
| c | controls | dark | forced@1 | pressed-is-hover | measure | radio opt.ring selected+error |  |
| c | controls | dark | forced@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 57.3 |
| c | controls | dark | forced@1 | hover-tone-only | measure | checkbox opt.tick error | 51.7 |
| c | controls | dark | forced@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 57.3 |
| c | controls | dark | forced@1 | pressed-is-hover | measure | checkbox opt.tick selected |  |
| c | controls | dark | forced@1 | hover-tone-only | measure | checkbox opt.tick selected+error | 51.7 |
| c | controls | dark | forced@1 | pressed-tone-only | measure | checkbox opt.tick selected+error | 51.7 |
| c | controls | dark | forced@1 | pressed-is-hover | measure | checkbox opt.tick selected+error |  |
| c | controls | dark | forced@1 | same-lines | measure | switch opt.switch plain hover / pressed | 107.9 |
| c | controls | dark | forced@1 | same-lines | measure | switch opt.switch error hover / pressed | 107.9 |
| c | controls | dark | forced@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | dark | forced@1 | pressed-is-hover | measure | switch opt.switch selected+error |  |
| c | controls | dark | forced@1 | hover-tone-only | measure | field in error | 51.7 |
| c | controls | dark | forced@1 | hover-tone-only | measure | field in error+readonly | 51.7 |
| c | controls | dark | forced@1 | hover-tone-only | measure | field area error | 51.7 |
| c | controls | dark | forced@1 | hover-tone-only | measure | field area error+readonly | 51.7 |
| c | controls | dark | forced@1 | hover-tone-only | measure | select select error | 107.9 |
| c | controls | dark | forced@1 | focus-tone-only | measure | radio seg-item selected | 107.9 |
| c | controls | dark | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c | controls | dark | forced@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 107.9 |
| c | controls | dark | forced@1 | no-edge | measure | radio seg-item plain |  |
| c | controls | dark | forced@1 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c | controls | dark | forced@1 | same-lines | measure | radio seg-item disabled hover / pressed | 107.9 |
| c | controls | dark | forced@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | dark | forced@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 107.9 |
| c | controls | dark | forced@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 107.9 |
| c | controls | dark | forced@1 | same-lines | measure | tab tab disabled hover / pressed | 80.9 |
| c | controls | dark | forced@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 107.9 |
| c | controls | dark | forced@1 | same-lines | measure | option row selected hover / pressed | 107.9 |
| c | controls | dark | forced@1 | hover-silent | measure | link  plain |  |
| c | controls | dark | forced@1 | pressed-silent | measure | link  plain |  |
| c | controls | dark | forced@1 | focus-under-ring | measure | link  plain | 0.91 |
| c | controls | dark | forced@1 | hover-silent | measure | link link-alone plain |  |
| c | controls | dark | forced@1 | pressed-silent | measure | link link-alone plain |  |
| c | controls | dark | forced@1 | states-same-form | measure | radio plain rest / radio disabled rest | 92.3 |
| c | controls | dark | forced@1 | states-same-form | measure | radio plain hover / radio error rest | 58.2 |
| c | controls | dark | forced@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 107.9 |
| c | controls | dark | forced@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 107.9 |
| c | controls | dark | forced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 107.9 |
| c | controls | dark | forced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 107.9 |
| c | controls | dark | forced@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 51.7 |
| c | controls | dark | forced@1 | state-lost | measure | checkbox plain hover / checkbox error hover | 0 |
| c | controls | dark | forced@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c | controls | dark | forced@1 | state-lost | measure | switch plain hover / switch error hover | 0 |
| c | controls | dark | forced@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c | controls | dark | forced@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | dark | forced@1 | states-same-form | measure | field plain hover / field error rest | 51.7 |
| c | controls | dark | forced@1 | state-lost | measure | field plain hover / field error hover | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | dark | forced@1 | states-same-form | measure | field plain hover / field error+readonly rest | 51.7 |
| c | controls | dark | forced@1 | state-lost | measure | field plain hover / field error+readonly hover | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | dark | forced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | dark | forced@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | dark | forced@1 | states-same-form | measure | field plain hover / field error rest | 51.7 |
| c | controls | dark | forced@1 | state-lost | measure | field plain hover / field error hover | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | dark | forced@1 | states-same-form | measure | field plain hover / field error+readonly rest | 51.7 |
| c | controls | dark | forced@1 | state-lost | measure | field plain hover / field error+readonly hover | 0.0 |
| c | controls | dark | forced@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | dark | forced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | dark | forced@1 | states-same-form | measure | select plain hover / select error rest | 51.7 |
| c | controls | dark | forced@1 | state-lost | measure | select plain hover / select error hover | 0.0 |
| c | controls | dark | forced@1 | states-same-form | measure | tab selected rest / tab plain rest | 107.9 |
| c | controls | dark | forced@1 | states-same-form | measure | option plain rest / option selected rest | 107.9 |
| c | controls | dark | forced@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 107.9 |
| c | controls | dark | forced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 107.9 |
| c | controls | dark | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1 | same-lines | measure | button btn.first plain hover / focus | 96.0 |
| c | controls | dark | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1 | same-lines | measure | button btn.danger.first plain hover / focus | 96.0 |
| c | controls | dark | normal@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| c | controls | dark | normal@1 | hover-silent | measure | radio opt.ring error |  |
| c | controls | dark | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | dark | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | dark | normal@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | dark | normal@1 | pressed-tone-only | measure | radio opt.ring selected+error | 21.6 |
| c | controls | dark | normal@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 21.6 |
| c | controls | dark | normal@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 94.7 |
| c | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | dark | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 94.7 |
| c | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | dark | normal@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | dark | normal@1 | same-lines | measure | switch opt.switch plain hover / pressed | 94.7 |
| c | controls | dark | normal@1 | hover-silent | measure | switch opt.switch error |  |
| c | controls | dark | normal@1 | same-lines | measure | switch opt.switch error hover / pressed | 94.7 |
| c | controls | dark | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | dark | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 96.0 |
| c | controls | dark | normal@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | dark | normal@1 | hover-silent | measure | field in error |  |
| c | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| c | controls | dark | normal@1 | hover-silent | measure | field area error |  |
| c | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| c | controls | dark | normal@1 | hover-tone-only | measure | select select error | 94.7 |
| c | controls | dark | normal@1 | focus-tone-only | measure | radio seg-item selected | 96.0 |
| c | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c | controls | dark | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1 | no-edge | measure | radio seg-item plain |  |
| c | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.71 |
| c | controls | dark | normal@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | dark | normal@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 94.7 |
| c | controls | dark | normal@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 94.7 |
| c | controls | dark | normal@1 | same-lines | measure | tab tab disabled hover / pressed | 96.0 |
| c | controls | dark | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 96.0 |
| c | controls | dark | normal@1 | same-lines | measure | option row selected hover / pressed | 94.7 |
| c | controls | dark | normal@1 | hover-silent | measure | link  plain |  |
| c | controls | dark | normal@1 | pressed-silent | measure | link  plain |  |
| c | controls | dark | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c | controls | dark | normal@1 | hover-silent | measure | link link-alone plain |  |
| c | controls | dark | normal@1 | pressed-silent | measure | link link-alone plain |  |
| c | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio disabled rest | 44.5 |
| c | controls | dark | normal@1 | states-same-form | measure | radio plain hover / radio error rest | 21.6 |
| c | controls | dark | normal@1 | state-lost | measure | radio plain pressed / radio error pressed | 12.9 |
| c | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 60.7 |
| c | controls | dark | normal@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 94.7 |
| c | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| c | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| c | controls | dark | normal@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 21.6 |
| c | controls | dark | normal@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c | controls | dark | normal@1 | states-same-form | measure | switch plain hover / switch error rest | 21.6 |
| c | controls | dark | normal@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c | controls | dark | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | dark | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | dark | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error rest | 21.6 |
| c | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 21.6 |
| c | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | dark | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | dark | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | dark | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | dark | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error rest | 21.6 |
| c | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 21.6 |
| c | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | dark | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | dark | normal@1 | states-same-form | measure | select plain hover / select error rest | 21.6 |
| c | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 50.1 |
| c | controls | dark | normal@1 | states-same-form | measure | option plain rest / option selected rest | 50.1 |
| c | controls | dark | normal@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 50.1 |
| c | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 50.2 |
| c | controls | dark | normal@1.5 | shift | measure | button btn plain hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn plain focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn plain pressed | size 0.67 |
| c | controls | dark | normal@1.5 | same-lines | measure | button btn plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.first plain hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.first plain focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.first plain pressed | size 0.67 |
| c | controls | dark | normal@1.5 | same-lines | measure | button btn.first plain hover / focus | 96.0 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.quiet plain pressed | size 0.67 |
| c | controls | dark | normal@1.5 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.danger plain hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.danger plain focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.danger plain pressed | size 0.67 |
| c | controls | dark | normal@1.5 | same-lines | measure | button btn.danger plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.danger.first plain hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.danger.first plain focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | button btn.danger.first plain pressed | size 0.67 |
| c | controls | dark | normal@1.5 | same-lines | measure | button btn.danger.first plain hover / focus | 96.0 |
| c | controls | dark | normal@1.5 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1.5 | edge-under-45 | adr | radio opt.ring plain | 31.7 |
| c | controls | dark | normal@1.5 | hover-silent | measure | radio opt.ring error |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | dark | normal@1.5 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | dark | normal@1.5 | pressed-tone-only | measure | radio opt.ring selected+error | 21.6 |
| c | controls | dark | normal@1.5 | same-lines | measure | radio opt.ring selected+error hover / pressed | 21.6 |
| c | controls | dark | normal@1.5 | same-lines | measure | checkbox opt.tick plain hover / pressed | 94.7 |
| c | controls | dark | normal@1.5 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | dark | normal@1.5 | same-lines | measure | checkbox opt.tick error hover / pressed | 94.7 |
| c | controls | dark | normal@1.5 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | dark | normal@1.5 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | switch opt.switch error |  |
| c | controls | dark | normal@1.5 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | field in error |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | field in error+readonly |  |
| c | controls | dark | normal@1.5 | shift | measure | field area plain hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area plain focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area plain pressed | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area readonly hover | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area readonly hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area readonly focus+hover | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area readonly focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area readonly pressed | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | field area readonly pressed | size 0.67 |
| c | controls | dark | normal@1.5 | hover-silent | measure | field area error |  |
| c | controls | dark | normal@1.5 | hover-silent | measure | field area error+readonly |  |
| c | controls | dark | normal@1.5 | hover-tone-only | measure | select select error | 94.7 |
| c | controls | dark | normal@1.5 | no-edge | measure | radio seg-item selected |  |
| c | controls | dark | normal@1.5 | focus-tone-only | measure | radio seg-item selected | 96.0 |
| c | controls | dark | normal@1.5 | focus-under-ring | measure | radio seg-item selected | 0.55 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item selected hover | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item selected hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item selected focus+hover | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item selected focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item selected pressed | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item selected pressed | size 0.67 |
| c | controls | dark | normal@1.5 | same-lines | measure | radio seg-item selected focus+hover / pressed | 96.0 |
| c | controls | dark | normal@1.5 | no-edge | measure | radio seg-item plain |  |
| c | controls | dark | normal@1.5 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item plain hover | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item plain hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item plain focus+hover | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item plain focus+hover | size 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item plain pressed | neighbours 0.67 |
| c | controls | dark | normal@1.5 | shift | measure | radio seg-item plain pressed | size 0.67 |
| c | controls | dark | normal@1.5 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | dark | normal@1.5 | same-lines | measure | tab tab disabled hover / pressed | 96.0 |
| c | controls | dark | normal@1.5 | same-lines | measure | option row selected hover / pressed | 94.7 |
| c | controls | dark | normal@1.5 | hover-silent | measure | link  plain |  |
| c | controls | dark | normal@1.5 | pressed-silent | measure | link  plain |  |
| c | controls | dark | normal@1.5 | focus-under-ring | measure | link  plain | 0.92 |
| c | controls | dark | normal@1.5 | hover-silent | measure | link link-alone plain |  |
| c | controls | dark | normal@1.5 | pressed-silent | measure | link link-alone plain |  |
| c | controls | dark | normal@2 | same-lines | measure | button btn plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@2 | same-lines | measure | button btn.first plain hover / focus | 96.0 |
| c | controls | dark | normal@2 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@2 | same-lines | measure | button btn.danger plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@2 | same-lines | measure | button btn.danger.first plain hover / focus | 96.0 |
| c | controls | dark | normal@2 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 96.0 |
| c | controls | dark | normal@2 | same-lines | measure | radio opt.ring plain hover / pressed | 94.7 |
| c | controls | dark | normal@2 | hover-silent | measure | radio opt.ring error |  |
| c | controls | dark | normal@2 | same-lines | measure | radio opt.ring error hover / pressed | 94.7 |
| c | controls | dark | normal@2 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | dark | normal@2 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | dark | normal@2 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | dark | normal@2 | pressed-tone-only | measure | radio opt.ring selected+error | 21.6 |
| c | controls | dark | normal@2 | same-lines | measure | radio opt.ring selected+error hover / pressed | 21.6 |
| c | controls | dark | normal@2 | same-lines | measure | checkbox opt.tick plain hover / pressed | 94.7 |
| c | controls | dark | normal@2 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | dark | normal@2 | same-lines | measure | checkbox opt.tick error hover / pressed | 94.7 |
| c | controls | dark | normal@2 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | dark | normal@2 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | dark | normal@2 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | dark | normal@2 | hover-silent | measure | switch opt.switch error |  |
| c | controls | dark | normal@2 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | dark | normal@2 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | dark | normal@2 | hover-silent | measure | field in error |  |
| c | controls | dark | normal@2 | hover-silent | measure | field in error+readonly |  |
| c | controls | dark | normal@2 | hover-silent | measure | field area error |  |
| c | controls | dark | normal@2 | hover-silent | measure | field area error+readonly |  |
| c | controls | dark | normal@2 | hover-tone-only | measure | select select error | 94.7 |
| c | controls | dark | normal@2 | focus-tone-only | measure | radio seg-item selected | 96.0 |
| c | controls | dark | normal@2 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c | controls | dark | normal@2 | same-lines | measure | radio seg-item selected focus+hover / pressed | 96.0 |
| c | controls | dark | normal@2 | edge-under-45 | adr | radio seg-item plain | 41.9 |
| c | controls | dark | normal@2 | focus-under-ring | measure | radio seg-item plain | 0.71 |
| c | controls | dark | normal@2 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | dark | normal@2 | same-lines | measure | tab tab disabled hover / pressed | 96.0 |
| c | controls | dark | normal@2 | same-lines | measure | option row selected hover / pressed | 94.7 |
| c | controls | dark | normal@2 | hover-silent | measure | link  plain |  |
| c | controls | dark | normal@2 | pressed-silent | measure | link  plain |  |
| c | controls | dark | normal@2 | focus-under-ring | measure | link  plain | 0.91 |
| c | controls | dark | normal@2 | hover-silent | measure | link link-alone plain |  |
| c | controls | dark | normal@2 | pressed-silent | measure | link link-alone plain |  |
| c | controls | light | forced@1 | same-lines | measure | button btn plain focus+hover / pressed | 99.7 |
| c | controls | light | forced@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 99.7 |
| c | controls | light | forced@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 99.7 |
| c | controls | light | forced@1 | hover-tone-only | measure | radio opt.ring error | 16.8 |
| c | controls | light | forced@1 | hover-tone-only | measure | radio opt.ring selected | 17.4 |
| c | controls | light | forced@1 | pressed-tone-only | measure | radio opt.ring selected | 17.4 |
| c | controls | light | forced@1 | pressed-is-hover | measure | radio opt.ring selected |  |
| c | controls | light | forced@1 | hover-tone-only | measure | radio opt.ring selected+error | 17.4 |
| c | controls | light | forced@1 | pressed-tone-only | measure | radio opt.ring selected+error | 17.4 |
| c | controls | light | forced@1 | pressed-is-hover | measure | radio opt.ring selected+error |  |
| c | controls | light | forced@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 99.7 |
| c | controls | light | forced@1 | hover-hue-only | measure | checkbox opt.tick error | 8.0 |
| c | controls | light | forced@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 99.7 |
| c | controls | light | forced@1 | pressed-is-hover | measure | checkbox opt.tick selected |  |
| c | controls | light | forced@1 | hover-hue-only | measure | checkbox opt.tick selected+error | 8.0 |
| c | controls | light | forced@1 | pressed-hue-only | measure | checkbox opt.tick selected+error | 8.0 |
| c | controls | light | forced@1 | pressed-is-hover | measure | checkbox opt.tick selected+error |  |
| c | controls | light | forced@1 | same-lines | measure | switch opt.switch plain hover / pressed | 107.9 |
| c | controls | light | forced@1 | hover-hue-only | measure | switch opt.switch error | 8.0 |
| c | controls | light | forced@1 | same-lines | measure | switch opt.switch error hover / pressed | 107.9 |
| c | controls | light | forced@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | light | forced@1 | hover-hue-only | measure | switch opt.switch selected+error | 8.0 |
| c | controls | light | forced@1 | pressed-hue-only | measure | switch opt.switch selected+error | 8.0 |
| c | controls | light | forced@1 | pressed-is-hover | measure | switch opt.switch selected+error |  |
| c | controls | light | forced@1 | hover-hue-only | measure | field in error | 8.0 |
| c | controls | light | forced@1 | hover-hue-only | measure | field in error+readonly | 8.0 |
| c | controls | light | forced@1 | hover-hue-only | measure | field area error | 8.0 |
| c | controls | light | forced@1 | hover-hue-only | measure | field area error+readonly | 8.0 |
| c | controls | light | forced@1 | hover-tone-only | measure | select select error | 107.9 |
| c | controls | light | forced@1 | focus-tone-only | measure | radio seg-item selected | 107.9 |
| c | controls | light | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c | controls | light | forced@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 107.9 |
| c | controls | light | forced@1 | no-edge | measure | radio seg-item plain |  |
| c | controls | light | forced@1 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c | controls | light | forced@1 | same-lines | measure | radio seg-item disabled hover / pressed | 107.9 |
| c | controls | light | forced@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | light | forced@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 107.9 |
| c | controls | light | forced@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 107.9 |
| c | controls | light | forced@1 | same-lines | measure | tab tab disabled hover / pressed | 102.2 |
| c | controls | light | forced@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 107.9 |
| c | controls | light | forced@1 | same-lines | measure | option row selected hover / pressed | 107.9 |
| c | controls | light | forced@1 | hover-silent | measure | link  plain |  |
| c | controls | light | forced@1 | pressed-silent | measure | link  plain |  |
| c | controls | light | forced@1 | focus-under-ring | measure | link  plain | 0.91 |
| c | controls | light | forced@1 | hover-silent | measure | link link-alone plain |  |
| c | controls | light | forced@1 | pressed-silent | measure | link link-alone plain |  |
| c | controls | light | forced@1 | states-same-form | measure | radio plain rest / radio disabled rest | 106.8 |
| c | controls | light | forced@1 | states-same-form | measure | radio plain hover / radio error rest | 25.2 |
| c | controls | light | forced@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 107.9 |
| c | controls | light | forced@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 107.9 |
| c | controls | light | forced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 107.9 |
| c | controls | light | forced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 107.9 |
| c | controls | light | forced@1 | states-alike | measure | checkbox plain hover / checkbox error rest | 8.0 |
| c | controls | light | forced@1 | state-lost | measure | checkbox plain hover / checkbox error hover | 0 |
| c | controls | light | forced@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c | controls | light | forced@1 | state-lost | measure | switch plain hover / switch error hover | 0 |
| c | controls | light | forced@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c | controls | light | forced@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | field plain hover / field error rest | 8.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain hover / field error hover | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | field plain hover / field error+readonly rest | 8.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain hover / field error+readonly hover | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | field plain hover / field error rest | 8.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain hover / field error hover | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | field plain hover / field error+readonly rest | 8.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain hover / field error+readonly hover | 0.0 |
| c | controls | light | forced@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | forced@1 | states-alike | measure | select plain hover / select error rest | 8.0 |
| c | controls | light | forced@1 | state-lost | measure | select plain hover / select error hover | 0.0 |
| c | controls | light | forced@1 | states-same-form | measure | tab selected rest / tab plain rest | 107.9 |
| c | controls | light | forced@1 | states-same-form | measure | option plain rest / option selected rest | 107.9 |
| c | controls | light | forced@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 107.9 |
| c | controls | light | forced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 107.9 |
| c | controls | light | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c | controls | light | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1 | same-lines | measure | button btn.danger.first plain hover / focus | 98.2 |
| c | controls | light | normal@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1 | hover-silent | measure | radio opt.ring error |  |
| c | controls | light | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | light | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | light | normal@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | light | normal@1 | pressed-tone-only | measure | radio opt.ring selected+error | 20.2 |
| c | controls | light | normal@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 20.2 |
| c | controls | light | normal@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 104.7 |
| c | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | light | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 104.7 |
| c | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | normal@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | light | normal@1 | same-lines | measure | switch opt.switch plain hover / pressed | 104.7 |
| c | controls | light | normal@1 | hover-silent | measure | switch opt.switch error |  |
| c | controls | light | normal@1 | same-lines | measure | switch opt.switch error hover / pressed | 104.7 |
| c | controls | light | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | light | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 104.7 |
| c | controls | light | normal@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | light | normal@1 | hover-silent | measure | field in error |  |
| c | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| c | controls | light | normal@1 | hover-silent | measure | field area error |  |
| c | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| c | controls | light | normal@1 | hover-tone-only | measure | select select error | 104.7 |
| c | controls | light | normal@1 | focus-tone-only | measure | radio seg-item selected | 98.2 |
| c | controls | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c | controls | light | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c | controls | light | normal@1 | no-edge | measure | radio seg-item plain |  |
| c | controls | light | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c | controls | light | normal@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | light | normal@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 104.7 |
| c | controls | light | normal@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 104.7 |
| c | controls | light | normal@1 | same-lines | measure | tab tab disabled hover / pressed | 98.2 |
| c | controls | light | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| c | controls | light | normal@1 | same-lines | measure | option row selected hover / pressed | 104.7 |
| c | controls | light | normal@1 | hover-silent | measure | link  plain |  |
| c | controls | light | normal@1 | pressed-silent | measure | link  plain |  |
| c | controls | light | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c | controls | light | normal@1 | hover-silent | measure | link link-alone plain |  |
| c | controls | light | normal@1 | pressed-silent | measure | link link-alone plain |  |
| c | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio disabled rest | 58.3 |
| c | controls | light | normal@1 | states-same-form | measure | radio plain hover / radio error rest | 20.9 |
| c | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 80.8 |
| c | controls | light | normal@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 104.7 |
| c | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| c | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c | controls | light | normal@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 18.3 |
| c | controls | light | normal@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c | controls | light | normal@1 | states-same-form | measure | switch plain hover / switch error rest | 18.3 |
| c | controls | light | normal@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c | controls | light | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | normal@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c | controls | light | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c | controls | light | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | normal@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c | controls | light | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c | controls | light | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | normal@1 | states-same-form | measure | select plain hover / select error rest | 18.3 |
| c | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| c | controls | light | normal@1 | states-same-form | measure | option plain rest / option selected rest | 98.2 |
| c | controls | light | normal@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 98.2 |
| c | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 104.7 |
| c | controls | light | normal@1.5 | shift | measure | button btn plain hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn plain focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn plain pressed | size 0.67 |
| c | controls | light | normal@1.5 | same-lines | measure | button btn plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | shift | measure | button btn.first plain hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.first plain focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.first plain pressed | size 0.67 |
| c | controls | light | normal@1.5 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c | controls | light | normal@1.5 | shift | measure | button btn.quiet plain hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.quiet plain focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.quiet plain pressed | size 0.67 |
| c | controls | light | normal@1.5 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | shift | measure | button btn.danger plain hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.danger plain focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.danger plain pressed | size 0.67 |
| c | controls | light | normal@1.5 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | shift | measure | button btn.danger.first plain hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.danger.first plain focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | button btn.danger.first plain pressed | size 0.67 |
| c | controls | light | normal@1.5 | same-lines | measure | button btn.danger.first plain hover / focus | 98.2 |
| c | controls | light | normal@1.5 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | edge-under-45 | adr | radio opt.ring plain | 44.6 |
| c | controls | light | normal@1.5 | hover-silent | measure | radio opt.ring error |  |
| c | controls | light | normal@1.5 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | light | normal@1.5 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | light | normal@1.5 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | light | normal@1.5 | pressed-tone-only | measure | radio opt.ring selected+error | 20.2 |
| c | controls | light | normal@1.5 | same-lines | measure | radio opt.ring selected+error hover / pressed | 20.2 |
| c | controls | light | normal@1.5 | same-lines | measure | checkbox opt.tick plain hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | light | normal@1.5 | same-lines | measure | checkbox opt.tick error hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | normal@1.5 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | normal@1.5 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | light | normal@1.5 | hover-silent | measure | switch opt.switch error |  |
| c | controls | light | normal@1.5 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | light | normal@1.5 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | light | normal@1.5 | hover-silent | measure | field in error |  |
| c | controls | light | normal@1.5 | hover-silent | measure | field in error+readonly |  |
| c | controls | light | normal@1.5 | shift | measure | field area plain hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area plain focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area plain pressed | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area readonly hover | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area readonly hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area readonly focus+hover | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area readonly focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area readonly pressed | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | field area readonly pressed | size 0.67 |
| c | controls | light | normal@1.5 | hover-silent | measure | field area error |  |
| c | controls | light | normal@1.5 | hover-silent | measure | field area error+readonly |  |
| c | controls | light | normal@1.5 | hover-tone-only | measure | select select error | 104.7 |
| c | controls | light | normal@1.5 | no-edge | measure | radio seg-item selected |  |
| c | controls | light | normal@1.5 | focus-tone-only | measure | radio seg-item selected | 98.2 |
| c | controls | light | normal@1.5 | focus-under-ring | measure | radio seg-item selected | 0.55 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item selected hover | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item selected hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item selected focus+hover | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item selected focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item selected pressed | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item selected pressed | size 0.67 |
| c | controls | light | normal@1.5 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | no-edge | measure | radio seg-item plain |  |
| c | controls | light | normal@1.5 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item plain hover | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item plain hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item plain focus+hover | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item plain focus+hover | size 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item plain pressed | neighbours 0.67 |
| c | controls | light | normal@1.5 | shift | measure | radio seg-item plain pressed | size 0.67 |
| c | controls | light | normal@1.5 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | light | normal@1.5 | same-lines | measure | tab tab disabled hover / pressed | 98.2 |
| c | controls | light | normal@1.5 | same-lines | measure | option row selected hover / pressed | 104.7 |
| c | controls | light | normal@1.5 | hover-silent | measure | link  plain |  |
| c | controls | light | normal@1.5 | pressed-silent | measure | link  plain |  |
| c | controls | light | normal@1.5 | focus-under-ring | measure | link  plain | 0.92 |
| c | controls | light | normal@1.5 | hover-silent | measure | link link-alone plain |  |
| c | controls | light | normal@1.5 | pressed-silent | measure | link link-alone plain |  |
| c | controls | light | normal@2 | same-lines | measure | button btn plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@2 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c | controls | light | normal@2 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@2 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@2 | same-lines | measure | button btn.danger.first plain hover / focus | 98.2 |
| c | controls | light | normal@2 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 104.7 |
| c | controls | light | normal@2 | same-lines | measure | radio opt.ring plain hover / pressed | 104.7 |
| c | controls | light | normal@2 | hover-silent | measure | radio opt.ring error |  |
| c | controls | light | normal@2 | same-lines | measure | radio opt.ring error hover / pressed | 104.7 |
| c | controls | light | normal@2 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | light | normal@2 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | light | normal@2 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | light | normal@2 | pressed-tone-only | measure | radio opt.ring selected+error | 20.1 |
| c | controls | light | normal@2 | same-lines | measure | radio opt.ring selected+error hover / pressed | 20.1 |
| c | controls | light | normal@2 | same-lines | measure | checkbox opt.tick plain hover / pressed | 104.7 |
| c | controls | light | normal@2 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | light | normal@2 | same-lines | measure | checkbox opt.tick error hover / pressed | 104.7 |
| c | controls | light | normal@2 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | normal@2 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | normal@2 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | light | normal@2 | hover-silent | measure | switch opt.switch error |  |
| c | controls | light | normal@2 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | light | normal@2 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | light | normal@2 | hover-silent | measure | field in error |  |
| c | controls | light | normal@2 | hover-silent | measure | field in error+readonly |  |
| c | controls | light | normal@2 | hover-silent | measure | field area error |  |
| c | controls | light | normal@2 | hover-silent | measure | field area error+readonly |  |
| c | controls | light | normal@2 | hover-tone-only | measure | select select error | 104.7 |
| c | controls | light | normal@2 | focus-tone-only | measure | radio seg-item selected | 98.2 |
| c | controls | light | normal@2 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c | controls | light | normal@2 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c | controls | light | normal@2 | edge-under-45 | adr | radio seg-item plain | 33.9 |
| c | controls | light | normal@2 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c | controls | light | normal@2 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | light | normal@2 | same-lines | measure | tab tab disabled hover / pressed | 98.2 |
| c | controls | light | normal@2 | same-lines | measure | option row selected hover / pressed | 104.7 |
| c | controls | light | normal@2 | hover-silent | measure | link  plain |  |
| c | controls | light | normal@2 | pressed-silent | measure | link  plain |  |
| c | controls | light | normal@2 | focus-under-ring | measure | link  plain | 0.91 |
| c | controls | light | normal@2 | hover-silent | measure | link link-alone plain |  |
| c | controls | light | normal@2 | pressed-silent | measure | link link-alone plain |  |
| c | controls | light | reduced@1 | same-lines | measure | button btn plain focus+hover / pressed | 104.7 |
| c | controls | light | reduced@1 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c | controls | light | reduced@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 104.7 |
| c | controls | light | reduced@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c | controls | light | reduced@1 | same-lines | measure | button btn.danger.first plain hover / focus | 98.2 |
| c | controls | light | reduced@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 104.7 |
| c | controls | light | reduced@1 | hover-silent | measure | radio opt.ring error |  |
| c | controls | light | reduced@1 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | light | reduced@1 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | light | reduced@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | light | reduced@1 | pressed-tone-only | measure | radio opt.ring selected+error | 20.2 |
| c | controls | light | reduced@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 20.2 |
| c | controls | light | reduced@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 104.7 |
| c | controls | light | reduced@1 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | light | reduced@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 104.7 |
| c | controls | light | reduced@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | reduced@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | reduced@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | light | reduced@1 | same-lines | measure | switch opt.switch plain hover / pressed | 104.7 |
| c | controls | light | reduced@1 | hover-silent | measure | switch opt.switch error |  |
| c | controls | light | reduced@1 | same-lines | measure | switch opt.switch error hover / pressed | 104.7 |
| c | controls | light | reduced@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | light | reduced@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 104.7 |
| c | controls | light | reduced@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | light | reduced@1 | hover-silent | measure | field in error |  |
| c | controls | light | reduced@1 | hover-silent | measure | field in error+readonly |  |
| c | controls | light | reduced@1 | hover-silent | measure | field area error |  |
| c | controls | light | reduced@1 | hover-silent | measure | field area error+readonly |  |
| c | controls | light | reduced@1 | hover-tone-only | measure | select select error | 104.7 |
| c | controls | light | reduced@1 | focus-tone-only | measure | radio seg-item selected | 98.2 |
| c | controls | light | reduced@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c | controls | light | reduced@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c | controls | light | reduced@1 | no-edge | measure | radio seg-item plain |  |
| c | controls | light | reduced@1 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c | controls | light | reduced@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c | controls | light | reduced@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 104.7 |
| c | controls | light | reduced@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 104.7 |
| c | controls | light | reduced@1 | same-lines | measure | tab tab disabled hover / pressed | 98.2 |
| c | controls | light | reduced@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| c | controls | light | reduced@1 | same-lines | measure | option row selected hover / pressed | 104.7 |
| c | controls | light | reduced@1 | hover-silent | measure | link  plain |  |
| c | controls | light | reduced@1 | pressed-silent | measure | link  plain |  |
| c | controls | light | reduced@1 | focus-under-ring | measure | link  plain | 0.91 |
| c | controls | light | reduced@1 | hover-silent | measure | link link-alone plain |  |
| c | controls | light | reduced@1 | pressed-silent | measure | link link-alone plain |  |
| c | controls | light | reduced@1 | states-same-form | measure | radio plain rest / radio disabled rest | 58.3 |
| c | controls | light | reduced@1 | states-same-form | measure | radio plain hover / radio error rest | 20.9 |
| c | controls | light | reduced@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 80.8 |
| c | controls | light | reduced@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 104.7 |
| c | controls | light | reduced@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| c | controls | light | reduced@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c | controls | light | reduced@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 18.3 |
| c | controls | light | reduced@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c | controls | light | reduced@1 | states-same-form | measure | switch plain hover / switch error rest | 18.3 |
| c | controls | light | reduced@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c | controls | light | reduced@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | reduced@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | reduced@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | reduced@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c | controls | light | reduced@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | reduced@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c | controls | light | reduced@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | reduced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | reduced@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | reduced@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | reduced@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | reduced@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c | controls | light | reduced@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | reduced@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c | controls | light | reduced@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | reduced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | reduced@1 | states-same-form | measure | select plain hover / select error rest | 18.3 |
| c | controls | light | reduced@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| c | controls | light | reduced@1 | states-same-form | measure | option plain rest / option selected rest | 98.2 |
| c | controls | light | reduced@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 98.2 |
| c | controls | light | reduced@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | button btn plain focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | button btn.danger.first plain hover / focus | 98.2 |
| c | controls | light | text200@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | radio opt.ring plain focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | hover-silent | measure | radio opt.ring error |  |
| c | controls | light | text200@1 | same-lines | measure | radio opt.ring error focus / pressed | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | radio opt.ring error focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | hover-silent | measure | radio opt.ring selected |  |
| c | controls | light | text200@1 | pressed-silent | measure | radio opt.ring selected |  |
| c | controls | light | text200@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c | controls | light | text200@1 | pressed-tone-only | measure | radio opt.ring selected+error | 20.2 |
| c | controls | light | text200@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 20.2 |
| c | controls | light | text200@1 | same-lines | measure | checkbox opt.tick plain focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | hover-silent | measure | checkbox opt.tick error |  |
| c | controls | light | text200@1 | same-lines | measure | checkbox opt.tick error focus / pressed | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | checkbox opt.tick error focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | text200@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c | controls | light | text200@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c | controls | light | text200@1 | hover-silent | measure | switch opt.switch error |  |
| c | controls | light | text200@1 | no-edge | measure | switch opt.switch selected |  |
| c | controls | light | text200@1 | hover-tone-only | measure | switch opt.switch selected | 104.7 |
| c | controls | light | text200@1 | pressed-tone-only | measure | switch opt.switch selected | 104.7 |
| c | controls | light | text200@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | controls | light | text200@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 104.7 |
| c | controls | light | text200@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c | controls | light | text200@1 | hover-silent | measure | field in error |  |
| c | controls | light | text200@1 | hover-silent | measure | field in error+readonly |  |
| c | controls | light | text200@1 | hover-silent | measure | field area error |  |
| c | controls | light | text200@1 | hover-silent | measure | field area error+readonly |  |
| c | controls | light | text200@1 | hover-tone-only | measure | select select error | 104.7 |
| c | controls | light | text200@1 | focus-tone-only | measure | radio seg-item selected | 98.2 |
| c | controls | light | text200@1 | focus-under-ring | measure | radio seg-item selected | 0.54 |
| c | controls | light | text200@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c | controls | light | text200@1 | hover-tone-only | measure | tab tab selected | 98.2 |
| c | controls | light | text200@1 | focus-tone-only | measure | tab tab selected | 98.2 |
| c | controls | light | text200@1 | pressed-tone-only | measure | tab tab selected | 98.2 |
| c | controls | light | text200@1 | focus-under-ring | measure | tab tab selected | 0.61 |
| c | controls | light | text200@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 104.7 |
| c | controls | light | text200@1 | same-lines | measure | tab tab disabled hover / pressed | 98.2 |
| c | controls | light | text200@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| c | controls | light | text200@1 | same-lines | measure | option row selected hover / pressed | 104.7 |
| c | controls | light | text200@1 | hover-silent | measure | link  plain |  |
| c | controls | light | text200@1 | pressed-silent | measure | link  plain |  |
| c | controls | light | text200@1 | focus-under-ring | measure | link  plain | 0.88 |
| c | controls | light | text200@1 | hover-silent | measure | link link-alone plain |  |
| c | controls | light | text200@1 | pressed-silent | measure | link link-alone plain |  |
| c | controls | light | text200@1 | states-same-form | measure | radio plain rest / radio disabled rest | 63.1 |
| c | controls | light | text200@1 | states-same-form | measure | radio plain hover / radio error rest | 39.3 |
| c | controls | light | text200@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 104.7 |
| c | controls | light | text200@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c | controls | light | text200@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 18.3 |
| c | controls | light | text200@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c | controls | light | text200@1 | states-same-form | measure | checkbox plain hover / checkbox selected+error rest | 104.7 |
| c | controls | light | text200@1 | states-same-form | measure | checkbox disabled rest / checkbox selected+disabled rest | 74.3 |
| c | controls | light | text200@1 | states-same-form | measure | checkbox error rest / checkbox selected+error rest | 104.7 |
| c | controls | light | text200@1 | states-same-form | measure | switch plain hover / switch error rest | 18.3 |
| c | controls | light | text200@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c | controls | light | text200@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | text200@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | text200@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | text200@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c | controls | light | text200@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | text200@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c | controls | light | text200@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | text200@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | text200@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c | controls | light | text200@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c | controls | light | text200@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c | controls | light | text200@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c | controls | light | text200@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c | controls | light | text200@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c | controls | light | text200@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c | controls | light | text200@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | controls | light | text200@1 | states-same-form | measure | select plain hover / select error rest | 18.3 |
| c | controls | light | text200@1 | states-same-form | measure | option plain rest / option selected rest | 98.2 |
| c | controls | light | text200@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 98.2 |
| c | controls | light | text200@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 104.7 |
| c | controls-covers | dark | forced@1 | blanked | measure | menu | 19 |
| c | controls-covers | dark | forced@1 | blanked | measure | popover | 13 |
| c | controls-covers | dark | forced@1 | blanked | measure | dialog | 24 |
| c | controls-covers | dark | normal@1 | blanked | measure | menu | 19 |
| c | controls-covers | dark | normal@1 | blanked | measure | popover | 13 |
| c | controls-covers | dark | normal@1 | blanked | measure | dialog | 24 |
| c | controls-covers | light | forced@1 | blanked | measure | menu | 19 |
| c | controls-covers | light | forced@1 | blanked | measure | popover | 13 |
| c | controls-covers | light | forced@1 | blanked | measure | dialog | 24 |
| c | controls-covers | light | normal@1 | blanked | measure | menu | 19 |
| c | controls-covers | light | normal@1 | blanked | measure | popover | 13 |
| c | controls-covers | light | normal@1 | blanked | measure | dialog | 24 |
| c | dashboard | dark | normal@1 | target-under44 | adr | 1440x900 | 1: Title or commit |
| c | dashboard | dark | normal@1 | target-under44 | adr | 390x844 | 1: Title or commit |
| c | dashboard | dark | normal@1 | blanked | measure | menu | 9 |
| c | dashboard | dark | normal@1 | blanked | measure | dialog | 32 |
| c | dashboard | light | normal@1 | target-under44 | adr | 1440x900 | 1: Title or commit |
| c | dashboard | light | normal@1 | target-under44 | adr | 390x844 | 1: Title or commit |
| c | dashboard | light | normal@1 | blanked | measure | menu | 9 |
| c | dashboard | light | normal@1 | blanked | measure | dialog | 32 |
| c | dashboard | light | text200@1 | overflows | measure | 390x844 |  |
| c | dashboard | light | text200@1 | blanked | measure | menu | 20 |
| c | dashboard | light | text200@1 | blanked | measure | dialog | 5 |
| c | desktop | dark | forced@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| c | desktop | dark | forced@1 | blanked | measure | windows | 11 |
| c | desktop | dark | forced@1 | cut | measure | windows | 11 |
| c | desktop | dark | forced@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| c | desktop | dark | forced@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| c | desktop | dark | forced@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| c | desktop | dark | forced@1 | blanked | measure | list | 25 |
| c | desktop | dark | normal@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| c | desktop | dark | normal@1 | blanked | measure | windows | 11 |
| c | desktop | dark | normal@1 | cut | measure | windows | 11 |
| c | desktop | dark | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| c | desktop | dark | normal@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| c | desktop | dark | normal@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| c | desktop | dark | normal@1 | blanked | measure | list | 25 |
| c | desktop | light | forced@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| c | desktop | light | forced@1 | blanked | measure | windows | 11 |
| c | desktop | light | forced@1 | cut | measure | windows | 11 |
| c | desktop | light | forced@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| c | desktop | light | forced@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| c | desktop | light | forced@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| c | desktop | light | forced@1 | blanked | measure | list | 25 |
| c | desktop | light | normal@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| c | desktop | light | normal@1 | blanked | measure | windows | 11 |
| c | desktop | light | normal@1 | cut | measure | windows | 11 |
| c | desktop | light | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| c | desktop | light | normal@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| c | desktop | light | normal@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| c | desktop | light | normal@1 | blanked | measure | list | 25 |
| c | desktop | light | text200@1 | blanked | measure | windows | 13 |
| c | desktop | light | text200@1 | cut | measure | windows | 4 |
| c | desktop | light | text200@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| c | desktop | light | text200@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| c | desktop | light | text200@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| c | desktop | light | text200@1 | blanked | measure | list | 3 |
| c | form | dark | forced@1 | blanked | measure | list-on-dialog | 30 |
| c | form | dark | forced@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| c | form | dark | forced@1 | blanked | measure | menu-on-dialog | 22 |
| c | form | dark | forced@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| c | form | dark | forced@1 | blanked | measure | submenu | 12 |
| c | form | dark | forced@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| c | form | dark | normal@1 | blanked | measure | list-on-dialog | 30 |
| c | form | dark | normal@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| c | form | dark | normal@1 | blanked | measure | menu-on-dialog | 22 |
| c | form | dark | normal@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| c | form | dark | normal@1 | blanked | measure | submenu | 12 |
| c | form | dark | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| c | form | light | forced@1 | blanked | measure | list-on-dialog | 30 |
| c | form | light | forced@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| c | form | light | forced@1 | blanked | measure | menu-on-dialog | 22 |
| c | form | light | forced@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| c | form | light | forced@1 | blanked | measure | submenu | 12 |
| c | form | light | forced@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| c | form | light | normal@1 | blanked | measure | list-on-dialog | 30 |
| c | form | light | normal@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| c | form | light | normal@1 | blanked | measure | menu-on-dialog | 22 |
| c | form | light | normal@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| c | form | light | normal@1 | blanked | measure | submenu | 12 |
| c | form | light | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| c | form | light | text200@1 | blanked | measure | list-on-dialog | 10 |
| c | form | light | text200@1 | cover-twins | measure | list-on-dialog ['#find-disk', '#find-kind'] |  |
| c | form | light | text200@1 | cover-twins | measure | menu-on-dialog ['#find-disk', '#found-more'] |  |
| c | form | light | text200@1 | blanked | measure | submenu | 6 |
| c | form | light | text200@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| c | form-errors | dark | forced@1 | hover-silent | measure | link  plain |  |
| c | form-errors | dark | forced@1 | pressed-silent | measure | link  plain |  |
| c | form-errors | dark | forced@1 | hover-tone-only | measure | field in error | 51.7 |
| c | form-errors | dark | forced@1 | same-lines | measure | button btn plain focus+hover / pressed | 57.3 |
| c | form-errors | dark | forced@1 | hover-tone-only | measure | field in error+readonly | 51.7 |
| c | form-errors | dark | forced@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 57.3 |
| c | form-errors | dark | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.91 |
| c | form-errors | dark | forced@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 107.9 |
| c | form-errors | dark | forced@1 | focus-under-ring | measure | radio seg-item plain | 0.91 |
| c | form-errors | dark | forced@1 | same-lines | measure | radio seg-item plain focus+hover / pressed | 107.9 |
| c | form-errors | dark | forced@1 | focus-under-ring | measure | radio seg-item selected+error | 0.91 |
| c | form-errors | dark | forced@1 | same-lines | measure | radio seg-item selected+error focus+hover / pressed | 107.9 |
| c | form-errors | dark | forced@1 | hover-tone-only | measure | radio opt.ring selected | 52.7 |
| c | form-errors | dark | forced@1 | pressed-tone-only | measure | radio opt.ring selected | 52.7 |
| c | form-errors | dark | forced@1 | pressed-is-hover | measure | radio opt.ring selected |  |
| c | form-errors | dark | forced@1 | focus-under-ring | measure | radio opt.ring plain | 0.78 |
| c | form-errors | dark | forced@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | form-errors | dark | forced@1 | hover-tone-only | measure | checkbox opt.tick error | 51.7 |
| c | form-errors | dark | forced@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 57.3 |
| c | form-errors | dark | forced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | form-errors | dark | forced@1 | states-same-form | measure | field error rest / field plain hover | 51.7 |
| c | form-errors | dark | forced@1 | state-lost | measure | field error hover / field plain hover | 0.0 |
| c | form-errors | dark | forced@1 | state-lost | measure | field error pressed / field plain pressed | 0.0 |
| c | form-errors | dark | forced@1 | states-alike | measure | field readonly rest / field plain rest | 0.0 |
| c | form-errors | dark | forced@1 | state-lost | measure | field readonly hover / field plain hover | 0.0 |
| c | form-errors | dark | forced@1 | state-lost | measure | field readonly pressed / field plain pressed | 0.0 |
| c | form-errors | dark | forced@1 | states-same-form | measure | field error+readonly rest / field plain hover | 51.7 |
| c | form-errors | dark | forced@1 | state-lost | measure | field error+readonly hover / field plain hover | 0.0 |
| c | form-errors | dark | forced@1 | state-lost | measure | field error+readonly pressed / field plain pressed | 0.0 |
| c | form-errors | dark | forced@1 | states-alike | measure | radio selected rest / radio selected+error rest | 0 |
| c | form-errors | dark | normal@1 | hover-silent | measure | link  plain |  |
| c | form-errors | dark | normal@1 | pressed-silent | measure | link  plain |  |
| c | form-errors | dark | normal@1 | hover-silent | measure | field in error |  |
| c | form-errors | dark | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 96.0 |
| c | form-errors | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| c | form-errors | dark | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 96.0 |
| c | form-errors | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.91 |
| c | form-errors | dark | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 96.0 |
| c | form-errors | dark | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.91 |
| c | form-errors | dark | normal@1 | same-lines | measure | radio seg-item plain focus+hover / pressed | 96.0 |
| c | form-errors | dark | normal@1 | focus-under-ring | measure | radio seg-item selected+error | 0.91 |
| c | form-errors | dark | normal@1 | same-lines | measure | radio seg-item selected+error focus+hover / pressed | 96.0 |
| c | form-errors | dark | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c | form-errors | dark | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c | form-errors | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| c | form-errors | dark | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | form-errors | dark | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 96.0 |
| c | form-errors | dark | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c | form-errors | dark | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 94.7 |
| c | form-errors | dark | normal@1 | same-lines | measure | button btn.first plain hover / focus | 96.0 |
| c | form-errors | dark | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 96.0 |
| c | form-errors | dark | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | form-errors | dark | normal@1 | states-same-form | measure | field error rest / field plain hover | 21.6 |
| c | form-errors | dark | normal@1 | state-lost | measure | field error pressed / field plain pressed | 0.0 |
| c | form-errors | dark | normal@1 | states-alike | measure | field readonly rest / field plain rest | 0.0 |
| c | form-errors | dark | normal@1 | state-lost | measure | field readonly hover / field plain hover | 0.0 |
| c | form-errors | dark | normal@1 | state-lost | measure | field readonly pressed / field plain pressed | 0.0 |
| c | form-errors | dark | normal@1 | states-same-form | measure | field error+readonly rest / field plain hover | 21.6 |
| c | form-errors | dark | normal@1 | state-lost | measure | field error+readonly pressed / field plain pressed | 0.0 |
| c | form-errors | dark | normal@1 | states-same-form | measure | radio selected rest / radio plain rest | 46.1 |
| c | form-errors | dark | normal@1 | state-lost | measure | radio selected hover / radio plain hover | 0.0 |
| c | form-errors | dark | normal@1 | state-lost | measure | radio selected pressed / radio plain pressed | 0.0 |
| c | form-errors | dark | normal@1 | states-same-form | measure | radio selected rest / radio selected+error rest | 21.6 |
| c | form-errors | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected+error rest | 23.2 |
| c | form-errors | dark | normal@1 | state-lost | measure | radio plain hover / radio selected+error hover | 0.0 |
| c | form-errors | dark | normal@1 | state-lost | measure | radio plain pressed / radio selected+error pressed | 0.0 |
| c | form-errors | light | forced@1 | hover-silent | measure | link  plain |  |
| c | form-errors | light | forced@1 | pressed-silent | measure | link  plain |  |
| c | form-errors | light | forced@1 | hover-hue-only | measure | field in error | 8.0 |
| c | form-errors | light | forced@1 | same-lines | measure | button btn plain focus+hover / pressed | 99.7 |
| c | form-errors | light | forced@1 | hover-hue-only | measure | field in error+readonly | 8.0 |
| c | form-errors | light | forced@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 99.7 |
| c | form-errors | light | forced@1 | focus-under-ring | measure | radio seg-item selected | 0.91 |
| c | form-errors | light | forced@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 107.9 |
| c | form-errors | light | forced@1 | focus-under-ring | measure | radio seg-item plain | 0.91 |
| c | form-errors | light | forced@1 | same-lines | measure | radio seg-item plain focus+hover / pressed | 107.9 |
| c | form-errors | light | forced@1 | focus-under-ring | measure | radio seg-item selected+error | 0.91 |
| c | form-errors | light | forced@1 | same-lines | measure | radio seg-item selected+error focus+hover / pressed | 107.9 |
| c | form-errors | light | forced@1 | hover-tone-only | measure | radio opt.ring selected | 17.4 |
| c | form-errors | light | forced@1 | pressed-tone-only | measure | radio opt.ring selected | 17.4 |
| c | form-errors | light | forced@1 | pressed-is-hover | measure | radio opt.ring selected |  |
| c | form-errors | light | forced@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | form-errors | light | forced@1 | hover-hue-only | measure | checkbox opt.tick error | 8.0 |
| c | form-errors | light | forced@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 99.7 |
| c | form-errors | light | forced@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | form-errors | light | forced@1 | states-alike | measure | field error rest / field plain hover | 8.0 |
| c | form-errors | light | forced@1 | state-lost | measure | field error hover / field plain hover | 0.0 |
| c | form-errors | light | forced@1 | state-lost | measure | field error pressed / field plain pressed | 0.0 |
| c | form-errors | light | forced@1 | states-alike | measure | field readonly rest / field plain rest | 0.0 |
| c | form-errors | light | forced@1 | state-lost | measure | field readonly hover / field plain hover | 0.0 |
| c | form-errors | light | forced@1 | state-lost | measure | field readonly pressed / field plain pressed | 0.0 |
| c | form-errors | light | forced@1 | states-alike | measure | field error+readonly rest / field plain hover | 8.0 |
| c | form-errors | light | forced@1 | state-lost | measure | field error+readonly hover / field plain hover | 0.0 |
| c | form-errors | light | forced@1 | state-lost | measure | field error+readonly pressed / field plain pressed | 0.0 |
| c | form-errors | light | forced@1 | states-alike | measure | radio selected rest / radio selected+error rest | 0 |
| c | form-errors | light | normal@1 | hover-silent | measure | link  plain |  |
| c | form-errors | light | normal@1 | pressed-silent | measure | link  plain |  |
| c | form-errors | light | normal@1 | hover-silent | measure | field in error |  |
| c | form-errors | light | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 104.7 |
| c | form-errors | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| c | form-errors | light | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 104.7 |
| c | form-errors | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.91 |
| c | form-errors | light | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c | form-errors | light | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.91 |
| c | form-errors | light | normal@1 | same-lines | measure | radio seg-item plain focus+hover / pressed | 104.7 |
| c | form-errors | light | normal@1 | focus-under-ring | measure | radio seg-item selected+error | 0.91 |
| c | form-errors | light | normal@1 | same-lines | measure | radio seg-item selected+error focus+hover / pressed | 104.7 |
| c | form-errors | light | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c | form-errors | light | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c | form-errors | light | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c | form-errors | light | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 104.7 |
| c | form-errors | light | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c | form-errors | light | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 104.7 |
| c | form-errors | light | normal@1 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c | form-errors | light | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c | form-errors | light | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c | form-errors | light | normal@1 | states-same-form | measure | field error rest / field plain hover | 18.3 |
| c | form-errors | light | normal@1 | state-lost | measure | field error pressed / field plain pressed | 0.0 |
| c | form-errors | light | normal@1 | states-alike | measure | field readonly rest / field plain rest | 0.0 |
| c | form-errors | light | normal@1 | state-lost | measure | field readonly hover / field plain hover | 0.0 |
| c | form-errors | light | normal@1 | state-lost | measure | field readonly pressed / field plain pressed | 0.0 |
| c | form-errors | light | normal@1 | states-same-form | measure | field error+readonly rest / field plain hover | 18.3 |
| c | form-errors | light | normal@1 | state-lost | measure | field error+readonly pressed / field plain pressed | 0.0 |
| c | form-errors | light | normal@1 | states-same-form | measure | radio selected rest / radio plain rest | 36.0 |
| c | form-errors | light | normal@1 | state-lost | measure | radio selected hover / radio plain hover | 0.0 |
| c | form-errors | light | normal@1 | state-lost | measure | radio selected pressed / radio plain pressed | 0.0 |
| c | form-errors | light | normal@1 | states-same-form | measure | radio selected rest / radio selected+error rest | 18.3 |
| c | form-errors | light | normal@1 | states-same-form | measure | radio plain rest / radio selected+error rest | 16.4 |
| c | form-errors | light | normal@1 | state-lost | measure | radio plain hover / radio selected+error hover | 0.0 |
| c | form-errors | light | normal@1 | state-lost | measure | radio plain pressed / radio selected+error pressed | 0.0 |
| c | items | dark | forced@1 | same-lines | measure | menuitem item plain hover / pressed | 107.9 |
| c | items | dark | forced@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 107.9 |
| c | items | dark | forced@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c | items | dark | forced@1 | hover-tone-only | measure | menuitemcheckbox item selected | 107.9 |
| c | items | dark | forced@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 107.9 |
| c | items | dark | normal@1 | same-lines | measure | menuitem item plain hover / pressed | 94.7 |
| c | items | dark | normal@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 94.7 |
| c | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c | items | dark | normal@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 94.7 |
| c | items | light | forced@1 | same-lines | measure | menuitem item plain hover / pressed | 107.9 |
| c | items | light | forced@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 107.9 |
| c | items | light | forced@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c | items | light | forced@1 | hover-tone-only | measure | menuitemcheckbox item selected | 107.9 |
| c | items | light | forced@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 107.9 |
| c | items | light | normal@1 | same-lines | measure | menuitem item plain hover / pressed | 104.7 |
| c | items | light | normal@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 104.7 |
| c | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c | items | light | normal@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 104.7 |
| c | items | light | normal@1.5 | same-lines | measure | menuitem item plain hover / pressed | 104.7 |
| c | items | light | normal@1.5 | no-edge | measure | menuitemcheckbox item selected |  |
| c | items | light | normal@2 | same-lines | measure | menuitem item plain hover / pressed | 104.7 |
| c | items | light | normal@2 | no-edge | measure | menuitemcheckbox item selected |  |
| c | landing | light | text200@1 | overflows | measure | 390x844 |  |
| c | rows | dark | forced@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 107.9 |
| c | rows | dark | forced@1 | same-lines | measure | option row selected hover / pressed | 107.9 |
| c | rows | dark | forced@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 107.9 |
| c | rows | dark | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 96.0 |
| c | rows | dark | normal@1 | same-lines | measure | option row selected hover / pressed | 94.7 |
| c | rows | dark | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 94.7 |
| c | rows | light | forced@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 107.9 |
| c | rows | light | forced@1 | same-lines | measure | option row selected hover / pressed | 107.9 |
| c | rows | light | forced@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 107.9 |
| c | rows | light | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| c | rows | light | normal@1 | same-lines | measure | option row selected hover / pressed | 104.7 |
| c | rows | light | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 104.7 |
| c | settings | dark | forced@1 | target-under44 | adr | 1440x900 | 1: Find a setting |
| c | settings | dark | forced@1 | target-under44 | adr | 390x844 | 1: Find a setting |
| c | settings | dark | forced@1 | blanked | measure | menu-on-dialog | 35 |
| c | settings | dark | forced@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| c | settings | dark | normal@1 | target-under44 | adr | 1440x900 | 1: Find a setting |
| c | settings | dark | normal@1 | target-under44 | adr | 390x844 | 1: Find a setting |
| c | settings | dark | normal@1 | blanked | measure | menu-on-dialog | 35 |
| c | settings | dark | normal@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| c | settings | light | forced@1 | target-under44 | adr | 1440x900 | 1: Find a setting |
| c | settings | light | forced@1 | target-under44 | adr | 390x844 | 1: Find a setting |
| c | settings | light | forced@1 | blanked | measure | menu-on-dialog | 35 |
| c | settings | light | forced@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| c | settings | light | normal@1 | target-under44 | adr | 1440x900 | 1: Find a setting |
| c | settings | light | normal@1 | target-under44 | adr | 390x844 | 1: Find a setting |
| c | settings | light | normal@1 | blanked | measure | menu-on-dialog | 35 |
| c | settings | light | normal@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| c | settings | light | text200@1 | overflows | measure | 390x844 |  |
| c | settings | light | text200@1 | blanked | measure | menu-on-dialog | 4 |
| c | settings | light | text200@1 | cover-twins | measure | menu-on-dialog ['#review', '#review-more'] |  |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | button btn plain | 46.1 |
| c-edges-a | controls | dark | normal@1 | no-edge | measure | button btn.quiet plain |  |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| c-edges-a | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | field in plain | 46.1 |
| c-edges-a | controls | dark | normal@1 | no-edge | measure | field in readonly |  |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | field in readonly | 42.9 |
| c-edges-a | controls | dark | normal@1 | no-edge | measure | field in error+readonly |  |
| c-edges-a | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | field area plain | 46.1 |
| c-edges-a | controls | dark | normal@1 | no-edge | measure | field area readonly |  |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | field area readonly | 42.9 |
| c-edges-a | controls | dark | normal@1 | no-edge | measure | field area error+readonly |  |
| c-edges-a | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | select select plain | 46.1 |
| c-edges-a | controls | dark | normal@1 | no-edge | measure | radio seg-item plain |  |
| c-edges-a | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.88 |
| c-edges-a | controls | dark | normal@1 | focus-under-ring | measure | tab tab selected | 0.58 |
| c-edges-a | controls | dark | normal@1 | same-lines | measure | tab tab plain hover / focus | 96.4 |
| c-edges-a | controls | dark | normal@1 | focus-under-ring | measure | option row selected | 0.9 |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | link  plain | 96.0 |
| c-edges-a | controls | dark | normal@1 | pressed-tone-only | measure | link  plain | 96.0 |
| c-edges-a | controls | dark | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-edges-a | controls | dark | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 96.0 |
| c-edges-a | controls | dark | normal@1 | hover-tone-only | measure | link link-alone plain | 96.0 |
| c-edges-a | controls | dark | normal@1 | pressed-tone-only | measure | link link-alone plain | 96.0 |
| c-edges-a | controls | dark | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 96.0 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 96.0 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 34.0 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 73.8 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 94.7 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 96.0 |
| c-edges-a | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 34.0 |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | button btn plain | 36.0 |
| c-edges-a | controls | light | normal@1 | no-edge | measure | button btn.quiet plain |  |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | button btn.danger plain | 18.3 |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 36.0 |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.0 |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | field in plain | 36.0 |
| c-edges-a | controls | light | normal@1 | no-edge | measure | field in readonly |  |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | field in readonly | 38.3 |
| c-edges-a | controls | light | normal@1 | no-edge | measure | field in error+readonly |  |
| c-edges-a | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | field area plain | 36.0 |
| c-edges-a | controls | light | normal@1 | no-edge | measure | field area readonly |  |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | field area readonly | 38.3 |
| c-edges-a | controls | light | normal@1 | no-edge | measure | field area error+readonly |  |
| c-edges-a | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | select select plain | 36.0 |
| c-edges-a | controls | light | normal@1 | no-edge | measure | radio seg-item plain |  |
| c-edges-a | controls | light | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.87 |
| c-edges-a | controls | light | normal@1 | focus-under-ring | measure | tab tab selected | 0.58 |
| c-edges-a | controls | light | normal@1 | same-lines | measure | tab tab plain hover / focus | 104.7 |
| c-edges-a | controls | light | normal@1 | focus-under-ring | measure | option row selected | 0.89 |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | link  plain | 98.2 |
| c-edges-a | controls | light | normal@1 | pressed-tone-only | measure | link  plain | 98.2 |
| c-edges-a | controls | light | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-edges-a | controls | light | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| c-edges-a | controls | light | normal@1 | hover-tone-only | measure | link link-alone plain | 98.2 |
| c-edges-a | controls | light | normal@1 | pressed-tone-only | measure | link link-alone plain | 98.2 |
| c-edges-a | controls | light | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 98.2 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 85.5 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| c-edges-a | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| c-edges-a | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-edges-a | items | dark | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.9 |
| c-edges-a | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-edges-a | items | light | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.9 |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | button btn plain | 46.1 |
| c-edges-a-roles-a | controls | dark | normal@1 | no-edge | measure | button btn.quiet plain |  |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| c-edges-a-roles-a | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | field in plain | 46.1 |
| c-edges-a-roles-a | controls | dark | normal@1 | no-edge | measure | field in readonly |  |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | field in readonly | 42.9 |
| c-edges-a-roles-a | controls | dark | normal@1 | no-edge | measure | field in error+readonly |  |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | field area plain | 46.1 |
| c-edges-a-roles-a | controls | dark | normal@1 | no-edge | measure | field area readonly |  |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | field area readonly | 42.9 |
| c-edges-a-roles-a | controls | dark | normal@1 | no-edge | measure | field area error+readonly |  |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | select select plain | 46.1 |
| c-edges-a-roles-a | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.89 |
| c-edges-a-roles-a | controls | dark | normal@1 | no-edge | measure | radio seg-item plain |  |
| c-edges-a-roles-a | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.88 |
| c-edges-a-roles-a | controls | dark | normal@1 | focus-under-ring | measure | tab tab selected | 0.58 |
| c-edges-a-roles-a | controls | dark | normal@1 | same-lines | measure | tab tab plain hover / focus | 96.4 |
| c-edges-a-roles-a | controls | dark | normal@1 | focus-under-ring | measure | option row selected | 0.9 |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | link  plain | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | pressed-tone-only | measure | link  plain | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-edges-a-roles-a | controls | dark | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | hover-tone-only | measure | link link-alone plain | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | pressed-tone-only | measure | link link-alone plain | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 34.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 73.8 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 94.7 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 96.0 |
| c-edges-a-roles-a | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 34.0 |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | button btn plain | 36.0 |
| c-edges-a-roles-a | controls | light | normal@1 | no-edge | measure | button btn.quiet plain |  |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | button btn.danger plain | 18.3 |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 36.0 |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.0 |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | field in plain | 36.0 |
| c-edges-a-roles-a | controls | light | normal@1 | no-edge | measure | field in readonly |  |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | field in readonly | 38.3 |
| c-edges-a-roles-a | controls | light | normal@1 | no-edge | measure | field in error+readonly |  |
| c-edges-a-roles-a | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | field area plain | 36.0 |
| c-edges-a-roles-a | controls | light | normal@1 | no-edge | measure | field area readonly |  |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | field area readonly | 38.3 |
| c-edges-a-roles-a | controls | light | normal@1 | no-edge | measure | field area error+readonly |  |
| c-edges-a-roles-a | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | select select plain | 36.0 |
| c-edges-a-roles-a | controls | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.88 |
| c-edges-a-roles-a | controls | light | normal@1 | no-edge | measure | radio seg-item plain |  |
| c-edges-a-roles-a | controls | light | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.87 |
| c-edges-a-roles-a | controls | light | normal@1 | focus-under-ring | measure | tab tab selected | 0.58 |
| c-edges-a-roles-a | controls | light | normal@1 | same-lines | measure | tab tab plain hover / focus | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | focus-under-ring | measure | option row selected | 0.89 |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | link  plain | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | pressed-tone-only | measure | link  plain | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-edges-a-roles-a | controls | light | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | hover-tone-only | measure | link link-alone plain | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | pressed-tone-only | measure | link link-alone plain | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 85.5 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| c-edges-a-roles-a | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| c-edges-a-roles-a | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-edges-a-roles-a | items | dark | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.9 |
| c-edges-a-roles-a | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-edges-a-roles-a | items | light | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.9 |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | button btn plain | 46.1 |
| c-edges-b | controls | dark | normal@1 | no-edge | measure | button btn.quiet plain |  |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | button btn.danger plain | 21.6 |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 46.1 |
| c-edges-b | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 46.1 |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | field in plain | 46.1 |
| c-edges-b | controls | dark | normal@1 | no-edge | measure | field in readonly |  |
| c-edges-b | controls | dark | normal@1 | hover-silent | measure | field in readonly |  |
| c-edges-b | controls | dark | normal@1 | no-edge | measure | field in error+readonly |  |
| c-edges-b | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | field area plain | 46.1 |
| c-edges-b | controls | dark | normal@1 | no-edge | measure | field area readonly |  |
| c-edges-b | controls | dark | normal@1 | hover-silent | measure | field area readonly |  |
| c-edges-b | controls | dark | normal@1 | no-edge | measure | field area error+readonly |  |
| c-edges-b | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | select select plain | 94.7 |
| c-edges-b | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.74 |
| c-edges-b | controls | dark | normal@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 94.7 |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | tab tab selected | 96.0 |
| c-edges-b | controls | dark | normal@1 | focus-under-ring | measure | tab tab selected | 0.87 |
| c-edges-b | controls | dark | normal@1 | focus-under-ring | measure | tab tab plain | 0.82 |
| c-edges-b | controls | dark | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 96.0 |
| c-edges-b | controls | dark | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 94.7 |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | link  plain | 96.0 |
| c-edges-b | controls | dark | normal@1 | pressed-tone-only | measure | link  plain | 96.0 |
| c-edges-b | controls | dark | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-edges-b | controls | dark | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 96.0 |
| c-edges-b | controls | dark | normal@1 | hover-tone-only | measure | link link-alone plain | 96.0 |
| c-edges-b | controls | dark | normal@1 | pressed-tone-only | measure | link link-alone plain | 96.0 |
| c-edges-b | controls | dark | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 96.0 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 34.0 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 94.7 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 96.0 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab disabled rest | 96.0 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | tab plain rest / tab disabled rest | 15.8 |
| c-edges-b | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 34.0 |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | button btn plain | 36.0 |
| c-edges-b | controls | light | normal@1 | no-edge | measure | button btn.quiet plain |  |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | button btn.danger plain | 18.3 |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | button btn.icon-only plain | 36.0 |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | checkbox opt.tick plain | 36.0 |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | field in plain | 36.0 |
| c-edges-b | controls | light | normal@1 | no-edge | measure | field in readonly |  |
| c-edges-b | controls | light | normal@1 | hover-silent | measure | field in readonly |  |
| c-edges-b | controls | light | normal@1 | no-edge | measure | field in error+readonly |  |
| c-edges-b | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | field area plain | 36.0 |
| c-edges-b | controls | light | normal@1 | no-edge | measure | field area readonly |  |
| c-edges-b | controls | light | normal@1 | hover-silent | measure | field area readonly |  |
| c-edges-b | controls | light | normal@1 | no-edge | measure | field area error+readonly |  |
| c-edges-b | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | select select plain | 104.7 |
| c-edges-b | controls | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.74 |
| c-edges-b | controls | light | normal@1 | same-lines | measure | radio seg-item plain focus+hover / focus+pressed | 104.7 |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | tab tab selected | 98.2 |
| c-edges-b | controls | light | normal@1 | focus-under-ring | measure | tab tab selected | 0.87 |
| c-edges-b | controls | light | normal@1 | focus-under-ring | measure | tab tab plain | 0.82 |
| c-edges-b | controls | light | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| c-edges-b | controls | light | normal@1 | same-lines | measure | option row selected focus+hover / focus+pressed | 104.7 |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | link  plain | 98.2 |
| c-edges-b | controls | light | normal@1 | pressed-tone-only | measure | link  plain | 98.2 |
| c-edges-b | controls | light | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-edges-b | controls | light | normal@1 | same-lines | measure | link  plain focus+hover / focus+pressed | 98.2 |
| c-edges-b | controls | light | normal@1 | hover-tone-only | measure | link link-alone plain | 98.2 |
| c-edges-b | controls | light | normal@1 | pressed-tone-only | measure | link link-alone plain | 98.2 |
| c-edges-b | controls | light | normal@1 | same-lines | measure | link link-alone plain focus+hover / focus+pressed | 98.2 |
| c-edges-b | controls | light | normal@1 | states-same-form | measure | button plain rest / button disabled rest | 25.1 |
| c-edges-b | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected rest | 104.7 |
| c-edges-b | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| c-edges-b | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c-edges-b | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| c-edges-b | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab disabled rest | 98.2 |
| c-edges-b | controls | light | normal@1 | states-alike | measure | tab plain rest / tab disabled rest | 13.7 |
| c-edges-b | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 25.1 |
| c-edges-b | items | dark | normal@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| c-edges-b | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-edges-b | items | dark | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.94 |
| c-edges-b | items | light | normal@1 | focus-under-ring | measure | menuitem item plain | 0.94 |
| c-edges-b | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-edges-b | items | light | normal@1 | focus-under-ring | measure | menuitemcheckbox item selected | 0.94 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 96.4 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | button btn.first plain hover / focus | 96.0 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 96.4 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 96.0 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | button btn.danger.first plain hover / focus | 96.0 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 96.4 |
| c-roles-a | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | radio opt.ring error |  |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c-roles-a | controls | dark | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c-roles-a | controls | dark | normal@1 | pressed-tone-only | measure | radio opt.ring selected+error | 21.6 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 21.6 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 94.7 |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 94.7 |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c-roles-a | controls | dark | normal@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | switch opt.switch plain hover / pressed | 94.7 |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | switch opt.switch error |  |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | switch opt.switch error hover / pressed | 94.7 |
| c-roles-a | controls | dark | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 96.0 |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | field in error |  |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | field area error |  |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-roles-a | controls | dark | normal@1 | hover-tone-only | measure | select select error | 96.4 |
| c-roles-a | controls | dark | normal@1 | focus-tone-only | measure | radio seg-item selected | 96.0 |
| c-roles-a | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 96.4 |
| c-roles-a | controls | dark | normal@1 | no-edge | measure | radio seg-item plain |  |
| c-roles-a | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.71 |
| c-roles-a | controls | dark | normal@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 96.4 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 96.4 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | tab tab disabled hover / pressed | 96.0 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 96.0 |
| c-roles-a | controls | dark | normal@1 | same-lines | measure | option row selected hover / pressed | 96.4 |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | link  plain |  |
| c-roles-a | controls | dark | normal@1 | pressed-silent | measure | link  plain |  |
| c-roles-a | controls | dark | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-roles-a | controls | dark | normal@1 | hover-silent | measure | link link-alone plain |  |
| c-roles-a | controls | dark | normal@1 | pressed-silent | measure | link link-alone plain |  |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio disabled rest | 44.5 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | radio plain hover / radio error rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | radio plain pressed / radio error pressed | 12.9 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 60.7 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 94.7 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | switch plain hover / switch error rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c-roles-a | controls | dark | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | select plain hover / select error rest | 21.6 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 50.1 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | option plain rest / option selected rest | 50.1 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 50.1 |
| c-roles-a | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 50.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 98.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 98.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | button btn.danger.first plain hover / focus | 98.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 98.2 |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | radio opt.ring error |  |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c-roles-a | controls | light | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c-roles-a | controls | light | normal@1 | pressed-tone-only | measure | radio opt.ring selected+error | 20.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 20.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 104.7 |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c-roles-a | controls | light | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 104.7 |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c-roles-a | controls | light | normal@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c-roles-a | controls | light | normal@1 | same-lines | measure | switch opt.switch plain hover / pressed | 104.7 |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | switch opt.switch error |  |
| c-roles-a | controls | light | normal@1 | same-lines | measure | switch opt.switch error hover / pressed | 104.7 |
| c-roles-a | controls | light | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c-roles-a | controls | light | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 104.7 |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | field in error |  |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | field area error |  |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-roles-a | controls | light | normal@1 | hover-tone-only | measure | select select error | 91.8 |
| c-roles-a | controls | light | normal@1 | focus-tone-only | measure | radio seg-item selected | 98.2 |
| c-roles-a | controls | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c-roles-a | controls | light | normal@1 | edge-under-45 | adr | radio seg-item plain | 10.9 |
| c-roles-a | controls | light | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c-roles-a | controls | light | normal@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 91.8 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 91.8 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | tab tab disabled hover / pressed | 98.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| c-roles-a | controls | light | normal@1 | same-lines | measure | option row selected hover / pressed | 91.8 |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | link  plain |  |
| c-roles-a | controls | light | normal@1 | pressed-silent | measure | link  plain |  |
| c-roles-a | controls | light | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-roles-a | controls | light | normal@1 | hover-silent | measure | link link-alone plain |  |
| c-roles-a | controls | light | normal@1 | pressed-silent | measure | link link-alone plain |  |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio disabled rest | 58.3 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | radio plain hover / radio error rest | 20.9 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 80.8 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 104.7 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 18.3 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | switch plain hover / switch error rest | 18.3 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c-roles-a | controls | light | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-a | controls | light | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-a | controls | light | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c-roles-a | controls | light | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-a | controls | light | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | select plain hover / select error rest | 18.3 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | option plain rest / option selected rest | 98.2 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 98.2 |
| c-roles-a | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 98.2 |
| c-roles-a | items | dark | normal@1 | same-lines | measure | menuitem item plain hover / pressed | 96.4 |
| c-roles-a | items | dark | normal@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 96.4 |
| c-roles-a | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-roles-a | items | dark | normal@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 96.4 |
| c-roles-a | items | light | normal@1 | same-lines | measure | menuitem item plain hover / pressed | 91.8 |
| c-roles-a | items | light | normal@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 91.8 |
| c-roles-a | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-roles-a | items | light | normal@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 91.8 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 96.4 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | button btn.first plain hover / focus | 96.0 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 96.4 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 96.0 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | button btn.danger.first plain hover / focus | 96.0 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 96.4 |
| c-roles-b | controls | dark | normal@1 | edge-under-45 | adr | radio opt.ring plain | 42.4 |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | radio opt.ring error |  |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c-roles-b | controls | dark | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c-roles-b | controls | dark | normal@1 | pressed-tone-only | measure | radio opt.ring selected+error | 21.6 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 21.6 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 94.7 |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 94.7 |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c-roles-b | controls | dark | normal@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | switch opt.switch plain hover / pressed | 94.7 |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | switch opt.switch error |  |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | switch opt.switch error hover / pressed | 94.7 |
| c-roles-b | controls | dark | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 96.0 |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | field in error |  |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | field area error |  |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-roles-b | controls | dark | normal@1 | hover-tone-only | measure | select select error | 96.4 |
| c-roles-b | controls | dark | normal@1 | focus-tone-only | measure | radio seg-item selected | 96.0 |
| c-roles-b | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 96.4 |
| c-roles-b | controls | dark | normal@1 | no-edge | measure | radio seg-item plain |  |
| c-roles-b | controls | dark | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.71 |
| c-roles-b | controls | dark | normal@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 94.7 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 94.7 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | tab tab disabled hover / pressed | 96.0 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 96.0 |
| c-roles-b | controls | dark | normal@1 | same-lines | measure | option row selected hover / pressed | 94.7 |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | link  plain |  |
| c-roles-b | controls | dark | normal@1 | pressed-silent | measure | link  plain |  |
| c-roles-b | controls | dark | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-roles-b | controls | dark | normal@1 | hover-silent | measure | link link-alone plain |  |
| c-roles-b | controls | dark | normal@1 | pressed-silent | measure | link link-alone plain |  |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio disabled rest | 44.5 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | radio plain hover / radio error rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | radio plain pressed / radio error pressed | 12.9 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 60.7 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 94.7 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 62.4 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 94.7 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | switch plain hover / switch error rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c-roles-b | controls | dark | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | select plain hover / select error rest | 21.6 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 50.1 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | option plain rest / option selected rest | 50.1 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 50.1 |
| c-roles-b | controls | dark | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 50.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | button btn plain focus+hover / pressed | 98.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | button btn.first plain hover / focus | 104.7 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | button btn.quiet plain focus+hover / pressed | 98.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | button btn.danger plain focus+hover / pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | button btn.danger.first plain hover / focus | 98.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | button btn.icon-only plain focus+hover / pressed | 98.2 |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | radio opt.ring error |  |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | radio opt.ring selected |  |
| c-roles-b | controls | light | normal@1 | pressed-silent | measure | radio opt.ring selected |  |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | radio opt.ring selected+error |  |
| c-roles-b | controls | light | normal@1 | pressed-tone-only | measure | radio opt.ring selected+error | 20.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | radio opt.ring selected+error hover / pressed | 20.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | checkbox opt.tick plain hover / pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick error |  |
| c-roles-b | controls | light | normal@1 | same-lines | measure | checkbox opt.tick error hover / pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick selected |  |
| c-roles-b | controls | light | normal@1 | pressed-silent | measure | checkbox opt.tick selected |  |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | checkbox opt.tick selected+error |  |
| c-roles-b | controls | light | normal@1 | same-lines | measure | switch opt.switch plain hover / pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | switch opt.switch error |  |
| c-roles-b | controls | light | normal@1 | same-lines | measure | switch opt.switch error hover / pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | pressed-is-hover | measure | switch opt.switch selected |  |
| c-roles-b | controls | light | normal@1 | same-lines | measure | switch opt.switch selected focus+hover / focus+pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | switch opt.switch selected+error |  |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | field in error |  |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | field in error+readonly |  |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | field area error |  |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | field area error+readonly |  |
| c-roles-b | controls | light | normal@1 | hover-tone-only | measure | select select error | 91.8 |
| c-roles-b | controls | light | normal@1 | focus-tone-only | measure | radio seg-item selected | 98.2 |
| c-roles-b | controls | light | normal@1 | focus-under-ring | measure | radio seg-item selected | 0.56 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | radio seg-item selected focus+hover / pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | edge-under-45 | adr | radio seg-item plain | 10.9 |
| c-roles-b | controls | light | normal@1 | focus-under-ring | measure | radio seg-item plain | 0.7 |
| c-roles-b | controls | light | normal@1 | focus-under-ring | measure | tab tab selected | 0.64 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | tab tab selected focus+hover / focus+pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | tab tab plain focus+hover / focus+pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | tab tab disabled hover / pressed | 98.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | option row plain focus+hover / focus+pressed | 98.2 |
| c-roles-b | controls | light | normal@1 | same-lines | measure | option row selected hover / pressed | 104.7 |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | link  plain |  |
| c-roles-b | controls | light | normal@1 | pressed-silent | measure | link  plain |  |
| c-roles-b | controls | light | normal@1 | focus-under-ring | measure | link  plain | 0.91 |
| c-roles-b | controls | light | normal@1 | hover-silent | measure | link link-alone plain |  |
| c-roles-b | controls | light | normal@1 | pressed-silent | measure | link link-alone plain |  |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio disabled rest | 58.3 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | radio plain hover / radio error rest | 20.9 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | radio plain rest / radio selected+disabled rest | 80.8 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | radio plain hover / radio selected+error rest | 104.7 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | radio disabled rest / radio selected+disabled rest | 74.3 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | radio error rest / radio selected+error rest | 104.7 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | checkbox plain hover / checkbox error rest | 18.3 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | checkbox plain pressed / checkbox error pressed | 0 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | switch plain hover / switch error rest | 18.3 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | switch plain pressed / switch error pressed | 0 |
| c-roles-b | controls | light | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-b | controls | light | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-b | controls | light | normal@1 | states-alike | measure | field plain rest / field readonly rest | 0.0 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain hover / field readonly hover | 0.0 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain pressed / field readonly pressed | 0.0 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | field plain hover / field error rest | 18.3 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain pressed / field error pressed | 0.0 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | field plain hover / field error+readonly rest | 18.3 |
| c-roles-b | controls | light | normal@1 | state-lost | measure | field plain pressed / field error+readonly pressed | 0.0 |
| c-roles-b | controls | light | normal@1 | states-alike | measure | field error rest / field error+readonly rest | 0.0 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | select plain hover / select error rest | 18.3 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | tab selected rest / tab plain rest | 98.2 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | option plain rest / option selected rest | 98.2 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | option plain rest / option selected+disabled rest | 98.2 |
| c-roles-b | controls | light | normal@1 | states-same-form | measure | option selected rest / option selected+disabled rest | 98.2 |
| c-roles-b | items | dark | normal@1 | same-lines | measure | menuitem item plain hover / pressed | 96.0 |
| c-roles-b | items | dark | normal@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 96.0 |
| c-roles-b | items | dark | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-roles-b | items | dark | normal@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 96.0 |
| c-roles-b | items | light | normal@1 | same-lines | measure | menuitem item plain hover / pressed | 98.2 |
| c-roles-b | items | light | normal@1 | same-lines | measure | menuitem item plain focus+hover / focus+pressed | 98.2 |
| c-roles-b | items | light | normal@1 | no-edge | measure | menuitemcheckbox item selected |  |
| c-roles-b | items | light | normal@1 | same-lines | measure | menuitemcheckbox item selected focus+hover / focus+pressed | 98.2 |
| d | controls-covers | dark | normal@1 | blanked | measure | menu | 19 |
| d | controls-covers | dark | normal@1 | blanked | measure | popover | 13 |
| d | controls-covers | dark | normal@1 | cut | measure | dialog | 19 |
| d | controls-covers | light | normal@1 | blanked | measure | menu | 19 |
| d | controls-covers | light | normal@1 | blanked | measure | popover | 13 |
| d | controls-covers | light | normal@1 | cut | measure | dialog | 19 |
| d | desktop | dark | normal@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| d | desktop | dark | normal@1 | blanked | measure | windows | 11 |
| d | desktop | dark | normal@1 | cut | measure | windows | 11 |
| d | desktop | dark | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| d | desktop | dark | normal@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| d | desktop | dark | normal@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| d | desktop | dark | normal@1 | blanked | measure | list | 25 |
| d | desktop | light | normal@1 | target-under44 | adr | 1440x900 | 2: Find a token, Filter this list |
| d | desktop | light | normal@1 | blanked | measure | windows | 11 |
| d | desktop | light | normal@1 | cut | measure | windows | 11 |
| d | desktop | light | normal@1 | cover-twins | measure | windows ['#ramp', '#compare'] |  |
| d | desktop | light | normal@1 | cover-twins | measure | windows ['#ramp', '#compare-more'] |  |
| d | desktop | light | normal@1 | cover-twins | measure | windows ['#compare', '#compare-more'] |  |
| d | desktop | light | normal@1 | blanked | measure | list | 25 |
| d | form | dark | normal@1 | blanked | measure | list-on-dialog | 24 |
| d | form | dark | normal@1 | blanked | measure | menu-on-dialog | 16 |
| d | form | dark | normal@1 | blanked | measure | submenu | 12 |
| d | form | dark | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| d | form | light | normal@1 | blanked | measure | list-on-dialog | 24 |
| d | form | light | normal@1 | blanked | measure | menu-on-dialog | 16 |
| d | form | light | normal@1 | blanked | measure | submenu | 12 |
| d | form | light | normal@1 | cover-twins | measure | submenu ['#disk-more', '#disk-set'] |  |
| d | settings | dark | normal@1 | target-under44 | adr | 1440x900 | 1: Find a setting |
| d | settings | dark | normal@1 | target-under44 | adr | 390x844 | 1: Find a setting |
| d | settings | dark | normal@1 | blanked | measure | menu-on-dialog | 7 |
| d | settings | dark | normal@1 | cut | measure | menu-on-dialog | 1 |
| d | settings | light | normal@1 | target-under44 | adr | 1440x900 | 1: Find a setting |
| d | settings | light | normal@1 | target-under44 | adr | 390x844 | 1: Find a setting |
| d | settings | light | normal@1 | blanked | measure | menu-on-dialog | 7 |
| d | settings | light | normal@1 | cut | measure | menu-on-dialog | 1 |
