<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Measures of the solutions

Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.

Measured on the prototypes of commit `e03b7f79` and the cases of `929ee4d3`, by `../source/`.

## What a view draws

| Page | Width | Solution | Mode | Controls | Lines | Strokes | Closed frames | Length, px | Page inked by lines, % | Mean Lc |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| article | 1440 | a | dark, normal@1 | 19 | 5 | 5 | 1 | 725 | 0.07 | 52.5 |
| article | 1440 | a | light, normal@1 | 19 | 5 | 5 | 1 | 725 | 0.07 | 64.8 |
| article | 1440 | a | light, text200@1 | 9 | 5 | 5 | 1 | 1470 | 0.13 | 64.7 |
| article | 1440 | b | dark, normal@1 | 19 | 6 | 6 | 1 | 956 | 0.08 | 51.0 |
| article | 1440 | b | light, normal@1 | 19 | 6 | 6 | 1 | 956 | 0.08 | 61.7 |
| article | 1440 | b | light, text200@1 | 9 | 4 | 4 | 1 | 1380 | 0.11 | 61.9 |
| article | 1440 | c | dark, normal@1 | 17 | 7 | 7 | 1 | 2256 | 0.17 | 48.9 |
| article | 1440 | c | light, normal@1 | 17 | 7 | 7 | 1 | 2256 | 0.17 | 59.8 |
| article | 1440 | c | light, text200@1 | 9 | 4 | 4 | 1 | 1448 | 0.11 | 61.9 |
| article | 390 | a | dark, normal@1 | 9 | 5 | 5 | 1 | 793 | 0.28 | 52.1 |
| article | 390 | a | light, normal@1 | 9 | 5 | 5 | 1 | 793 | 0.28 | 64.6 |
| article | 390 | a | light, text200@1 | 5 | 5 | 5 | 1 | 826 | 0.32 | 66.9 |
| article | 390 | b | dark, normal@1 | 9 | 4 | 4 | 1 | 756 | 0.23 | 48.5 |
| article | 390 | b | light, normal@1 | 9 | 4 | 4 | 1 | 756 | 0.23 | 61.9 |
| article | 390 | b | light, text200@1 | 5 | 4 | 4 | 1 | 752 | 0.23 | 61.9 |
| article | 390 | c | dark, normal@1 | 9 | 4 | 4 | 1 | 788 | 0.24 | 48.5 |
| article | 390 | c | light, normal@1 | 9 | 4 | 4 | 1 | 788 | 0.24 | 61.9 |
| article | 390 | c | light, text200@1 | 4 | 4 | 4 | 1 | 804 | 0.24 | 61.9 |
| benchmark | 1440 | a | dark, normal@1 | 11 | 13 | 13 | 4 | 1180 | 0.11 | 52.7 |
| benchmark | 1440 | a | light, normal@1 | 11 | 13 | 13 | 4 | 1180 | 0.11 | 65.0 |
| benchmark | 1440 | a | light, text200@1 | 9 | 5 | 5 | 1 | 448 | 0.07 | 77.5 |
| benchmark | 1440 | b | dark, normal@1 | 11 | 12 | 12 | 4 | 1138 | 0.09 | 48.5 |
| benchmark | 1440 | b | light, normal@1 | 11 | 12 | 12 | 4 | 1138 | 0.09 | 61.9 |
| benchmark | 1440 | b | light, text200@1 | 9 | 4 | 4 | 1 | 276 | 0.02 | 61.9 |
| benchmark | 1440 | c | dark, normal@1 | 11 | 12 | 12 | 4 | 1242 | 0.1 | 48.5 |
| benchmark | 1440 | c | light, normal@1 | 11 | 12 | 12 | 4 | 1242 | 0.1 | 61.9 |
| benchmark | 1440 | c | light, text200@1 | 9 | 4 | 4 | 1 | 344 | 0.03 | 61.9 |
| benchmark | 390 | a | dark, normal@1 | 10 | 9 | 9 | 2 | 714 | 0.28 | 55.5 |
| benchmark | 390 | a | light, normal@1 | 10 | 9 | 9 | 2 | 714 | 0.28 | 67.1 |
| benchmark | 390 | a | light, text200@1 | 6 | 5 | 5 | 1 | 448 | 0.26 | 77.5 |
| benchmark | 390 | b | dark, normal@1 | 11 | 9 | 9 | 3 | 861 | 0.26 | 48.6 |
| benchmark | 390 | b | light, normal@1 | 11 | 9 | 9 | 3 | 861 | 0.26 | 61.1 |
| benchmark | 390 | b | light, text200@1 | 6 | 4 | 4 | 1 | 276 | 0.08 | 61.9 |
| benchmark | 390 | c | dark, normal@1 | 10 | 7 | 7 | 2 | 448 | 0.14 | 48.8 |
| benchmark | 390 | c | light, normal@1 | 10 | 7 | 7 | 2 | 448 | 0.14 | 60.3 |
| benchmark | 390 | c | light, text200@1 | 5 | 4 | 4 | 1 | 344 | 0.1 | 61.9 |
| dashboard | 1440 | a | dark, normal@1 | 19 | 44 | 44 | 9 | 6364 | 0.53 | 51.3 |
| dashboard | 1440 | a | light, normal@1 | 19 | 44 | 44 | 9 | 6364 | 0.53 | 59.9 |
| dashboard | 1440 | a | light, text200@1 | 14 | 19 | 19 | 6 | 3121 | 0.26 | 62.4 |
| dashboard | 1440 | b | dark, normal@1 | 19 | 81 | 84 | 17 | 9356 | 0.79 | 50.9 |
| dashboard | 1440 | b | light, normal@1 | 19 | 81 | 83 | 17 | 9357 | 0.79 | 58.3 |
| dashboard | 1440 | b | light, text200@1 | 14 | 24 | 26 | 8 | 3825 | 0.35 | 66.2 |
| dashboard | 1440 | c | dark, normal@1 | 19 | 44 | 88 | 14 | 4110 | 0.31 | 51.2 |
| dashboard | 1440 | c | light, normal@1 | 19 | 44 | 88 | 14 | 4110 | 0.31 | 64.2 |
| dashboard | 1440 | c | light, text200@1 | 9 | 12 | 12 | 4 | 2066 | 0.16 | 61.9 |
| dashboard | 390 | a | dark, normal@1 | 14 | 21 | 21 | 6 | 2241 | 0.78 | 51.9 |
| dashboard | 390 | a | light, normal@1 | 14 | 21 | 21 | 6 | 2241 | 0.78 | 64.1 |
| dashboard | 390 | a | light, text200@1 | 5 | 5 | 5 | 1 | 378 | 0.19 | 73.9 |
| dashboard | 390 | b | dark, normal@1 | 15 | 28 | 31 | 9 | 3052 | 1.04 | 51.6 |
| dashboard | 390 | b | light, normal@1 | 15 | 28 | 30 | 9 | 3053 | 1.04 | 64.6 |
| dashboard | 390 | b | light, text200@1 | 6 | 4 | 4 | 1 | 212 | 0.06 | 61.9 |
| dashboard | 390 | c | dark, normal@1 | 10 | 16 | 16 | 5 | 1838 | 0.56 | 48.5 |
| dashboard | 390 | c | light, normal@1 | 10 | 16 | 16 | 5 | 1838 | 0.56 | 61.9 |
| dashboard | 390 | c | light, text200@1 | 4 | 4 | 4 | 1 | 344 | 0.1 | 61.9 |
| desktop | 1440 | a | dark, normal@1 | 49 | 63 | 67 | 17 | 18006 | 1.41 | 52.0 |
| desktop | 1440 | a | light, normal@1 | 49 | 63 | 67 | 17 | 18006 | 1.41 | 58.6 |
| desktop | 1440 | a | light, text200@1 | 20 | 11 | 11 | 3 | 3805 | 0.32 | 61.4 |
| desktop | 1440 | b | dark, normal@1 | 54 | 103 | 111 | 19 | 26681 | 2.1 | 51.3 |
| desktop | 1440 | b | light, normal@1 | 54 | 103 | 111 | 19 | 26681 | 2.1 | 59.3 |
| desktop | 1440 | b | light, text200@1 | 24 | 20 | 22 | 7 | 12268 | 0.98 | 64.7 |
| desktop | 1440 | c | dark, normal@1 | 39 | 97 | 168 | 25 | 20248 | 1.56 | 50.5 |
| desktop | 1440 | c | light, normal@1 | 39 | 97 | 168 | 25 | 20248 | 1.56 | 60.0 |
| desktop | 1440 | c | light, text200@1 | 18 | 23 | 31 | 9 | 9666 | 0.76 | 62.4 |
| desktop | 1440 | d | dark, normal@1 | 39 | 97 | 168 | 25 | 20248 | 1.56 | 50.5 |
| desktop | 1440 | d | light, normal@1 | 39 | 97 | 168 | 25 | 20248 | 1.56 | 60.0 |
| form | 1440 | a | dark, normal@1 | 8 | 14 | 14 | 3 | 2383 | 0.18 | 49.6 |
| form | 1440 | a | light, normal@1 | 8 | 14 | 14 | 3 | 2383 | 0.18 | 60.3 |
| form | 1440 | a | light, text200@1 | 4 | 6 | 6 | 2 | 1348 | 0.1 | 59.1 |
| form | 1440 | b | dark, normal@1 | 8 | 15 | 15 | 4 | 2620 | 0.2 | 49.5 |
| form | 1440 | b | light, normal@1 | 8 | 15 | 15 | 4 | 2620 | 0.2 | 60.4 |
| form | 1440 | b | light, text200@1 | 4 | 6 | 6 | 2 | 1386 | 0.11 | 59.2 |
| form | 1440 | c | dark, normal@1 | 5 | 12 | 12 | 3 | 3312 | 0.26 | 49.7 |
| form | 1440 | c | light, normal@1 | 5 | 12 | 12 | 3 | 3312 | 0.26 | 60.1 |
| form | 1440 | c | light, text200@1 | 2 | 0 | 0 | 0 | 0 | 0.0 | 0 |
| form | 1440 | d | dark, normal@1 | 5 | 12 | 12 | 3 | 3312 | 0.26 | 49.7 |
| form | 1440 | d | light, normal@1 | 5 | 12 | 12 | 3 | 3312 | 0.26 | 60.1 |
| form | 390 | a | dark, normal@1 | 5 | 8 | 8 | 2 | 1464 | 0.44 | 48.5 |
| form | 390 | a | light, normal@1 | 5 | 8 | 8 | 2 | 1464 | 0.44 | 61.9 |
| form | 390 | a | light, text200@1 | 2 | 0 | 0 | 0 | 0 | 0.0 | 0 |
| form | 390 | b | dark, normal@1 | 5 | 8 | 8 | 2 | 1512 | 0.46 | 48.5 |
| form | 390 | b | light, normal@1 | 5 | 8 | 8 | 2 | 1512 | 0.46 | 61.9 |
| form | 390 | b | light, text200@1 | 2 | 0 | 0 | 0 | 0 | 0.0 | 0 |
| form | 390 | c | dark, normal@1 | 4 | 7 | 7 | 2 | 1202 | 0.37 | 48.7 |
| form | 390 | c | light, normal@1 | 4 | 7 | 7 | 2 | 1202 | 0.37 | 61.0 |
| form | 390 | c | light, text200@1 | 2 | 0 | 0 | 0 | 0 | 0.0 | 0 |
| form | 390 | d | dark, normal@1 | 4 | 7 | 7 | 2 | 1202 | 0.37 | 48.7 |
| form | 390 | d | light, normal@1 | 4 | 7 | 7 | 2 | 1202 | 0.37 | 61.0 |
| form-sending | 1440 | a | dark, normal@1 | 8 | 0 | 0 | 0 | 0 | 0.0 | 0 |
| form-sending | 1440 | a | light, normal@1 | 8 | 0 | 0 | 0 | 0 | 0.0 | 0 |
| form-sending | 1440 | b | dark, normal@1 | 8 | 6 | 6 | 1 | 1584 | 0.12 | 50.6 |
| form-sending | 1440 | b | light, normal@1 | 8 | 6 | 6 | 1 | 1584 | 0.12 | 57.8 |
| form-sending | 1440 | c | dark, normal@1 | 5 | 12 | 672 | 3 | 3312 | 0.1 | 49.1 |
| form-sending | 1440 | c | light, normal@1 | 5 | 12 | 672 | 3 | 3312 | 0.11 | 58.9 |
| landing | 1440 | a | dark, normal@1 | 10 | 14 | 14 | 4 | 788 | 0.06 | 48.0 |
| landing | 1440 | a | light, normal@1 | 10 | 14 | 14 | 4 | 788 | 0.06 | 48.0 |
| landing | 1440 | a | light, text200@1 | 10 | 9 | 9 | 4 | 1089 | 0.08 | 49.1 |
| landing | 1440 | b | dark, normal@1 | 10 | 13 | 13 | 4 | 838 | 0.06 | 48.5 |
| landing | 1440 | b | light, normal@1 | 10 | 13 | 13 | 4 | 838 | 0.06 | 48.5 |
| landing | 1440 | b | light, text200@1 | 10 | 11 | 11 | 4 | 1242 | 0.1 | 49.1 |
| landing | 1440 | c | dark, normal@1 | 10 | 15 | 15 | 4 | 1966 | 0.15 | 49.0 |
| landing | 1440 | c | light, normal@1 | 10 | 15 | 15 | 4 | 1966 | 0.15 | 49.0 |
| landing | 1440 | c | light, text200@1 | 8 | 8 | 8 | 2 | 956 | 0.07 | 48.8 |
| landing | 390 | a | dark, normal@1 | 10 | 13 | 13 | 4 | 774 | 0.24 | 48.5 |
| landing | 390 | a | light, normal@1 | 10 | 13 | 13 | 4 | 774 | 0.24 | 48.5 |
| landing | 390 | a | light, text200@1 | 5 | 8 | 8 | 2 | 764 | 0.23 | 48.8 |
| landing | 390 | b | dark, normal@1 | 10 | 13 | 13 | 4 | 838 | 0.25 | 48.7 |
| landing | 390 | b | light, normal@1 | 10 | 13 | 13 | 4 | 838 | 0.25 | 48.7 |
| landing | 390 | b | light, text200@1 | 5 | 8 | 8 | 2 | 836 | 0.25 | 48.8 |
| landing | 390 | c | dark, normal@1 | 10 | 12 | 12 | 4 | 928 | 0.28 | 48.8 |
| landing | 390 | c | light, normal@1 | 10 | 12 | 12 | 4 | 928 | 0.28 | 48.8 |
| landing | 390 | c | light, text200@1 | 3 | 7 | 7 | 2 | 792 | 0.24 | 48.9 |
| settings | 1440 | a | dark, normal@1 | 21 | 22 | 22 | 6 | 4383 | 0.36 | 52.0 |
| settings | 1440 | a | light, normal@1 | 21 | 22 | 22 | 6 | 4383 | 0.36 | 59.2 |
| settings | 1440 | a | light, text200@1 | 7 | 8 | 8 | 2 | 2180 | 0.17 | 61.9 |
| settings | 1440 | b | dark, normal@1 | 21 | 27 | 27 | 8 | 4956 | 0.44 | 54.8 |
| settings | 1440 | b | light, normal@1 | 21 | 27 | 27 | 8 | 4956 | 0.44 | 61.9 |
| settings | 1440 | b | light, text200@1 | 7 | 9 | 9 | 2 | 2391 | 0.18 | 61.7 |
| settings | 1440 | c | dark, normal@1 | 17 | 30 | 76 | 7 | 4346 | 0.33 | 50.6 |
| settings | 1440 | c | light, normal@1 | 17 | 30 | 76 | 7 | 4346 | 0.33 | 62.1 |
| settings | 1440 | c | light, text200@1 | 6 | 16 | 108 | 4 | 3364 | 0.24 | 61.5 |
| settings | 1440 | d | dark, normal@1 | 17 | 30 | 76 | 7 | 4346 | 0.33 | 50.6 |
| settings | 1440 | d | light, normal@1 | 17 | 30 | 76 | 7 | 4346 | 0.33 | 62.1 |
| settings | 390 | a | dark, normal@1 | 12 | 9 | 9 | 2 | 1178 | 0.37 | 49.3 |
| settings | 390 | a | light, normal@1 | 12 | 9 | 9 | 2 | 1178 | 0.37 | 62.5 |
| settings | 390 | a | light, text200@1 | 3 | 4 | 4 | 1 | 708 | 0.22 | 61.9 |
| settings | 390 | b | dark, normal@1 | 12 | 10 | 10 | 2 | 1317 | 0.44 | 50.1 |
| settings | 390 | b | light, normal@1 | 12 | 10 | 10 | 2 | 1317 | 0.44 | 62.9 |
| settings | 390 | b | light, text200@1 | 3 | 4 | 4 | 1 | 752 | 0.23 | 61.9 |
| settings | 390 | c | dark, normal@1 | 9 | 18 | 64 | 4 | 2476 | 0.71 | 48.7 |
| settings | 390 | c | light, normal@1 | 9 | 18 | 64 | 4 | 2476 | 0.71 | 60.7 |
| settings | 390 | c | light, text200@1 | 3 | 4 | 4 | 1 | 804 | 0.24 | 61.9 |
| settings | 390 | d | dark, normal@1 | 9 | 18 | 64 | 4 | 2476 | 0.71 | 48.7 |
| settings | 390 | d | light, normal@1 | 9 | 18 | 64 | 4 | 2476 | 0.71 | 60.7 |

## Targets

| Page | Width | Solution | Mode | Targets | Smallest side, px | Under 44 | Under 24 | Under 24 and crowded | Touching another | Covered | Scrolls sideways |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| article | 1440 | a | dark, normal@1 | 36 | 7.5 | 22 | 2 | 0 | 19 | 0 | no |
| article | 1440 | a | light, normal@1 | 36 | 7.5 | 22 | 2 | 0 | 19 | 0 | no |
| article | 1440 | a | light, text200@1 | 36 | 13.5 | 2 | 2 | 0 | 21 | 0 | no |
| article | 1440 | b | dark, normal@1 | 36 | 7 | 26 | 2 | 0 | 18 | 0 | no |
| article | 1440 | b | light, normal@1 | 36 | 7 | 26 | 2 | 0 | 18 | 0 | no |
| article | 1440 | b | light, text200@1 | 36 | 13 | 2 | 2 | 0 | 20 | 0 | no |
| article | 1440 | c | dark, normal@1 | 36 | 7 | 5 | 2 | 0 | 18 | 0 | no |
| article | 1440 | c | light, normal@1 | 36 | 7 | 5 | 2 | 0 | 18 | 0 | no |
| article | 1440 | c | light, text200@1 | 36 | 13 | 2 | 2 | 0 | 18 | 0 | no |
| article | 390 | a | dark, normal@1 | 36 | 7 | 25 | 2 | 0 | 25 | 0 | no |
| article | 390 | a | light, normal@1 | 36 | 7 | 25 | 2 | 0 | 25 | 0 | no |
| article | 390 | a | light, text200@1 | 36 | 13 | 2 | 2 | 0 | 26 | 0 | no |
| article | 390 | b | dark, normal@1 | 36 | 7 | 25 | 2 | 0 | 26 | 0 | no |
| article | 390 | b | light, normal@1 | 36 | 7 | 25 | 2 | 0 | 26 | 0 | no |
| article | 390 | b | light, text200@1 | 36 | 13 | 2 | 2 | 0 | 26 | 0 | no |
| article | 390 | c | dark, normal@1 | 36 | 7 | 3 | 2 | 0 | 24 | 0 | no |
| article | 390 | c | light, normal@1 | 36 | 7 | 3 | 2 | 0 | 24 | 0 | no |
| article | 390 | c | light, text200@1 | 36 | 13 | 2 | 2 | 0 | 26 | 0 | no |
| benchmark | 1440 | a | dark, normal@1 | 24 | 28 | 2 | 0 | 0 | 0 | 0 | no |
| benchmark | 1440 | a | light, normal@1 | 24 | 28 | 2 | 0 | 0 | 0 | 0 | no |
| benchmark | 1440 | a | light, text200@1 | 24 | 56 | 0 | 0 | 0 | 0 | 0 | no |
| benchmark | 1440 | b | dark, normal@1 | 24 | 28 | 2 | 0 | 0 | 6 | 0 | no |
| benchmark | 1440 | b | light, normal@1 | 24 | 28 | 2 | 0 | 0 | 6 | 0 | no |
| benchmark | 1440 | b | light, text200@1 | 24 | 56 | 0 | 0 | 0 | 6 | 0 | no |
| benchmark | 1440 | c | dark, normal@1 | 24 | 42 | 1 | 0 | 0 | 6 | 0 | no |
| benchmark | 1440 | c | light, normal@1 | 24 | 42 | 1 | 0 | 0 | 6 | 0 | no |
| benchmark | 1440 | c | light, text200@1 | 24 | 86 | 0 | 0 | 0 | 6 | 0 | no |
| benchmark | 390 | a | dark, normal@1 | 24 | 28 | 2 | 0 | 0 | 2 | 0 | no |
| benchmark | 390 | a | light, normal@1 | 24 | 28 | 2 | 0 | 0 | 2 | 0 | no |
| benchmark | 390 | a | light, text200@1 | 24 | 56 | 0 | 0 | 0 | 8 | 0 | no |
| benchmark | 390 | b | dark, normal@1 | 24 | 28 | 2 | 0 | 0 | 8 | 0 | no |
| benchmark | 390 | b | light, normal@1 | 24 | 28 | 2 | 0 | 0 | 8 | 0 | no |
| benchmark | 390 | b | light, text200@1 | 24 | 56 | 0 | 0 | 0 | 12 | 0 | no |
| benchmark | 390 | c | dark, normal@1 | 24 | 42 | 1 | 0 | 0 | 9 | 0 | no |
| benchmark | 390 | c | light, normal@1 | 24 | 42 | 1 | 0 | 0 | 9 | 0 | no |
| benchmark | 390 | c | light, text200@1 | 24 | 86 | 0 | 0 | 0 | 16 | 0 | no |
| dashboard | 1440 | a | dark, normal@1 | 90 | 28 | 3 | 0 | 0 | 9 | 0 | no |
| dashboard | 1440 | a | light, normal@1 | 90 | 28 | 3 | 0 | 0 | 9 | 0 | no |
| dashboard | 1440 | a | light, text200@1 | 87 | 56 | 0 | 0 | 0 | 7 | 0 | no |
| dashboard | 1440 | b | dark, normal@1 | 90 | 28 | 70 | 0 | 0 | 7 | 0 | no |
| dashboard | 1440 | b | light, normal@1 | 90 | 28 | 70 | 0 | 0 | 7 | 0 | no |
| dashboard | 1440 | b | light, text200@1 | 90 | 56 | 0 | 0 | 0 | 7 | 0 | no |
| dashboard | 1440 | c | dark, normal@1 | 90 | 42 | 1 | 0 | 0 | 3 | 0 | no |
| dashboard | 1440 | c | light, normal@1 | 90 | 42 | 1 | 0 | 0 | 3 | 0 | no |
| dashboard | 1440 | c | light, text200@1 | 90 | 86 | 0 | 0 | 0 | 11 | 0 | no |
| dashboard | 390 | a | dark, normal@1 | 87 | 28 | 3 | 0 | 0 | 10 | 0 | no |
| dashboard | 390 | a | light, normal@1 | 87 | 28 | 3 | 0 | 0 | 10 | 0 | no |
| dashboard | 390 | a | light, text200@1 | 87 | 56 | 0 | 0 | 0 | 13 | 0 | yes |
| dashboard | 390 | b | dark, normal@1 | 90 | 28 | 70 | 0 | 0 | 10 | 0 | no |
| dashboard | 390 | b | light, normal@1 | 90 | 28 | 70 | 0 | 0 | 10 | 0 | no |
| dashboard | 390 | b | light, text200@1 | 68 | 56 | 0 | 0 | 0 | 6 | 22 | yes |
| dashboard | 390 | c | dark, normal@1 | 90 | 42 | 1 | 0 | 0 | 22 | 0 | no |
| dashboard | 390 | c | light, normal@1 | 90 | 42 | 1 | 0 | 0 | 22 | 0 | no |
| dashboard | 390 | c | light, text200@1 | 88 | 86 | 0 | 0 | 0 | 8 | 0 | yes |
| desktop | 1440 | a | dark, forced@1 | 59 | 42 | 2 | 0 | 0 | 41 | 0 | no |
| desktop | 1440 | a | dark, normal@1 | 59 | 42 | 2 | 0 | 0 | 41 | 0 | no |
| desktop | 1440 | a | light, forced@1 | 59 | 42 | 2 | 0 | 0 | 41 | 0 | no |
| desktop | 1440 | a | light, normal@1 | 59 | 42 | 2 | 0 | 0 | 41 | 0 | no |
| desktop | 1440 | a | light, text200@1 | 59 | 86 | 0 | 0 | 0 | 41 | 0 | no |
| desktop | 1440 | b | dark, forced@1 | 59 | 34 | 56 | 0 | 0 | 44 | 0 | no |
| desktop | 1440 | b | dark, normal@1 | 59 | 34 | 56 | 0 | 0 | 44 | 0 | no |
| desktop | 1440 | b | light, forced@1 | 59 | 34 | 56 | 0 | 0 | 44 | 0 | no |
| desktop | 1440 | b | light, normal@1 | 59 | 34 | 56 | 0 | 0 | 44 | 0 | no |
| desktop | 1440 | b | light, text200@1 | 59 | 70 | 0 | 0 | 0 | 44 | 0 | no |
| desktop | 1440 | c | dark, forced@1 | 59 | 42 | 2 | 0 | 0 | 45 | 0 | no |
| desktop | 1440 | c | dark, normal@1 | 59 | 42 | 2 | 0 | 0 | 45 | 0 | no |
| desktop | 1440 | c | light, forced@1 | 59 | 42 | 2 | 0 | 0 | 45 | 0 | no |
| desktop | 1440 | c | light, normal@1 | 59 | 42 | 2 | 0 | 0 | 45 | 0 | no |
| desktop | 1440 | c | light, text200@1 | 59 | 86 | 0 | 0 | 0 | 45 | 0 | no |
| desktop | 1440 | d | dark, normal@1 | 59 | 42 | 2 | 0 | 0 | 45 | 0 | no |
| desktop | 1440 | d | light, normal@1 | 59 | 42 | 2 | 0 | 0 | 45 | 0 | no |
| form | 1440 | a | dark, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 18 | 0 | no |
| form | 1440 | a | dark, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 18 | 0 | no |
| form | 1440 | a | light, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 18 | 0 | no |
| form | 1440 | a | light, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 18 | 0 | no |
| form | 1440 | a | light, text200@1 | 55 | 87.5 | 0 | 0 | 0 | 18 | 0 | no |
| form | 1440 | b | dark, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 1440 | b | dark, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 1440 | b | light, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 1440 | b | light, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 1440 | b | light, text200@1 | 55 | 87.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 1440 | c | dark, forced@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 1440 | c | dark, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 1440 | c | light, forced@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 1440 | c | light, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 1440 | c | light, text200@1 | 55 | 88 | 0 | 0 | 0 | 15 | 0 | no |
| form | 1440 | d | dark, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 1440 | d | light, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 390 | a | dark, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | a | dark, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | a | light, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | a | light, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | a | light, text200@1 | 55 | 56 | 0 | 0 | 0 | 16 | 0 | no |
| form | 390 | b | dark, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | b | dark, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | b | light, forced@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | b | light, normal@1 | 55 | 43.5 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | b | light, text200@1 | 55 | 64 | 0 | 0 | 0 | 14 | 0 | no |
| form | 390 | c | dark, forced@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 390 | c | dark, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 390 | c | light, forced@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 390 | c | light, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 390 | c | light, text200@1 | 55 | 56 | 0 | 0 | 0 | 19 | 0 | no |
| form | 390 | d | dark, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form | 390 | d | light, normal@1 | 55 | 44 | 0 | 0 | 0 | 15 | 0 | no |
| form-sending | 1440 | a | dark, normal@1 | 3 | 44 | 0 | 0 | 0 | 0 | 0 | no |
| form-sending | 1440 | a | light, normal@1 | 3 | 44 | 0 | 0 | 0 | 0 | 0 | no |
| form-sending | 1440 | b | dark, normal@1 | 3 | 44 | 0 | 0 | 0 | 0 | 0 | no |
| form-sending | 1440 | b | light, normal@1 | 3 | 44 | 0 | 0 | 0 | 0 | 0 | no |
| form-sending | 1440 | c | dark, normal@1 | 3 | 44 | 0 | 0 | 0 | 0 | 0 | no |
| form-sending | 1440 | c | light, normal@1 | 3 | 44 | 0 | 0 | 0 | 0 | 0 | no |
| landing | 1440 | a | dark, normal@1 | 41 | 28 | 4 | 0 | 0 | 21 | 0 | no |
| landing | 1440 | a | light, normal@1 | 41 | 28 | 4 | 0 | 0 | 21 | 0 | no |
| landing | 1440 | a | light, text200@1 | 41 | 56 | 0 | 0 | 0 | 22 | 0 | no |
| landing | 1440 | b | dark, normal@1 | 41 | 28 | 4 | 0 | 0 | 21 | 0 | no |
| landing | 1440 | b | light, normal@1 | 41 | 28 | 4 | 0 | 0 | 21 | 0 | no |
| landing | 1440 | b | light, text200@1 | 41 | 56 | 0 | 0 | 0 | 21 | 0 | no |
| landing | 1440 | c | dark, normal@1 | 41 | 43.5 | 0 | 0 | 0 | 21 | 0 | no |
| landing | 1440 | c | light, normal@1 | 41 | 43.5 | 0 | 0 | 0 | 21 | 0 | no |
| landing | 1440 | c | light, text200@1 | 41 | 87.5 | 0 | 0 | 0 | 21 | 0 | no |
| landing | 390 | a | dark, normal@1 | 41 | 28 | 4 | 0 | 0 | 28 | 0 | no |
| landing | 390 | a | light, normal@1 | 41 | 28 | 4 | 0 | 0 | 28 | 0 | no |
| landing | 390 | a | light, text200@1 | 41 | 55.5 | 0 | 0 | 0 | 30 | 0 | yes |
| landing | 390 | b | dark, normal@1 | 41 | 28 | 4 | 0 | 0 | 25 | 0 | no |
| landing | 390 | b | light, normal@1 | 41 | 28 | 4 | 0 | 0 | 25 | 0 | no |
| landing | 390 | b | light, text200@1 | 39 | 55.5 | 0 | 0 | 0 | 28 | 2 | yes |
| landing | 390 | c | dark, normal@1 | 41 | 43.5 | 0 | 0 | 0 | 26 | 0 | no |
| landing | 390 | c | light, normal@1 | 41 | 43.5 | 0 | 0 | 0 | 26 | 0 | no |
| landing | 390 | c | light, text200@1 | 41 | 55.5 | 0 | 0 | 0 | 30 | 0 | yes |
| settings | 1440 | a | dark, forced@1 | 52 | 38.5 | 2 | 0 | 0 | 19 | 0 | no |
| settings | 1440 | a | dark, normal@1 | 52 | 38.5 | 2 | 0 | 0 | 19 | 0 | no |
| settings | 1440 | a | light, forced@1 | 52 | 38.5 | 2 | 0 | 0 | 19 | 0 | no |
| settings | 1440 | a | light, normal@1 | 52 | 38.5 | 2 | 0 | 0 | 19 | 0 | no |
| settings | 1440 | a | light, text200@1 | 52 | 71.5 | 0 | 0 | 0 | 19 | 0 | no |
| settings | 1440 | b | dark, forced@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | b | dark, normal@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | b | light, forced@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | b | light, normal@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | b | light, text200@1 | 52 | 71.5 | 0 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | c | dark, forced@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | c | dark, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | c | light, forced@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | c | light, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | c | light, text200@1 | 52 | 86 | 0 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | d | dark, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 1440 | d | light, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 390 | a | dark, forced@1 | 52 | 38.5 | 3 | 0 | 0 | 15 | 0 | no |
| settings | 390 | a | dark, normal@1 | 52 | 38.5 | 3 | 0 | 0 | 15 | 0 | no |
| settings | 390 | a | light, forced@1 | 52 | 38.5 | 3 | 0 | 0 | 15 | 0 | no |
| settings | 390 | a | light, normal@1 | 52 | 38.5 | 3 | 0 | 0 | 15 | 0 | no |
| settings | 390 | a | light, text200@1 | 52 | 72 | 0 | 0 | 0 | 19 | 0 | yes |
| settings | 390 | b | dark, forced@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 390 | b | dark, normal@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 390 | b | light, forced@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 390 | b | light, normal@1 | 52 | 38.5 | 2 | 0 | 0 | 15 | 0 | no |
| settings | 390 | b | light, text200@1 | 52 | 72 | 0 | 0 | 0 | 15 | 0 | yes |
| settings | 390 | c | dark, forced@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 390 | c | dark, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 390 | c | light, forced@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 390 | c | light, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 390 | c | light, text200@1 | 52 | 71.5 | 0 | 0 | 0 | 19 | 0 | yes |
| settings | 390 | d | dark, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |
| settings | 390 | d | light, normal@1 | 52 | 42 | 1 | 0 | 0 | 15 | 0 | no |

## What covers

| Page | Opened | Cover | Solution | Mode | Edge | Ground | Shadow | Corner | Border against what it covers, Lc: median | least | Points over Lc 45, % | The same over the cover below, % | Step of ground, Lc | Strongest behind, before and after, Lc | Page behind changed, % | Words in sight before | Blanked with nothing over them | Cut by an edge | By each cover in turn: in sight, blanked, covered, cut |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| benchmark | list | #against | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 52.4 | 99 |  | 0.0 | 96.0 → 96.0 | 15.9 | 217 | 0 | 3 | 217, 0, 11, 3 |
| benchmark | list | #against | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 15.6 | 217 | 0 | 3 | 217, 0, 11, 3 |
| benchmark | list | #against | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 22.7 | 56 | 0 | 1 | 56, 0, 5, 1 |
| benchmark | list | #against | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.2 | 49.3 | 100 |  | 0.0 | 96.0 → 96.0 | 16.0 | 220 | 0 | 2 | 220, 0, 6, 2 |
| benchmark | list | #against | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 62.9 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 15.6 | 220 | 0 | 2 | 220, 0, 6, 2 |
| benchmark | list | #against | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 62.9 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 22.9 | 62 | 0 | 0 | 62, 0, 5, 0 |
| benchmark | list | #against | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 11.7 | 144 | 24 | 0 | 144, 24, 6, 0 |
| benchmark | list | #against | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 11.5 | 144 | 24 | 0 | 144, 24, 6, 0 |
| benchmark | list | #against | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 19.5 | 51 | 20 | 0 | 51, 20, 5, 0 |
| controls-covers | dialog | #confirm | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 7.5 | 6.8 | 97 | 0 | 2 | 97, 0, 30, 2 |
| controls-covers | dialog | #confirm | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 96.1 | 96.1 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 97 | 0 | 2 | 97, 0, 30, 2 |
| controls-covers | dialog | #confirm | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 32.9 | 6.7 | 97 | 0 | 2 | 97, 0, 30, 2 |
| controls-covers | dialog | #confirm | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 98.2 | 98.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 97 | 0 | 2 | 97, 0, 30, 2 |
| controls-covers | dialog | #confirm | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 57.9 | 9.5 | 71 | 0 | 2 | 71, 0, 3, 2 |
| controls-covers | dialog | #confirm | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.6 | 51.6 | 99 |  | 0.0 | 96.0 → 52.0 | 100.0 | 71 | 0 | 2 | 71, 0, 3, 2 |
| controls-covers | dialog | #confirm | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 87.2 | 9.2 | 71 | 0 | 2 | 71, 0, 3, 2 |
| controls-covers | dialog | #confirm | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 49.9 | 46.0 | 100 |  | 49.9 | 96.8 → 54.8 | 100.0 | 71 | 0 | 2 | 71, 0, 3, 2 |
| controls-covers | dialog | #confirm | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 6.0 | 88 | 24 | 0 | 88, 24, 23, 0 |
| controls-covers | dialog | #confirm | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 61.0 | 8.3 | 88 | 24 | 0 | 88, 24, 23, 0 |
| controls-covers | dialog | #confirm | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 5.8 | 88 | 24 | 0 | 88, 24, 23, 0 |
| controls-covers | dialog | #confirm | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 69.8 | 8.5 | 88 | 24 | 0 | 88, 24, 23, 0 |
| controls-covers | dialog | #confirm | d | dark, normal@1 | 1px solid | #121319 | yes | 0px | 54.2 | 54.2 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 88 | 0 | 19 | 88, 0, 23, 19 |
| controls-covers | dialog | #confirm | d | light, normal@1 | 1px solid | #f3f1f4 | yes | 0px | 61.3 | 61.3 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 88 | 0 | 19 | 88, 0, 23, 19 |
| controls-covers | menu | #more | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 6.7 | 100 | 0 | 2 | 100, 0, 28, 2 |
| controls-covers | menu | #more | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 52.4 | 100 |  | 0.0 | 96.0 → 96.0 | 10.5 | 100 | 0 | 2 | 100, 0, 28, 2 |
| controls-covers | menu | #more | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 6.6 | 100 | 0 | 2 | 100, 0, 28, 2 |
| controls-covers | menu | #more | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 10.5 | 100 | 0 | 2 | 100, 0, 28, 2 |
| controls-covers | menu | #more | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 8.4 | 69 | 0 | 1 | 69, 0, 18, 1 |
| controls-covers | menu | #more | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.2 | 49.5 | 100 |  | 0.0 | 96.0 → 96.0 | 14.4 | 69 | 0 | 1 | 69, 0, 18, 1 |
| controls-covers | menu | #more | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 8.2 | 69 | 0 | 1 | 69, 0, 18, 1 |
| controls-covers | menu | #more | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 63.6 | 62.9 | 100 |  | 0.0 | 96.8 → 96.8 | 14.5 | 69 | 0 | 1 | 69, 0, 18, 1 |
| controls-covers | menu | #more | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 5.8 | 86 | 19 | 0 | 86, 19, 16, 0 |
| controls-covers | menu | #more | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 8.3 | 86 | 19 | 0 | 86, 19, 16, 0 |
| controls-covers | menu | #more | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 5.7 | 86 | 19 | 0 | 86, 19, 16, 0 |
| controls-covers | menu | #more | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 8.4 | 86 | 19 | 0 | 86, 19, 16, 0 |
| controls-covers | menu | #more | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 8.3 | 86 | 19 | 0 | 86, 19, 16, 0 |
| controls-covers | menu | #more | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 8.4 | 86 | 19 | 0 | 86, 19, 16, 0 |
| controls-covers | popover | #legend | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 98.9 | 100 |  | 0.0 | 107.9 → 107.9 | 7.6 | 100 | 0 | 2 | 100, 0, 9, 2 |
| controls-covers | popover | #legend | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 52.4 | 99 |  | 0.0 | 96.0 → 96.0 | 12.1 | 100 | 0 | 2 | 100, 0, 9, 2 |
| controls-covers | popover | #legend | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 102.6 | 100 |  | 0.0 | 106.0 → 106.0 | 7.4 | 100 | 0 | 2 | 100, 0, 9, 2 |
| controls-covers | popover | #legend | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 99 |  | 0.0 | 96.8 → 96.8 | 12.2 | 100 | 0 | 2 | 100, 0, 9, 2 |
| controls-covers | popover | #legend | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 8.7 | 69 | 0 | 7 | 69, 0, 0, 7 |
| controls-covers | popover | #legend | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.2 | 49.5 | 100 |  | 0.0 | 96.0 → 96.0 | 15.0 | 69 | 0 | 7 | 69, 0, 0, 7 |
| controls-covers | popover | #legend | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 8.5 | 69 | 0 | 7 | 69, 0, 0, 7 |
| controls-covers | popover | #legend | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 63.6 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 15.0 | 69 | 0 | 7 | 69, 0, 0, 7 |
| controls-covers | popover | #legend | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 6.3 | 86 | 13 | 0 | 86, 13, 5, 0 |
| controls-covers | popover | #legend | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 9.2 | 86 | 13 | 0 | 86, 13, 5, 0 |
| controls-covers | popover | #legend | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 6.1 | 86 | 13 | 0 | 86, 13, 5, 0 |
| controls-covers | popover | #legend | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 9.2 | 86 | 13 | 0 | 86, 13, 5, 0 |
| controls-covers | popover | #legend | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 9.2 | 86 | 13 | 0 | 86, 13, 5, 0 |
| controls-covers | popover | #legend | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 9.2 | 86 | 13 | 0 | 86, 13, 5, 0 |
| controls-covers | tip | #tip | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 6px | 107.9 | 107.7 | 100 |  | 0.0 | 107.9 → 107.9 | 7.6 | 100 | 0 | 0 | 100, 0, 0, 0 |
| controls-covers | tip | #tip | a | dark, normal@1 | 1px solid | #121319 | no | 6px | 51.1 | 51.1 | 99 |  | 0.0 | 96.0 → 96.0 | 12.4 | 100 | 0 | 0 | 100, 0, 0, 0 |
| controls-covers | tip | #tip | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 6px | 107.9 | 107.6 | 100 |  | 0.0 | 106.0 → 106.0 | 7.4 | 100 | 0 | 0 | 100, 0, 0, 0 |
| controls-covers | tip | #tip | a | light, normal@1 | 1px solid | #f3f1f4 | no | 6px | 63.6 | 63.6 | 99 |  | 0.0 | 96.8 → 96.8 | 12.4 | 100 | 0 | 0 | 100, 0, 0, 0 |
| controls-covers | tip | #tip | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 6px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 9.0 | 69 | 0 | 0 | 69, 0, 0, 0 |
| controls-covers | tip | #tip | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 6px | 51.2 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 16.0 | 69 | 0 | 0 | 69, 0, 0, 0 |
| controls-covers | tip | #tip | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 6px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 8.8 | 69 | 0 | 0 | 69, 0, 0, 0 |
| controls-covers | tip | #tip | b | light, normal@1 | 1px solid | #fdfbfe | yes | 6px | 63.6 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 16.0 | 69 | 0 | 0 | 69, 0, 0, 0 |
| controls-covers | tip | #tip | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 6.7 | 86 | 0 | 0 | 86, 0, 0, 0 |
| controls-covers | tip | #tip | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 9.8 | 86 | 0 | 0 | 86, 0, 0, 0 |
| controls-covers | tip | #tip | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 6.5 | 86 | 0 | 0 | 86, 0, 0, 0 |
| controls-covers | tip | #tip | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 9.8 | 86 | 0 | 0 | 86, 0, 0, 0 |
| controls-covers | tip | #tip | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 9.8 | 86 | 0 | 0 | 86, 0, 0, 0 |
| controls-covers | tip | #tip | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 9.8 | 86 | 0 | 0 | 86, 0, 0, 0 |
| dashboard | dialog | #delete-logs | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 96.1 | 89.3 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 143 | 0 | 1 | 143, 0, 12, 1 |
| dashboard | dialog | #delete-logs | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 98.2 | 77.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 143 | 0 | 1 | 143, 0, 12, 1 |
| dashboard | dialog | #delete-logs | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 98.2 | 98.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 32 | 0 | 2 | 32, 0, 18, 2 |
| dashboard | dialog | #delete-logs | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.6 | 51.6 | 99 |  | 0.0 | 96.0 → 52.0 | 100.0 | 143 | 0 | 7 | 143, 0, 12, 7 |
| dashboard | dialog | #delete-logs | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 49.9 | 46.0 | 100 |  | 49.9 | 96.8 → 54.8 | 100.0 | 143 | 0 | 7 | 143, 0, 12, 7 |
| dashboard | dialog | #delete-logs | b | light, text200@1 | 1px solid | #f3f1f4 | yes | 16px | 49.9 | 46.0 | 100 |  | 49.9 | 96.8 → 54.9 | 100.0 | 35 | 0 | 6 | 35, 0, 18, 6 |
| dashboard | dialog | #delete-logs | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 61.0 | 9.3 | 89 | 32 | 0 | 89, 32, 17, 0 |
| dashboard | dialog | #delete-logs | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 82.3 | 9.2 | 89 | 32 | 0 | 89, 32, 17, 0 |
| dashboard | dialog | #delete-logs | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 69.8 | 18.0 | 32 | 5 | 0 | 32, 5, 20, 0 |
| dashboard | menu | #run-more | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 54.1 | 98 |  | 0.0 | 96.0 → 96.0 | 18.3 | 159 | 0 | 6 | 159, 0, 14, 6 |
| dashboard | menu | #run-more | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 62.4 | 98 |  | 0.0 | 96.8 → 96.8 | 18.0 | 159 | 0 | 6 | 159, 0, 14, 6 |
| dashboard | menu | #run-more | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 25.8 | 34 | 0 | 3 | 34, 0, 4, 3 |
| dashboard | menu | #run-more | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.2 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 16.7 | 151 | 0 | 7 | 151, 0, 7, 7 |
| dashboard | menu | #run-more | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 62.9 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 16.5 | 151 | 0 | 7 | 151, 0, 7, 7 |
| dashboard | menu | #run-more | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 62.9 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 31.8 | 44 | 0 | 0 | 44, 0, 3, 0 |
| dashboard | menu | #run-more | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 29.8 | 108 | 9 | 0 | 108, 9, 4, 0 |
| dashboard | menu | #run-more | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 29.7 | 108 | 9 | 0 | 108, 9, 4, 0 |
| dashboard | menu | #run-more | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 17.9 | 45 | 20 | 0 | 45, 20, 6, 0 |
| desktop | list | #light-step | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 1.7 | 168 | 0 | 1 | 168, 0, 6, 1 |
| desktop | list | #light-step | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 52.4 | 100 |  | 0.0 | 96.0 → 96.0 | 5.0 | 168 | 0 | 1 | 168, 0, 6, 1 |
| desktop | list | #light-step | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 1.7 | 168 | 0 | 1 | 168, 0, 6, 1 |
| desktop | list | #light-step | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 5.0 | 168 | 0 | 1 | 168, 0, 6, 1 |
| desktop | list | #light-step | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 46.2 | 10 | 0 | 1 | 10, 0, 6, 1 |
| desktop | list | #light-step | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 0.0 | 222 | 0 | 2 | 222, 0, 7, 2 |
| desktop | list | #light-step | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.2 | 49.5 | 100 |  | 0.0 | 96.0 → 96.0 | 0.0 | 222 | 0 | 2 | 222, 0, 7, 2 |
| desktop | list | #light-step | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 0.0 | 222 | 0 | 2 | 222, 0, 7, 2 |
| desktop | list | #light-step | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 62.9 | 62.9 | 100 |  | 0.0 | 96.8 → 96.8 | 0.0 | 222 | 0 | 2 | 222, 0, 7, 2 |
| desktop | list | #light-step | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 62.9 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 40.6 | 14 | 0 | 1 | 14, 0, 9, 1 |
| desktop | list | #light-step | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 2.0 | 158 | 25 | 0 | 158, 25, 4, 0 |
| desktop | list | #light-step | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 5.2 | 158 | 25 | 0 | 158, 25, 4, 0 |
| desktop | list | #light-step | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 2.0 | 158 | 25 | 0 | 158, 25, 4, 0 |
| desktop | list | #light-step | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 5.2 | 158 | 25 | 0 | 158, 25, 4, 0 |
| desktop | list | #light-step | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 45.3 | 10 | 3 | 0 | 10, 3, 4, 0 |
| desktop | list | #light-step | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 5.2 | 158 | 25 | 0 | 158, 25, 4, 0 |
| desktop | list | #light-step | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 5.2 | 158 | 25 | 0 | 158, 25, 4, 0 |
| desktop | windows | #compare | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 78.6 | 100 | 100 | 0.0 | 107.9 → 107.9 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 96.0 | 69.9 | 100 | 100 | 0.0 | 96.0 → 96.0 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 74.2 | 100 | 100 | 0.0 | 106.0 → 106.0 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 98.2 | 63.9 | 100 | 100 | 0.0 | 96.8 → 96.8 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 98.2 | 98.2 | 100 | 100 | 0.0 | 96.8 → 96.8 | 37.8 | 82 | 0 | 14 | 43, 0, 18, 9; 53, 0, 18, 4; 46, 0, 2, 2 |
| desktop | windows | #compare | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 93.0 | 100 | 100 | 0.0 | 107.9 → 107.9 | 0.0 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.2 | 49.5 | 99 | 100 | 0.0 | 96.0 → 96.0 | 4.7 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 96.3 | 100 | 100 | 0.0 | 106.0 → 106.0 | 0.0 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 61.6 | 41.6 | 94 | 100 | 0.0 | 96.8 → 96.8 | 4.7 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare | b | light, text200@1 | 1px solid | #f3f1f4 | yes | 16px | 61.6 | 54.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 42.1 | 96 | 0 | 9 | 45, 0, 19, 6; 55, 0, 19, 1; 58, 0, 11, 4 |
| desktop | windows | #compare | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 107.9 | 0.4 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 96.0 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 106.0 | 0.4 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 50.5 | 69 | 13 | 4 | 35, 0, 17, 5; 40, 0, 15, 5; 37, 13, 4, 0 |
| desktop | windows | #compare | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 96.0 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare-more | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 107.9 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare-more | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 52.4 | 99 | 100 | 0.0 | 96.0 → 96.0 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare-more | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 106.0 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare-more | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #compare-more | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 37.8 | 82 | 0 | 14 | 43, 0, 18, 9; 53, 0, 18, 4; 46, 0, 2, 2 |
| desktop | windows | #compare-more | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 107.9 | 0.0 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare-more | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.1 | 49.3 | 100 | 100 | 0.0 | 96.0 → 96.0 | 4.7 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare-more | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 106.0 | 0.0 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare-more | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 63.6 | 59.7 | 100 | 100 | 0.0 | 96.8 → 96.8 | 4.7 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #compare-more | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 62.9 | 59.7 | 100 | 100 | 0.0 | 96.8 → 96.8 | 42.1 | 96 | 0 | 9 | 45, 0, 19, 6; 55, 0, 19, 1; 58, 0, 11, 4 |
| desktop | windows | #compare-more | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 107.9 | 0.4 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare-more | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 96.0 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare-more | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 106.0 | 0.4 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare-more | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare-more | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 50.5 | 69 | 13 | 4 | 35, 0, 17, 5; 40, 0, 15, 5; 37, 13, 4, 0 |
| desktop | windows | #compare-more | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 96.0 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #compare-more | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #ramp | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 86.8 | 100 |  | 0.0 | 107.9 → 107.9 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #ramp | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 96.0 | 71.3 | 99 |  | 0.0 | 96.0 → 96.0 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #ramp | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 79.4 | 100 |  | 0.0 | 106.0 → 106.0 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #ramp | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 98.2 | 66.2 | 99 |  | 0.0 | 96.8 → 96.8 | 0.0 | 222 | 0 | 6 | 168, 0, 32, 5; 168, 0, 21, 9; 169, 0, 11, 0 |
| desktop | windows | #ramp | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 98.2 | 98.2 | 99 |  | 0.0 | 96.8 → 96.8 | 37.8 | 82 | 0 | 14 | 43, 0, 18, 9; 53, 0, 18, 4; 46, 0, 2, 2 |
| desktop | windows | #ramp | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 74.8 | 100 |  | 0.0 | 107.9 → 107.9 | 0.0 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #ramp | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.2 | 43.8 | 94 |  | 0.0 | 96.0 → 96.0 | 4.7 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #ramp | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 72.0 | 100 |  | 0.0 | 106.0 → 106.0 | 0.0 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #ramp | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 61.0 | 45.4 | 95 |  | 0.0 | 96.8 → 96.8 | 4.7 | 279 | 0 | 25 | 222, 0, 32, 16; 225, 0, 31, 12; 216, 0, 9, 0 |
| desktop | windows | #ramp | b | light, text200@1 | 1px solid | #f3f1f4 | yes | 16px | 61.6 | 54.2 | 100 |  | 0.0 | 96.8 → 96.8 | 42.1 | 96 | 0 | 9 | 45, 0, 19, 6; 55, 0, 19, 1; 58, 0, 11, 4 |
| desktop | windows | #ramp | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 100.1 | 100 |  | 0.0 | 107.9 → 107.9 | 0.4 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #ramp | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 49.3 | 98 |  | 0.0 | 96.0 → 96.0 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #ramp | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 105.5 | 100 |  | 0.0 | 106.0 → 106.0 | 0.4 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #ramp | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 99 |  | 0.0 | 96.8 → 96.8 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #ramp | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 50.5 | 69 | 13 | 4 | 35, 0, 17, 5; 40, 0, 15, 5; 37, 13, 4, 0 |
| desktop | windows | #ramp | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 49.3 | 98 |  | 0.0 | 96.0 → 96.0 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| desktop | windows | #ramp | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 99 |  | 0.0 | 96.8 → 96.8 | 3.8 | 208 | 11 | 11 | 158, 0, 27, 6; 159, 0, 17, 13; 164, 11, 10, 0 |
| form | list-on-dialog | #find-disk | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 7.5 | 4.4 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-disk | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 96.1 | 95.8 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-disk | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 32.9 | 4.3 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-disk | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 98.2 | 98.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-disk | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 98.2 | 98.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 42 | 0 | 2 | 26, 0, 22, 0; 20, 0, 0, 2 |
| form | list-on-dialog | #find-disk | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 92.4 | 100 |  | 0.0 | 107.9 → 57.9 | 4.0 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-disk | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.6 | 40.2 | 94 |  | 0.0 | 96.0 → 52.0 | 100.0 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-disk | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 86.9 | 100 |  | 0.0 | 106.0 → 87.2 | 3.8 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-disk | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 49.9 | 42.8 | 88 |  | 49.9 | 96.8 → 54.8 | 100.0 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-disk | b | light, text200@1 | 1px solid | #f3f1f4 | yes | 16px | 49.9 | 46.0 | 100 |  | 49.9 | 96.8 → 32.8 | 100.0 | 57 | 0 | 4 | 26, 0, 22, 4; 35, 0, 6, 0 |
| form | list-on-dialog | #find-disk | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 0 | 1.5 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-disk | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 0 | 1.5 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-disk | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 0 | 1.4 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-disk | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 0 | 1.4 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-disk | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 85.4 → 0 | 2.4 | 33 | 10 | 0 | 16, 0, 16, 0; 17, 10, 0, 0 |
| form | list-on-dialog | #find-disk | d | dark, normal@1 | 1px solid | #121319 | yes | 0px | 54.2 | 54.2 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 111 | 24 | 0 | 38, 0, 32, 0; 79, 24, 0, 0 |
| form | list-on-dialog | #find-disk | d | light, normal@1 | 1px solid | #f3f1f4 | yes | 0px | 61.3 | 61.3 | 99 |  | 0.0 | 96.8 → 27.9 | 100.0 | 111 | 24 | 0 | 38, 0, 32, 0; 79, 24, 0, 0 |
| form | list-on-dialog | #find-kind | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 7.5 | 4.4 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-kind | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 52.4 | 100 | 100 | 0.0 | 96.0 → 10.5 | 100.0 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-kind | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 32.9 | 4.3 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-kind | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 171 | 0 | 18 | 77, 0, 59, 14; 112, 0, 0, 4 |
| form | list-on-dialog | #find-kind | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 42 | 0 | 2 | 26, 0, 22, 0; 20, 0, 0, 2 |
| form | list-on-dialog | #find-kind | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 57.9 | 4.0 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-kind | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.2 | 49.3 | 100 | 100 | 0.0 | 96.0 → 52.0 | 100.0 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-kind | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 87.2 | 3.8 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-kind | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 62.9 | 59.7 | 100 | 100 | 0.0 | 96.8 → 54.8 | 100.0 | 168 | 0 | 4 | 78, 0, 60, 1; 108, 0, 1, 3 |
| form | list-on-dialog | #find-kind | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 62.9 | 60.3 | 100 | 100 | 0.0 | 96.8 → 32.8 | 100.0 | 57 | 0 | 4 | 26, 0, 22, 4; 35, 0, 6, 0 |
| form | list-on-dialog | #find-kind | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 0 | 1.5 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-kind | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 0 | 1.5 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-kind | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 0 | 1.4 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-kind | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 0 | 1.4 | 111 | 30 | 0 | 38, 6, 32, 0; 73, 24, 0, 0 |
| form | list-on-dialog | #find-kind | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 85.4 → 0 | 2.4 | 33 | 10 | 0 | 16, 0, 16, 0; 17, 10, 0, 0 |
| form | list-on-dialog | #find-kind | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 10.5 | 100.0 | 111 | 24 | 0 | 38, 0, 32, 0; 79, 24, 0, 0 |
| form | list-on-dialog | #find-kind | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 111 | 24 | 0 | 38, 0, 32, 0; 79, 24, 0, 0 |
| form | menu-on-dialog | #find-disk | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 7.5 | 5.0 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 96.1 | 95.8 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 32.9 | 4.8 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 98.2 | 98.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 98.2 | 98.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 42 | 0 | 2 | 26, 0, 22, 0; 20, 0, 0, 0 |
| form | menu-on-dialog | #find-disk | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 90.1 | 100 |  | 0.0 | 107.9 → 57.9 | 4.3 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.6 | 39.1 | 94 |  | 0.0 | 96.0 → 52.0 | 100.0 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 86.6 | 100 |  | 0.0 | 106.0 → 87.2 | 4.2 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 49.9 | 42.8 | 87 |  | 49.9 | 96.8 → 54.8 | 100.0 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #find-disk | b | light, text200@1 | 1px solid | #f3f1f4 | yes | 16px | 49.9 | 46.0 | 100 |  | 49.9 | 96.8 → 32.8 | 100.0 | 57 | 0 | 5 | 26, 0, 22, 4; 35, 0, 4, 1 |
| form | menu-on-dialog | #find-disk | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 0 | 1.5 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #find-disk | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 0 | 1.6 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #find-disk | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 0 | 1.5 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #find-disk | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 0 | 1.5 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #find-disk | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 85.4 → 0 | 3.2 | 33 | 0 | 0 | 16, 0, 16, 0; 17, 0, 0, 0 |
| form | menu-on-dialog | #find-disk | d | dark, normal@1 | 1px solid | #121319 | yes | 0px | 54.2 | 54.2 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 111 | 16 | 0 | 38, 0, 32, 0; 79, 16, 2, 0 |
| form | menu-on-dialog | #find-disk | d | light, normal@1 | 1px solid | #f3f1f4 | yes | 0px | 61.3 | 61.3 | 99 |  | 0.0 | 96.8 → 27.9 | 100.0 | 111 | 16 | 0 | 38, 0, 32, 0; 79, 16, 2, 0 |
| form | menu-on-dialog | #found-more | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 7.5 | 5.0 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #found-more | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.2 | 54.1 | 100 | 100 | 0.0 | 96.0 → 10.5 | 100.0 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #found-more | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 32.9 | 4.8 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #found-more | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 171 | 0 | 14 | 77, 0, 59, 14; 112, 0, 2, 0 |
| form | menu-on-dialog | #found-more | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 42 | 0 | 2 | 26, 0, 22, 0; 20, 0, 0, 0 |
| form | menu-on-dialog | #found-more | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 57.9 | 4.3 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #found-more | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.6 | 51.1 | 100 | 100 | 0.0 | 96.0 → 52.0 | 100.0 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #found-more | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 87.2 | 4.2 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #found-more | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 56.8 | 51.5 | 100 | 100 | 51.5 | 96.8 → 54.8 | 100.0 | 168 | 0 | 1 | 78, 0, 60, 1; 108, 0, 2, 0 |
| form | menu-on-dialog | #found-more | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 63.6 | 57.0 | 100 | 100 | 56.5 | 96.8 → 32.8 | 100.0 | 57 | 0 | 5 | 26, 0, 22, 4; 35, 0, 4, 1 |
| form | menu-on-dialog | #found-more | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 0 | 1.5 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #found-more | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 0 | 1.6 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #found-more | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 0 | 1.5 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #found-more | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 0 | 1.5 | 111 | 22 | 0 | 38, 6, 32, 0; 73, 16, 2, 0 |
| form | menu-on-dialog | #found-more | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 85.4 → 0 | 3.2 | 33 | 0 | 0 | 16, 0, 16, 0; 17, 0, 0, 0 |
| form | menu-on-dialog | #found-more | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 10.5 | 100.0 | 111 | 16 | 0 | 38, 0, 32, 0; 79, 16, 2, 0 |
| form | menu-on-dialog | #found-more | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 111 | 16 | 0 | 38, 0, 32, 0; 79, 16, 2, 0 |
| form | submenu | #disk-more | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 8.4 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-more | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 52.4 | 100 |  | 0.0 | 96.0 → 96.0 | 19.2 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-more | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 8.2 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-more | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 19.0 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-more | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 35.7 | 38 | 0 | 1 | 24, 0, 2, 0; 36, 0, 4, 1 |
| form | submenu | #disk-more | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 7.9 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-more | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.2 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 16.8 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-more | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 7.7 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-more | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 62.9 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 16.6 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-more | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 62.9 | 59.7 | 100 |  | 0.0 | 96.8 → 96.8 | 36.0 | 43 | 0 | 1 | 29, 0, 2, 0; 41, 0, 4, 1 |
| form | submenu | #disk-more | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 5.0 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-more | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 49.3 | 100 |  | 0.0 | 96.0 → 96.0 | 12.2 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-more | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 4.9 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-more | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 12.1 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-more | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 21.0 | 30 | 6 | 0 | 16, 6, 1, 0; 23, 0, 0, 0 |
| form | submenu | #disk-more | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 49.3 | 100 |  | 0.0 | 96.0 → 96.0 | 12.2 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-more | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 12.1 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-set | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 107.9 | 8.4 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-set | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.1 | 54.1 | 100 | 100 | 0.0 | 96.0 → 96.0 | 19.2 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-set | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 106.0 | 8.2 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-set | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 96.8 | 19.0 | 104 | 0 | 0 | 81, 0, 2, 0; 102, 0, 0, 0 |
| form | submenu | #disk-set | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 35.7 | 38 | 0 | 1 | 24, 0, 2, 0; 36, 0, 4, 1 |
| form | submenu | #disk-set | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 107.9 | 7.9 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-set | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.2 | 49.3 | 100 | 100 | 0.0 | 96.0 → 96.0 | 16.8 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-set | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 106.0 | 7.7 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-set | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 70.1 | 60.3 | 100 | 100 | 0.0 | 96.8 → 96.8 | 16.6 | 100 | 0 | 1 | 77, 0, 2, 1; 98, 0, 5, 0 |
| form | submenu | #disk-set | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 70.1 | 59.7 | 100 | 100 | 0.0 | 96.8 → 96.8 | 36.0 | 43 | 0 | 1 | 29, 0, 2, 0; 41, 0, 4, 1 |
| form | submenu | #disk-set | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 5.0 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-set | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 12.2 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-set | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 4.9 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-set | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 12.1 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-set | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 21.0 | 30 | 6 | 0 | 16, 6, 1, 0; 23, 0, 0, 0 |
| form | submenu | #disk-set | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 96.0 | 12.2 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| form | submenu | #disk-set | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 96.8 | 12.1 | 58 | 12 | 0 | 35, 12, 1, 0; 45, 0, 0, 0 |
| settings | menu-on-dialog | #review | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 7.5 | 5.2 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 96.1 | 95.8 | 100 |  | 0.0 | 96.0 → 10.5 | 100.0 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.6 | 100 |  | 0.0 | 106.0 → 32.9 | 5.1 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 98.2 | 97.7 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 98.2 | 98.2 | 100 |  | 0.0 | 96.8 → 27.9 | 100.0 | 85 | 0 | 6 | 48, 0, 31, 1; 54, 0, 0, 0 |
| settings | menu-on-dialog | #review | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 57.9 | 5.3 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review | b | dark, normal@1 | 1px solid | #121319 | yes | 8px | 51.6 | 50.7 | 97 |  | 0.0 | 96.0 → 52.0 | 100.0 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 87.2 | 5.2 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review | b | light, normal@1 | 1px solid | #f3f1f4 | yes | 8px | 49.9 | 46.0 | 100 |  | 49.9 | 96.8 → 54.8 | 100.0 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review | b | light, text200@1 | 1px solid | #f3f1f4 | yes | 16px | 49.9 | 46.0 | 100 |  | 49.9 | 96.8 → 54.8 | 100.0 | 85 | 0 | 8 | 48, 0, 28, 3; 57, 0, 0, 0 |
| settings | menu-on-dialog | #review | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 107.9 → 107.9 | 1.1 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 |  | 0.0 | 96.0 → 77.6 | 5.9 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 |  | 0.0 | 106.0 → 106.0 | 1.1 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 96.8 → 85.0 | 5.8 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 |  | 0.0 | 85.4 → 0 | 11.5 | 81 | 4 | 0 | 44, 4, 40, 0; 37, 0, 0, 0 |
| settings | menu-on-dialog | #review | d | dark, normal@1 | 1px solid | #121319 | yes | 0px | 54.2 | 53.8 | 99 |  | 0.0 | 96.0 → 10.5 | 100.0 | 183 | 7 | 1 | 128, 0, 69, 1; 114, 7, 4, 0 |
| settings | menu-on-dialog | #review | d | light, normal@1 | 1px solid | #f3f1f4 | yes | 0px | 61.3 | 61.3 | 98 |  | 0.0 | 96.8 → 27.9 | 100.0 | 183 | 7 | 1 | 128, 0, 69, 1; 114, 7, 4, 0 |
| settings | menu-on-dialog | #review-more | a | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 7.5 | 5.2 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review-more | a | dark, normal@1 | 1px solid | #121319 | yes | 12px | 54.2 | 52.4 | 100 | 99 | 0.0 | 96.0 → 10.5 | 100.0 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review-more | a | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 12px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 32.9 | 5.1 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review-more | a | light, normal@1 | 1px solid | #f3f1f4 | yes | 12px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 221 | 0 | 15 | 166, 0, 45, 18; 176, 0, 3, 0 |
| settings | menu-on-dialog | #review-more | a | light, text200@1 | 1px solid | #f3f1f4 | yes | 24px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 85 | 0 | 6 | 48, 0, 31, 1; 54, 0, 0, 0 |
| settings | menu-on-dialog | #review-more | b | dark, forced@1 | 1px solid rgb(255, 255, 255) | #000000 | no | 8px | 107.9 | 105.6 | 100 | 100 | 0.0 | 107.9 → 57.9 | 5.3 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review-more | b | dark, normal@1 | 1px solid | #1e1f26 | yes | 8px | 51.6 | 48.8 | 96 | 100 | 0.0 | 96.0 → 52.0 | 100.0 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review-more | b | light, forced@1 | 1px solid rgb(0, 0, 0) | #ffffff | no | 8px | 107.9 | 95.5 | 100 | 100 | 0.0 | 106.0 → 87.2 | 5.2 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review-more | b | light, normal@1 | 1px solid | #fdfbfe | yes | 8px | 61.6 | 53.1 | 100 | 100 | 53.6 | 96.8 → 54.8 | 100.0 | 220 | 0 | 11 | 165, 0, 40, 8; 180, 0, 5, 3 |
| settings | menu-on-dialog | #review-more | b | light, text200@1 | 1px solid | #fdfbfe | yes | 16px | 63.6 | 62.9 | 100 | 100 | 0.0 | 96.8 → 54.8 | 100.0 | 85 | 0 | 8 | 48, 0, 28, 3; 57, 0, 0, 0 |
| settings | menu-on-dialog | #review-more | c | dark, forced@1 | 2px solid rgb(255, 255, 255) | #000000 | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 107.9 → 107.9 | 1.1 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review-more | c | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 77.6 | 5.9 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review-more | c | light, forced@1 | 2px solid rgb(0, 0, 0) | #ffffff | no | 0px | 107.9 | 107.9 | 100 | 100 | 0.0 | 106.0 → 106.0 | 1.1 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review-more | c | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 85.0 | 5.8 | 183 | 35 | 0 | 128, 28, 69, 0; 86, 7, 4, 0 |
| settings | menu-on-dialog | #review-more | c | light, text200@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 85.4 → 0 | 11.5 | 81 | 4 | 0 | 44, 4, 40, 0; 37, 0, 0, 0 |
| settings | menu-on-dialog | #review-more | d | dark, normal@1 | 2px solid | #121319 | no | 0px | 51.1 | 51.1 | 100 | 100 | 0.0 | 96.0 → 10.5 | 100.0 | 183 | 7 | 1 | 128, 0, 69, 1; 114, 7, 4, 0 |
| settings | menu-on-dialog | #review-more | d | light, normal@1 | 2px solid | #f3f1f4 | no | 0px | 63.6 | 63.6 | 100 | 100 | 0.0 | 96.8 → 27.9 | 100.0 | 183 | 7 | 1 | 128, 0, 69, 1; 114, 7, 4, 0 |

## Flags, by solution

| Mode | Flag | Basis | a | b | c | c-edges-a | c-edges-a-roles-a | c-edges-b | c-roles-a | c-roles-b | d |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| dark, forced@1 | blanked | measure | 0 | 0 | 9 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | cover-twins | measure | 7 | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | cut | measure | 8 | 9 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | focus-lost | measure | 5 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | focus-under-ring | measure | 10 | 12 | 9 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | hover-silent | measure | 4 | 7 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | hover-tone-only | measure | 3 | 1 | 15 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | no-edge | measure | 11 | 9 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | pressed-is-hover | measure | 0 | 0 | 8 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | pressed-silent | measure | 1 | 1 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | pressed-tone-only | measure | 0 | 1 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | same-lines | measure | 11 | 7 | 26 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | state-lost | measure | 3 | 3 | 23 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | states-alike | measure | 2 | 2 | 7 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | states-same-form | measure | 15 | 14 | 18 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, forced@1 | target-under44 | adr | 3 | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1 | blanked | measure | 0 | 0 | 12 | 0 | 0 | 0 | 0 | 0 | 8 |
| dark, normal@1 | cover-twins | measure | 2 | 2 | 7 | 0 | 0 | 0 | 0 | 0 | 4 |
| dark, normal@1 | cover-under-45 | measure | 0 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1 | cut | measure | 11 | 12 | 1 | 0 | 0 | 0 | 0 | 0 | 3 |
| dark, normal@1 | edge-under-45 | adr | 4 | 3 | 2 | 1 | 1 | 1 | 1 | 1 | 0 |
| dark, normal@1 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 1 | 1 | 0 |
| dark, normal@1 | focus-under-ring | measure | 6 | 8 | 7 | 5 | 6 | 6 | 4 | 4 | 0 |
| dark, normal@1 | hover-silent | measure | 4 | 7 | 19 | 2 | 2 | 4 | 14 | 14 | 0 |
| dark, normal@1 | hover-tone-only | measure | 18 | 18 | 1 | 11 | 11 | 10 | 1 | 1 | 0 |
| dark, normal@1 | no-edge | measure | 11 | 9 | 2 | 7 | 7 | 6 | 2 | 2 | 0 |
| dark, normal@1 | pressed-is-hover | measure | 0 | 0 | 2 | 0 | 0 | 0 | 1 | 1 | 0 |
| dark, normal@1 | pressed-silent | measure | 1 | 1 | 6 | 0 | 0 | 0 | 4 | 4 | 0 |
| dark, normal@1 | pressed-tone-only | measure | 0 | 1 | 1 | 2 | 2 | 2 | 1 | 1 | 0 |
| dark, normal@1 | same-lines | measure | 4 | 9 | 33 | 3 | 3 | 5 | 21 | 21 | 0 |
| dark, normal@1 | state-lost | measure | 0 | 0 | 19 | 0 | 0 | 0 | 11 | 11 | 0 |
| dark, normal@1 | states-alike | measure | 0 | 0 | 6 | 0 | 0 | 0 | 4 | 4 | 0 |
| dark, normal@1 | states-same-form | measure | 11 | 10 | 22 | 8 | 8 | 8 | 17 | 17 | 0 |
| dark, normal@1 | target-under24 | measure | 2 | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1 | target-under44 | adr | 11 | 11 | 9 | 0 | 0 | 0 | 0 | 0 | 3 |
| dark, normal@1.5 | edge-under-45 | adr | 2 | 2 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | focus-under-ring | measure | 1 | 6 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | hover-silent | measure | 2 | 4 | 14 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | hover-tone-only | measure | 10 | 10 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | no-edge | measure | 6 | 5 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | pressed-is-hover | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | pressed-silent | measure | 0 | 0 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | pressed-tone-only | measure | 0 | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | same-lines | measure | 0 | 0 | 12 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@1.5 | shift | measure | 9 | 9 | 36 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | edge-under-45 | adr | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | focus-under-ring | measure | 2 | 6 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | hover-silent | measure | 2 | 4 | 14 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | hover-tone-only | measure | 9 | 9 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | no-edge | measure | 6 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | pressed-is-hover | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | pressed-silent | measure | 0 | 0 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | pressed-tone-only | measure | 0 | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| dark, normal@2 | same-lines | measure | 0 | 0 | 14 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | blanked | measure | 0 | 0 | 9 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | cover-twins | measure | 7 | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | cut | measure | 8 | 9 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | focus-lost | measure | 5 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | focus-under-ring | measure | 5 | 8 | 7 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | hover-hue-only | measure | 0 | 0 | 11 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | hover-silent | measure | 4 | 7 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | hover-tone-only | measure | 3 | 1 | 6 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | no-edge | measure | 11 | 9 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | pressed-hue-only | measure | 0 | 0 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | pressed-is-hover | measure | 3 | 3 | 8 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | pressed-silent | measure | 1 | 1 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | pressed-tone-only | measure | 0 | 1 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | same-lines | measure | 9 | 5 | 26 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | state-lost | measure | 3 | 3 | 23 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | states-alike | measure | 10 | 10 | 15 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | states-same-form | measure | 7 | 6 | 10 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, forced@1 | target-under44 | adr | 3 | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1 | blanked | measure | 0 | 0 | 12 | 0 | 0 | 0 | 0 | 0 | 8 |
| light, normal@1 | cover-twins | measure | 2 | 2 | 7 | 0 | 0 | 0 | 0 | 0 | 4 |
| light, normal@1 | cover-under-45 | measure | 0 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1 | cut | measure | 11 | 12 | 1 | 0 | 0 | 0 | 0 | 0 | 3 |
| light, normal@1 | edge-under-45 | adr | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 1 | 0 |
| light, normal@1 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 1 | 1 | 0 |
| light, normal@1 | focus-under-ring | measure | 5 | 8 | 7 | 5 | 6 | 6 | 4 | 4 | 0 |
| light, normal@1 | hover-silent | measure | 4 | 7 | 19 | 2 | 2 | 4 | 14 | 14 | 0 |
| light, normal@1 | hover-tone-only | measure | 18 | 18 | 1 | 11 | 11 | 10 | 1 | 1 | 0 |
| light, normal@1 | no-edge | measure | 11 | 9 | 2 | 7 | 7 | 6 | 1 | 1 | 0 |
| light, normal@1 | pressed-is-hover | measure | 0 | 0 | 2 | 0 | 0 | 0 | 1 | 1 | 0 |
| light, normal@1 | pressed-silent | measure | 1 | 1 | 6 | 0 | 0 | 0 | 4 | 4 | 0 |
| light, normal@1 | pressed-tone-only | measure | 0 | 1 | 1 | 2 | 2 | 2 | 1 | 1 | 0 |
| light, normal@1 | same-lines | measure | 4 | 9 | 33 | 3 | 3 | 5 | 21 | 21 | 0 |
| light, normal@1 | state-lost | measure | 1 | 0 | 18 | 0 | 0 | 0 | 10 | 10 | 0 |
| light, normal@1 | states-alike | measure | 1 | 1 | 6 | 0 | 0 | 1 | 4 | 4 | 0 |
| light, normal@1 | states-same-form | measure | 10 | 9 | 22 | 8 | 8 | 7 | 17 | 17 | 0 |
| light, normal@1 | target-under24 | measure | 2 | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1 | target-under44 | adr | 11 | 11 | 9 | 0 | 0 | 0 | 0 | 0 | 3 |
| light, normal@1.5 | edge-under-45 | adr | 2 | 2 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | focus-under-ring | measure | 1 | 6 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | hover-silent | measure | 2 | 4 | 14 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | hover-tone-only | measure | 10 | 10 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | no-edge | measure | 6 | 5 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | pressed-is-hover | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | pressed-silent | measure | 0 | 0 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | pressed-tone-only | measure | 0 | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | same-lines | measure | 0 | 0 | 13 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@1.5 | shift | measure | 9 | 9 | 36 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | edge-under-45 | adr | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | focus-under-ring | measure | 2 | 6 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | hover-silent | measure | 2 | 4 | 14 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | hover-tone-only | measure | 9 | 9 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | no-edge | measure | 6 | 5 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | pressed-is-hover | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | pressed-silent | measure | 0 | 0 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | pressed-tone-only | measure | 0 | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, normal@2 | same-lines | measure | 0 | 0 | 15 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | focus-tone-only | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | focus-under-ring | measure | 2 | 6 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | hover-silent | measure | 2 | 4 | 14 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | hover-tone-only | measure | 10 | 10 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | no-edge | measure | 6 | 5 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | pressed-is-hover | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | pressed-silent | measure | 0 | 0 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | pressed-tone-only | measure | 0 | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | same-lines | measure | 3 | 5 | 18 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | state-lost | measure | 1 | 0 | 10 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | states-alike | measure | 1 | 1 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, reduced@1 | states-same-form | measure | 7 | 7 | 17 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | blanked | measure | 0 | 0 | 8 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | cover-twins | measure | 2 | 2 | 7 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | cut | measure | 9 | 7 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | focus-tone-only | measure | 0 | 0 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | focus-under-ring | measure | 1 | 4 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | hover-silent | measure | 2 | 4 | 14 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | hover-tone-only | measure | 10 | 11 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | no-edge | measure | 6 | 6 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | overflows | measure | 3 | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | pressed-is-hover | measure | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | pressed-silent | measure | 0 | 0 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | pressed-tone-only | measure | 1 | 2 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | same-lines | measure | 5 | 6 | 19 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | state-lost | measure | 0 | 0 | 10 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | states-alike | measure | 1 | 1 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | states-same-form | measure | 11 | 10 | 17 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | target-under24 | measure | 2 | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |
| light, text200@1 | target-under44 | adr | 2 | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 |

## The form of each state

| Page | Mode | Control | State | Doing | a | b | c | d |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| controls | light, normal@1 | button btn | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| controls | light, normal@1 | button btn | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | button btn | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | button btn | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | button btn | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | button btn | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn | disabled | pressed | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.first | plain | rest | none (none) | none (none) | none (none) |  |
| controls | light, normal@1 | button btn.first | plain | hover | 1@4 (1 px #fdfbfe) | top none, right none, bottom 2@5, left none (none) | 2@2 (2 px #fdfbfe) |  |
| controls | light, normal@1 | button btn.first | plain | focus | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | button btn.first | plain | focus+hover | 2@-4 + 1@4 (2 px #15161c + 1 px #fdfbfe) | top 2@-4, right 2@-4, bottom 2@-4 + 2@5, left 2@-4 (2 px #15161c) | 2@-4 + 2@2 (2 px #15161c + 2 px #fdfbfe) |  |
| controls | light, normal@1 | button btn.first | plain | pressed | 3@4 (3 px #fdfbfe) | 3@4 (3 px #fdfbfe) | 2@2 + 2@6 (2 px #fdfbfe + 2 px #fdfbfe) |  |
| controls | light, normal@1 | button btn.first | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.first | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.first | disabled | pressed | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.quiet | plain | rest | none (none) | none (none) | 1@0 (1 px #817f88) |  |
| controls | light, normal@1 | button btn.quiet | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | button btn.quiet | plain | focus | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | button btn.quiet | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | button btn.quiet | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | button btn.quiet | disabled | rest | none (none) | none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.quiet | disabled | hover | none (none) | none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.quiet | disabled | pressed | none (none) | none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.danger | plain | rest | 1@0 (1 px #8a423b) | 1@0 (1 px #8a423b) | 1@0 (1 px #8a423b) |  |
| controls | light, normal@1 | button btn.danger | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | button btn.danger | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #8a423b) | 2@-4 + 1@0 (2 px #15161c + 1 px #8a423b) | 2@-4 + 1@0 (2 px #15161c + 1 px #8a423b) |  |
| controls | light, normal@1 | button btn.danger | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | button btn.danger | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@2 + 2@6 (2 px #fdfbfe + 2 px #fdfbfe) |  |
| controls | light, normal@1 | button btn.danger | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.danger | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.danger | disabled | pressed | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.danger.first | plain | rest | none (none) | none (none) | none (none) |  |
| controls | light, normal@1 | button btn.danger.first | plain | hover | 1@4 (1 px #fdfbfe) | top none, right none, bottom 2@5, left none (none) | 2@2 (2 px #fdfbfe) |  |
| controls | light, normal@1 | button btn.danger.first | plain | focus | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | button btn.danger.first | plain | focus+hover | 2@-4 + 1@4 (2 px #15161c + 1 px #fdfbfe) | top 2@-4, right 2@-4, bottom 2@-4 + 2@5, left 2@-4 (2 px #15161c) | 2@-4 + 2@2 (2 px #15161c + 2 px #fdfbfe) |  |
| controls | light, normal@1 | button btn.danger.first | plain | pressed | 3@4 (3 px #fdfbfe) | 3@4 (3 px #fdfbfe) | 2@2 + 2@6 (2 px #fdfbfe + 2 px #fdfbfe) |  |
| controls | light, normal@1 | button btn.danger.first | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.danger.first | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.danger.first | disabled | pressed | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.icon-only | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| controls | light, normal@1 | button btn.icon-only | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | button btn.icon-only | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | button btn.icon-only | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | button btn.icon-only | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | button btn.icon-only | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.icon-only | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | button btn.icon-only | disabled | pressed | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | radio opt.ring | plain | rest | 1@0 (1.11 px #8b8992) | 1@0 (1.11 px #8b8992) | 1@0 (1.11 px #8c8a92) |  |
| controls | light, normal@1 | radio opt.ring | plain | hover | 2@-1 (2.03 px #1d1e24) | 2@-1 (2.03 px #1d1e24) | 2@0 (1.99 px #15161c) |  |
| controls | light, normal@1 | radio opt.ring | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1.11 px #8b8992) | 2@-4 + 1@0 (2 px #15161c + 1.11 px #8b8992) | 2@-4 + 1@0 (2 px #15161c + 1.11 px #8c8a92) |  |
| controls | light, normal@1 | radio opt.ring | plain | focus+hover | 2@-4 + 1@-2 + 2@-1 (1.95 px #15161c + 1.06 px #e8e6e9 + 2.03 px #1d1e24) | 2@-4 + 1@-2 + 2@-1 (1.95 px #15161c + 1.06 px #e8e6e9 + 2.03 px #1d1e24) | 2@-4 + 2@0 (2 px #15161c + 1.99 px #15161c) |  |
| controls | light, normal@1 | radio opt.ring | plain | pressed | 3@-3 + 1@0 + 2@1 (2.95 px #15161c + 1 px #14161b + 2.09 px #15161c) | 3@-3 + 1@0 + 2@1 (2.95 px #15161c + 1 px #14161b + 2.09 px #15161c) | 2@0 + 2@2 (1.99 px #15161c + 1.92 px #fdfbfe) |  |
| controls | light, normal@1 | radio opt.ring | disabled | rest | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | 1@0 (1 px #e2e0e4) |  |
| controls | light, normal@1 | radio opt.ring | disabled | hover | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | 1@0 (1 px #e2e0e4) |  |
| controls | light, normal@1 | radio opt.ring | disabled | pressed | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | 1@0 (1 px #e2e0e4) |  |
| controls | light, normal@1 | radio opt.ring | error | rest | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | error | hover | 2@-1 + 2@1 (1.9 px #89423a + 2.1 px #8a423b) | 2@-1 + 2@1 (1.9 px #89423a + 2.1 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | error | focus | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | error | focus+hover | 2@-4 + 1@-2 + 2@-1 + 2@1 (1.95 px #15161c + 1.1 px #e8e6e9 + 1.9 px #89423a + 2.1 px #8a423b) | 2@-4 + 1@-2 + 2@-1 + 2@1 (1.95 px #15161c + 1.1 px #e8e6e9 + 1.9 px #89423a + 2.1 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | error | pressed | 3@-3 + 1@0 + 2@1 (2.95 px #8a423b + 1 px #89423a + 2.1 px #8a423b) | 3@-3 + 1@0 + 2@1 (2.95 px #8a423b + 1 px #89423a + 2.1 px #8a423b) | 2@0 + 2@2 (1.99 px #15161c + 1.92 px #fdfbfe) |  |
| controls | light, normal@1 | radio opt.ring | selected | rest | 1@0 (1.1 px #2a2a30) | 1@0 (1.1 px #292a2f) | none (none) |  |
| controls | light, normal@1 | radio opt.ring | selected | hover | 2@-1 (2.04 px #1e1f25) | 2@-1 (2.03 px #1d1e24) | none (none) |  |
| controls | light, normal@1 | radio opt.ring | selected | focus | 2@-4 + 1@0 (2 px #15161c + 1.1 px #2a2a30) | 2@-4 + 1@0 (2 px #15161c + 1.1 px #292a2f) | 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | radio opt.ring | selected | focus+hover | 2@-4 + 1@-2 + 2@-1 (1.95 px #15161c + 1.06 px #e8e6e9 + 2.04 px #1e1f25) | 2@-4 + 1@-2 + 2@-1 (1.95 px #15161c + 1.06 px #e8e6e9 + 2.03 px #1d1e24) | 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | radio opt.ring | selected | pressed | 3@-3 + 1@0 + 2@1 (2.95 px #15161c + 1 px #14161b + 2.09 px #15161c) | 3@-3 + 1@0 + 2@1 (2.95 px #15161c + 1 px #14161b + 2.09 px #15161c) | none (none) |  |
| controls | light, normal@1 | radio opt.ring | selected and disabled | rest | top 1@0, right none, bottom 1@0, left 1@0 (1 px #96959c) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | 1@0 (1 px #e2e0e4) |  |
| controls | light, normal@1 | radio opt.ring | selected and disabled | hover | top 1@0, right none, bottom 1@0, left 1@0 (1 px #96959c) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | 1@0 (1 px #e2e0e4) |  |
| controls | light, normal@1 | radio opt.ring | selected and disabled | pressed | top 1@0, right none, bottom 1@0, left 1@0 (1 px #96959c) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #e2e0e4) | 1@0 (1 px #e2e0e4) |  |
| controls | light, normal@1 | radio opt.ring | selected and error | rest | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | selected and error | hover | 2@-1 + 2@1 (1.9 px #89423a + 2.1 px #8a423b) | 2@-1 + 2@1 (1.9 px #89423a + 2.1 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | selected and error | focus | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | selected and error | focus+hover | 2@-4 + 1@-2 + 2@-1 + 2@1 (1.95 px #15161c + 1.11 px #e8e6e9 + 1.89 px #89423a + 2.1 px #8a423b) | 2@-4 + 1@-2 + 2@-1 + 2@1 (1.95 px #15161c + 1.1 px #e8e6e9 + 1.9 px #89423a + 2.1 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | radio opt.ring | selected and error | pressed | 3@-3 + 1@0 + 2@1 (2.95 px #8a423b + 1 px #89423a + 2.1 px #8a423b) | 3@-3 + 1@0 + 2@1 (2.95 px #8a423b + 1 px #89423a + 2.1 px #8a423b) | 2@0 (1.99 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | plain | rest | top 1@0 dashed, right 1@0, bottom 1@0 dashed, left 1@0 (1.2 px #94929a) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | plain | hover | top 1@0 dashed, right 1@0, bottom 1@0 dashed, left 1@0 (1.2 px #3a3a40) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | plain | focus | top 2@-4 + 1@0 dashed, right 2@-4 + 1@0, bottom 2@-4 + 1@0 dashed, left 2@-4 + 1@0 (1.98 px #15161c + 1.2 px #94929a) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | plain | focus+hover | top 2@-4 + 1@0 dashed, right 2@-4 + 1@0, bottom 2@-4 + 1@0 dashed, left 2@-4 + 1@0 (1.98 px #15161c + 1.2 px #3a3a40) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@2 (2 px #fdfbfe) |  |
| controls | light, normal@1 | checkbox opt.tick | disabled | rest | top 1@0 dashed, right 1@0, bottom 1@0 dashed, left 1@0 dashed (1 px #817f88) | top 1@0 dashed, right 1@0 dashed, bottom 1@0 dashed, left 1@0 (1 px #817f88) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | disabled | hover | top 1@0 dashed, right 1@0, bottom 1@0 dashed, left 1@0 dashed (1 px #817f88) | top 1@0 dashed, right 1@0 dashed, bottom 1@0 dashed, left 1@0 (1 px #817f88) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | disabled | pressed | top 1@0 dashed, right 1@0, bottom 1@0 dashed, left 1@0 dashed (1 px #817f88) | top 1@0 dashed, right 1@0 dashed, bottom 1@0 dashed, left 1@0 (1 px #817f88) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | error | rest | 2@0 (2.16 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | checkbox opt.tick | error | hover | 3@0 (3 px #8a423b) | 3@0 (3 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | checkbox opt.tick | error | focus | 2@-4 + 2@0 (1.98 px #15161c + 2.16 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | checkbox opt.tick | error | focus+hover | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | checkbox opt.tick | error | pressed | top 2@-2 + 1@0, right 5@-2, bottom 2@-2 + 1@0, left 5@-2 (1.94 px #8a423b + 1 px #89423a) | 5@-2 (5 px #8a423b) | 2@2 (2 px #fdfbfe) |  |
| controls | light, normal@1 | checkbox opt.tick | selected | rest | top 4@0, right 4@0, bottom 4@0, left 3@0 + 1@3 dashed (4 px #15161c) | top 4@0, right 4@0, bottom 4@0, left 3@0 + 1@3 dashed (4 px #15161c) | top 4@0, right 4@0, bottom 4@0, left 3@0 + 1@3 dashed (4 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected | hover | top 5@-1, right 5@-1, bottom 5@-1, left 4@-1 + 1@3 dashed (5 px #15161c) | top 5@-1, right 5@-1, bottom 5@-1, left 4@-1 + 1@3 dashed (5 px #15161c) | top 4@0, right 4@0, bottom 4@0, left 3@0 + 1@3 dashed (4 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected | focus | top 2@-4 + 4@0, right 2@-4 + 4@0, bottom 2@-4 + 4@0, left 2@-4 + 3@0 + 1@3 dashed (2 px #15161c + 4 px #15161c) | top 2@-4 + 4@0, right 2@-4 + 4@0, bottom 2@-4 + 4@0, left 2@-4 + 3@0 + 1@3 dashed (2 px #15161c + 4 px #15161c) | top 2@-4 + 4@0, right 2@-4 + 4@0, bottom 2@-4 + 4@0, left 2@-4 + 3@0 + 1@3 dashed (2 px #15161c + 4 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected | focus+hover | top 2@-4 + 1@-2 dashed + 2@-1, right 2@-4 + 5@-1, bottom 2@-4 + 1@-2 dashed + 2@-1, left 2@-4 + 4@-1 + 1@3 dashed (1.91 px #15161c + 1.07 px #e4e2e5 + 1.93 px #14151c) | top 2@-4 + 5@-1, right 2@-4 + 5@-1, bottom 2@-4 + 5@-1, left 2@-4 + 4@-1 + 1@3 dashed (2 px #15161c + 5 px #15161c) | top 2@-4 + 4@0, right 2@-4 + 4@0, bottom 2@-4 + 4@0, left 2@-4 + 3@0 + 1@3 dashed (2 px #15161c + 4 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected | pressed | top 3@-3, right 6@-3, bottom 3@-3, left 6@-3 + 1@3 dashed (2.9 px #15161c) | top none, right none, bottom none, left 1@3 dashed (none) | top 4@0, right 4@0, bottom 4@0, left 3@0 + 1@3 dashed (4 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and disabled | rest | top 1@0 dashed + 3@1, right 1@0 + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed + 3@1, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and disabled | hover | top 1@0 dashed + 3@1, right 1@0 + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed + 3@1, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and disabled | pressed | top 1@0 dashed + 3@1, right 1@0 + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed + 3@1, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and error | rest | top 2@0 + 2@2, right 2@0 + 2@2, bottom 2@0 + 2@2, left 2@0 + 1@2 + 1@3 dashed (2 px #8a423b + 2 px #15161c) | top 2@0 + 2@2, right 2@0 + 2@2, bottom 2@0 + 2@2, left 2@0 + 1@2 + 1@3 dashed (2 px #8a423b + 2 px #15161c) | top 2@0 + 2@2, right 2@0 + 2@2, bottom 2@0 + 2@2, left 2@0 + 1@2 + 1@3 dashed (2 px #8a423b + 2 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and error | hover | top 4@-1 + 1@3, right 4@-1 + 1@3 dashed, bottom 4@-1 + 1@3, left 4@-1 + 1@3 dashed (4 px #8a423b + 1 px #15161c) | top 4@-1 + 1@3, right 4@-1 + 1@3 dashed, bottom 4@-1 + 1@3, left 4@-1 + 1@3 dashed (4 px #8a423b + 1 px #15161c) | top 2@0 + 2@2, right 2@0 + 2@2, bottom 2@0 + 2@2, left 2@0 + 1@2 + 1@3 dashed (2 px #8a423b + 2 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and error | focus | top 2@-4 + 2@0 + 2@2, right 2@-4 + 2@0 + 2@2, bottom 2@-4 + 2@0 + 2@2, left 2@-4 + 2@0 + 1@2 + 1@3 dashed (2 px #15161c + 2 px #8a423b + 2 px #15161c) | top 2@-4 + 2@0 + 2@2, right 2@-4 + 2@0 + 2@2, bottom 2@-4 + 2@0 + 2@2, left 2@-4 + 2@0 + 1@2 + 1@3 dashed (2 px #15161c + 2 px #8a423b + 2 px #15161c) | top 2@-4 + 2@0 + 2@2, right 2@-4 + 2@0 + 2@2, bottom 2@-4 + 2@0 + 2@2, left 2@-4 + 2@0 + 1@2 + 1@3 dashed (2 px #15161c + 2 px #8a423b + 2 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and error | focus+hover | top 2@-4 + 4@-1 + 1@3, right 2@-4 + 4@-1 + 1@3 dashed, bottom 2@-4 + 4@-1 + 1@3, left 2@-4 + 4@-1 + 1@3 dashed (2 px #15161c + 4 px #8a423b + 1 px #15161c) | top 2@-4 + 4@-1 + 1@3, right 2@-4 + 4@-1 + 1@3 dashed, bottom 2@-4 + 4@-1 + 1@3, left 2@-4 + 4@-1 + 1@3 dashed (2 px #15161c + 4 px #8a423b + 1 px #15161c) | top 2@-4 + 2@0 + 2@2, right 2@-4 + 2@0 + 2@2, bottom 2@-4 + 2@0 + 2@2, left 2@-4 + 2@0 + 1@2 + 1@3 dashed (2 px #15161c + 2 px #8a423b + 2 px #15161c) |  |
| controls | light, normal@1 | checkbox opt.tick | selected and error | pressed | top 6@-3 + 1@3, right 6@-3 + 1@3 dashed, bottom 6@-3 + 1@3, left 6@-3 + 1@3 dashed (6 px #8a423b + 1 px #15161c) | top 6@-3 + 1@3, right 6@-3 + 1@3 dashed, bottom 6@-3 + 1@3, left 6@-3 + 1@3 dashed (6 px #8a423b + 1 px #15161c) | top 4@0, right 4@0, bottom 4@0, left 3@0 + 1@3 dashed (4 px #15161c) |  |
| controls | light, normal@1 | switch opt.switch | plain | rest | top 1@0, right 1@0, bottom 1@0, left 1@0 + 3@1 (1 px #817f88) | top 1@0, right 1@0, bottom 1@0, left 1@0 + 2@1 (1 px #817f88) | top 1@0, right 1@0, bottom 1@0, left 3@1 (1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | plain | hover | top 1@0, right 1@0, bottom 1@0, left 1@0 + 3@1 (1 px #15161c) | top 1@0, right 1@0, bottom 1@0, left 1@0 + 2@1 (1 px #15161c) | top 2@0, right 2@0, bottom 2@0, left 2@0 + 3@2 (2 px #15161c) |  |
| controls | light, normal@1 | switch opt.switch | plain | focus | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 + 3@1 (2 px #15161c + 1 px #817f88) | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 + 2@1 (2 px #15161c + 1 px #817f88) | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 2@-4 + 3@1 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | plain | focus+hover | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 + 3@1 (2 px #15161c + 1 px #15161c) | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 + 2@1 (2 px #15161c + 1 px #15161c) | top 2@-4 + 2@0, right 2@-4 + 2@0, bottom 2@-4 + 2@0, left 2@-4 + 2@0 + 3@2 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | switch opt.switch | plain | pressed | top 3@0, right 3@0, bottom 3@0, left 3@0 + 3@3 (3 px #15161c) | top 3@0, right 3@0, bottom 3@0, left 3@0 + 2@3 (3 px #15161c) | top 2@2, right 2@0 + 2@4 dashed, bottom 2@2, left 2@0 + 2@2 + 2@4 dashed + 3@6 dashed (2 px #fdfbfe) |  |
| controls | light, normal@1 | switch opt.switch | disabled | rest | top 1@0, right none, bottom 1@0, left 1@0 + 1@1 + 2@2 (1 px #817f88) | top 1@0, right none, bottom 1@0, left 1@0 + 1@1 + 1@2 (1 px #817f88) | top 1@0 dashed, right 1@0 dashed, bottom 1@0 dashed, left 3@1 (1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | disabled | hover | top 1@0, right none, bottom 1@0, left 1@0 + 1@1 + 2@2 (1 px #817f88) | top 1@0, right none, bottom 1@0, left 1@0 + 1@1 + 1@2 (1 px #817f88) | top 1@0 dashed, right 1@0 dashed, bottom 1@0 dashed, left 3@1 (1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | disabled | pressed | top 1@0, right none, bottom 1@0, left 1@0 + 1@1 + 2@2 (1 px #817f88) | top 1@0, right none, bottom 1@0, left 1@0 + 1@1 + 1@2 (1 px #817f88) | top 1@0 dashed, right 1@0 dashed, bottom 1@0 dashed, left 3@1 (1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | error | rest | top 2@0, right 2@0, bottom 2@0, left 2@0 + 3@2 (2 px #8a423b) | top 2@0, right 2@0, bottom 2@0, left 2@0 + 2@2 (2 px #8a423b) | top 2@0, right 2@0, bottom 2@0, left 2@0 + 3@2 (2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | error | hover | top 3@0, right 3@0, bottom 3@0, left 3@0 + 3@3 (3 px #8a423b) | top 3@0, right 3@0, bottom 3@0, left 3@0 + 2@3 (3 px #8a423b) | top 2@0, right 2@0, bottom 2@0, left 2@0 + 3@2 (2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | error | focus | top 2@-4 + 2@0, right 2@-4 + 2@0, bottom 2@-4 + 2@0, left 2@-4 + 2@0 + 3@2 (2 px #15161c + 2 px #8a423b) | top 2@-4 + 2@0, right 2@-4 + 2@0, bottom 2@-4 + 2@0, left 2@-4 + 2@0 + 2@2 (2 px #15161c + 2 px #8a423b) | top 2@-4 + 2@0, right 2@-4 + 2@0, bottom 2@-4 + 2@0, left 2@-4 + 2@0 + 3@2 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | error | focus+hover | top 2@-4 + 3@0, right 2@-4 + 3@0, bottom 2@-4 + 3@0, left 2@-4 + 3@0 + 3@3 (2 px #15161c + 3 px #8a423b) | top 2@-4 + 3@0, right 2@-4 + 3@0, bottom 2@-4 + 3@0, left 2@-4 + 3@0 + 2@3 (2 px #15161c + 3 px #8a423b) | top 2@-4 + 2@0, right 2@-4 + 2@0, bottom 2@-4 + 2@0, left 2@-4 + 2@0 + 3@2 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | error | pressed | top 5@-2, right 2@-2 + 1@0 + 2@1, bottom 5@-2, left 5@-2 + 3@3 (5 px #8a423b) | top 5@-2, right 2@-2 + 1@0 + 2@1, bottom 5@-2, left 5@-2 + 2@3 (5 px #8a423b) | top 2@2, right 2@0 + 2@4 dashed, bottom 2@2, left 2@0 + 2@2 + 2@4 dashed + 3@6 dashed (2 px #fdfbfe) |  |
| controls | light, normal@1 | switch opt.switch | selected | rest | top none, right 4@0, bottom none, left none (none) | top none, right 4@0, bottom none, left none (none) | top none, right 4@0, bottom none, left none (none) |  |
| controls | light, normal@1 | switch opt.switch | selected | hover | top none, right 3@1, bottom none, left none (none) | top none, right 3@1, bottom none, left none (none) | top none, right 5@0, bottom none, left none (none) |  |
| controls | light, normal@1 | switch opt.switch | selected | focus | top 2@-4, right 2@-4 + 4@0, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 4@0, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 4@0, bottom 2@-4, left 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | switch opt.switch | selected | focus+hover | top 2@-4, right 2@-4 + 3@1, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 3@1, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 5@0, bottom 2@-4, left 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | switch opt.switch | selected | pressed | top none, right 1@0 + 2@1 + 1@3 + 2@4, bottom none, left none (none) | top none, right 1@0 + 2@1 + 1@3 + 2@4, bottom none, left none (none) | top none, right 5@0, bottom none, left none (none) |  |
| controls | light, normal@1 | switch opt.switch | selected and disabled | rest | top none, right none, bottom 1@0, left 1@0 (none) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #817f88) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed, left 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | selected and disabled | hover | top none, right none, bottom 1@0, left 1@0 (none) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #817f88) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed, left 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | selected and disabled | pressed | top none, right none, bottom 1@0, left 1@0 (none) | top 1@0, right none, bottom 1@0, left 1@0 (1 px #817f88) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed, left 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | switch opt.switch | selected and error | rest | top 2@0, right 2@0 + 3@2, bottom 2@0, left 2@0 (2 px #8a423b) | top 2@0, right 2@0 + 3@2, bottom 2@0, left 2@0 (2 px #8a423b) | top 2@0, right 2@0 + 3@2, bottom 2@0, left 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | selected and error | hover | top 4@-1, right 2@-1 + 2@1 + 3@3, bottom 4@-1, left 4@-1 (4 px #8a423b) | top 4@-1, right 2@-1 + 2@1 + 3@3, bottom 4@-1, left 4@-1 (4 px #8a423b) | top 2@0, right 2@0 + 3@2, bottom 2@0, left 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | selected and error | focus | top 2@-4 + 2@0, right 2@-4 + 2@0 + 3@2, bottom 2@-4 + 2@0, left 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | top 2@-4 + 2@0, right 2@-4 + 2@0 + 3@2, bottom 2@-4 + 2@0, left 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | top 2@-4 + 2@0, right 2@-4 + 2@0 + 3@2, bottom 2@-4 + 2@0, left 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | selected and error | focus+hover | top 2@-4 + 4@-1, right 2@-4 + 1@-2 + 2@-1 + 2@1 + 3@3, bottom 2@-4 + 4@-1, left 2@-4 + 1@-2 + 4@-1 (2 px #15161c + 4 px #8a423b) | top 2@-4 + 4@-1, right 2@-4 + 1@-2 + 2@-1 + 2@1 + 3@3, bottom 2@-4 + 4@-1, left 2@-4 + 1@-2 + 4@-1 (2 px #15161c + 4 px #8a423b) | top 2@-4 + 2@0, right 2@-4 + 2@0 + 3@2, bottom 2@-4 + 2@0, left 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | switch opt.switch | selected and error | pressed | top 6@-3, right 3@-3 + 1@0 + 2@1 + 3@3, bottom 6@-3, left 6@-3 (6 px #8a423b) | top 6@-3, right 3@-3 + 1@0 + 2@1 + 3@3, bottom 6@-3, left 6@-3 (6 px #8a423b) | top none, right 5@0, bottom none, left none (none) |  |
| controls | light, normal@1 | field in | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| controls | light, normal@1 | field in | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | field in | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | field in | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field in | plain | pressed | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field in | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | field in | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | field in | disabled | pressed | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | field in | readonly | rest | top none, right none, bottom 1@0, left none (none) | none (none) | 1@0 (1 px #7883b2) |  |
| controls | light, normal@1 | field in | readonly | hover | top none, right none, bottom 1@0, left none (none) | none (none) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | field in | readonly | focus | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #7883b2) |  |
| controls | light, normal@1 | field in | readonly | focus+hover | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field in | readonly | pressed | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field in | error | rest | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field in | error | hover | 3@0 (3 px #8a423b) | 3@0 (3 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field in | error | focus | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field in | error | focus+hover | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field in | error | pressed | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field in | error and readonly | rest | top none, right none, bottom 2@0, left none (none) | top none, right none, bottom 2@0, left none (none) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field in | error and readonly | hover | top none, right none, bottom 2@0, left none (none) | top none, right none, bottom 2@0, left none (none) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field in | error and readonly | focus | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field in | error and readonly | focus+hover | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field in | error and readonly | pressed | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field area | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| controls | light, normal@1 | field area | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | field area | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | field area | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field area | plain | pressed | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field area | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | field area | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | field area | disabled | pressed | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | field area | readonly | rest | top none, right none, bottom 1@0, left none (none) | none (none) | 1@0 (1 px #7883b2) |  |
| controls | light, normal@1 | field area | readonly | hover | top none, right none, bottom 1@0, left none (none) | none (none) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | field area | readonly | focus | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #7883b2) |  |
| controls | light, normal@1 | field area | readonly | focus+hover | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field area | readonly | pressed | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field area | error | rest | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field area | error | hover | 3@0 (3 px #8a423b) | 3@0 (3 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field area | error | focus | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field area | error | focus+hover | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field area | error | pressed | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | field area | error and readonly | rest | top none, right none, bottom 2@0, left none (none) | top none, right none, bottom 2@0, left none (none) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field area | error and readonly | hover | top none, right none, bottom 2@0, left none (none) | top none, right none, bottom 2@0, left none (none) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | field area | error and readonly | focus | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field area | error and readonly | focus+hover | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | field area | error and readonly | pressed | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | select select | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| controls | light, normal@1 | select select | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | select select | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| controls | light, normal@1 | select select | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | select select | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | select select | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| controls | light, normal@1 | select select | error | rest | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | select select | error | hover | 3@0 (3 px #8a423b) | 3@0 (3 px #8a423b) | 2@0 (2 px #8a423b) |  |
| controls | light, normal@1 | select select | error | focus | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | select select | error | focus+hover | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| controls | light, normal@1 | radio seg-item | selected | rest | top 1@-1, right 4@-1 dashed, bottom 3.5@-0.5, left 3.5@-0.5 dashed (1 px #817f88) | top 1@0, right 1@0, bottom 5.5@-0.5, left 1@0 (1 px #15161c) | top 1@0, right 2@-1, bottom 1.5@-0.5 + 2@2, left 1@0 (1 px #15161c) |  |
| controls | light, normal@1 | radio seg-item | selected | hover | top 1.5@-0.5, right 4@-1, bottom 3.5@-0.5, left 3.5@-0.5 dashed (1.51 px #15161c) | top 1@0, right 1@0, bottom none, left 1@0 (1 px #15161c) | top 2@0, right 3@-1, bottom 2.5@-0.5, left 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | radio seg-item | selected | focus | top 2@-4 + 1@-1, right 4@-1 dashed, bottom 2@-4 + 3.5@-0.5, left 2@-4 + 3.5@-0.5 dashed (2 px #15161c + 1 px #817f88) | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 5.5@-0.5, left 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | top 1@0, right 2@-1, bottom 1.5@-0.5 + 2@2, left 1@0 (1 px #15161c) |  |
| controls | light, normal@1 | radio seg-item | selected | focus+hover | top 2@-4 + 1.5@-0.5, right 4@-1, bottom 2@-4 + 3.5@-0.5, left 2@-4 + 3.5@-0.5 dashed (2 px #15161c + 1.51 px #15161c) | top 1@0, right 1@0, bottom none, left 1@0 (1 px #15161c) | top 2@-4 + 2@0, right 3@-1, bottom 2@-4 + 2.5@-0.5, left 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | radio seg-item | selected | pressed | top 3.5@-0.5, right 4@-1, bottom 3.5@-0.5, left 3.5@-0.5 (3.51 px #15161c) | top 3@0, right 3@0, bottom none, left 3@0 (3 px #15161c) | top 2@0 + 2@4, right 3@-1 + 2@4, bottom 2.5@-0.5 + 2@4, left 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| controls | light, normal@1 | radio seg-item | plain | rest | top none, right none, bottom none, left 2@2 (none) | top 1.5@-1, right 1@0, bottom 1@0, left 1@0 + 2@3 (1.53 px #15161c) | top none, right 1@0, bottom 1@0, left 1@0 (none) |  |
| controls | light, normal@1 | radio seg-item | plain | hover | top 1.5@-0.5, right 1@0, bottom 1.5@-0.5, left 1@0 (1.51 px #15161c) | top 2@-1, right 1@0, bottom 1@0, left 1@0 + 2@3 (2 px #15161c) | top none, right 2@0, bottom 2@0, left 2@0 (none) |  |
| controls | light, normal@1 | radio seg-item | plain | focus | top 2@-4, right 2@-4, bottom 2@-4, left 2@-4 + 2@2 (2 px #15161c) | top 2@-4 + 1.5@-1, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 (2 px #15161c + 1.53 px #15161c) | top none, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 (none) |  |
| controls | light, normal@1 | radio seg-item | plain | focus+hover | top 2@-4 + 1.5@-0.5, right 2@-4 + 1@0, bottom 2@-4 + 1.5@-0.5, left 2@-4 + 1@0 (2 px #15161c + 1.51 px #15161c) | top 2@-4 + 2@-1, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 1@0 + 2@3 (2 px #15161c + 2 px #15161c) | top 6@-4, right 2@-4 + 2@0, bottom 2@-4 + 2@0, left 2@-4 + 2@0 (6 px #15161c) |  |
| controls | light, normal@1 | radio seg-item | plain | pressed | top 3.5@-0.5, right 3@0, bottom 3.5@-0.5, left 3@0 (3.51 px #15161c) | top 4@-1, right 3@0, bottom 3@0, left 4.5@0.5 (4 px #15161c) | top 2@4, right 2@0 + 2@4, bottom 2@0 + 2@4, left 2@0 + 2@4 (2 px #15161c) |  |
| controls | light, normal@1 | radio seg-item | disabled | rest | top 1@-1, right 1@-1, bottom 1@-1, left none (1 px #817f88) | top none, right none, bottom 1@0, left 1@0 (none) | top none, right 1@0 dashed, bottom 1@0 dashed, left 1@0 (none) |  |
| controls | light, normal@1 | radio seg-item | disabled | hover | top 1@-1, right 1@-1, bottom 1@-1, left none (1 px #817f88) | top none, right none, bottom 1@0, left 1@0 (none) | top none, right 1@0 dashed, bottom 1@0 dashed, left 1@0 dashed (none) |  |
| controls | light, normal@1 | radio seg-item | disabled | pressed | top 1@-1, right 1@-1, bottom 1@-1, left none (1 px #817f88) | top none, right none, bottom 1@0, left none (none) | top none, right 1@0 dashed, bottom 1@0 dashed, left 1@0 dashed (none) |  |
| controls | light, normal@1 | tab tab | selected | rest | top none, right none, bottom 3@0, left none (none) | none (none) | none (none) |  |
| controls | light, normal@1 | tab tab | selected | hover | top 1@0, right 1@0, bottom 3@0, left 1@0 (1 px #15161c) | none (none) | top none, right none, bottom none, left 2@0 (none) |  |
| controls | light, normal@1 | tab tab | selected | focus | top 2@-4, right 3@-5, bottom 2@-4 + 3@0, left 2@-4 (2 px #15161c) | 2@4 (2 px #15161c) | top 2@-4, right none, bottom 2@-4 dashed, left 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | tab tab | selected | focus+hover | top 2@-4 + 1@0, right 3@-5 + 1@0, bottom 2@-4 + 3@0, left 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | top 2@4, right 2@4, bottom none, left 2@4 (2 px #15161c) | top 2@-4, right none, bottom 2@-4 dashed, left 2@-4 + 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | tab tab | selected | pressed | 3@0 (3 px #15161c) | top 3@0, right 3@0, bottom none, left 3@0 (3 px #15161c) | top none, right none, bottom none, left 2@0 + 2@4 (none) |  |
| controls | light, normal@1 | tab tab | plain | rest | none (none) | none (none) | none (none) |  |
| controls | light, normal@1 | tab tab | plain | hover | 1@0 (1 px #15161c) | top none, right none, bottom 1@0, left none (none) | top none, right none, bottom none, left 2@0 (none) |  |
| controls | light, normal@1 | tab tab | plain | focus | top 2@-4, right 2@-4, bottom 2@-4, left none (2 px #15161c) | 2@4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | tab tab | plain | focus+hover | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4 + 1@0, left 1@0 (2 px #15161c + 1 px #15161c) | top 2@4, right 2@4, bottom 1@0 + 2@4, left 2@4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4, left 2@-4 + 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | tab tab | plain | pressed | 3@0 (3 px #15161c) | top 4@-1, right 3@0, bottom 1@-1 + 3@0, left none (4 px #15161c) | top none, right none, bottom none, left 2@0 + 2@4 (none) |  |
| controls | light, normal@1 | tab tab | disabled | rest | none (none) | none (none) | top 2@2 dashed, right none, bottom none, left none (2 px #15161c) |  |
| controls | light, normal@1 | tab tab | disabled | hover | none (none) | none (none) | top 2@2 dashed, right none, bottom none, left 2@0 (2 px #15161c) |  |
| controls | light, normal@1 | tab tab | disabled | pressed | none (none) | none (none) | top 2@2 dashed, right none, bottom none, left 2@0 + 2@4 (2 px #15161c) |  |
| controls | light, normal@1 | option row | plain | rest | none (none) | none (none) | top none, right none, bottom 1@0, left none (none) |  |
| controls | light, normal@1 | option row | plain | hover | 1@0 (1 px #15161c) | top none, right none, bottom 1@0, left none (none) | top none, right none, bottom 1@0, left 2@0 (none) |  |
| controls | light, normal@1 | option row | plain | focus | 2@3 (2 px #15161c) | 2@4 (2 px #15161c) | top 2@2, right 2@2, bottom 1@0 + 2@2, left 2@2 (2 px #15161c) |  |
| controls | light, normal@1 | option row | plain | focus+hover | 1@0 + 2@3 (1 px #15161c + 2 px #15161c) | top 2@4, right 2@4, bottom 1@0 + 2@4, left 2@4 (2 px #15161c) | top 2@2, right 2@2, bottom 1@0 + 2@2, left 4@0 (2 px #15161c) |  |
| controls | light, normal@1 | option row | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | top none, right none, bottom 1@0, left 2@0 + 2@4 (none) |  |
| controls | light, normal@1 | option row | selected | rest | top none, right none, bottom none, left 3@3 (none) | top none, right none, bottom none, left 4@0 (none) | top none, right none, bottom 1@0, left none (none) |  |
| controls | light, normal@1 | option row | selected | hover | top 1@0, right 1@0, bottom 2@-1, left 1@0 + 3@3 (1 px #15161c) | top none, right none, bottom 1@0, left 4@0 (none) | top 1@-1, right none, bottom 1@0, left 2@0 (1 px #817f88) |  |
| controls | light, normal@1 | option row | selected | focus | top 2@3, right 2@3, bottom 2@3, left 1@3 + 2.5@4 (2 px #15161c) | top 2@4, right 2@4, bottom 2@4, left 6@0 (2 px #15161c) | top 2@2, right 2@2, bottom 1@0 + 2@2, left 2@2 (2 px #15161c) |  |
| controls | light, normal@1 | option row | selected | focus+hover | top 1@0 + 2@3, right 1@0 + 2@3, bottom 2@-1 + 2@3, left 1@0 + 1@3 + 2.5@4 (1 px #15161c + 2 px #15161c) | top 2@4, right 2@4, bottom 1@0 + 2@4, left 6@0 (2 px #15161c) | top 1@-1 + 2@2, right 2@2, bottom 1@0 + 2@2, left 4@0 (1 px #817f88 + 2 px #15161c) |  |
| controls | light, normal@1 | option row | selected | pressed | top 3@0, right 3@0, bottom 4@-1, left 6@0 (3 px #15161c) | top 3@0, right 3@0, bottom 3@0, left 4@0 (3 px #15161c) | top 1@-1, right none, bottom 1@0, left 2@0 + 2@4 (1 px #817f88) |  |
| controls | light, normal@1 | option row | selected and disabled | rest | top none, right none, bottom none, left 3@3 (none) | top none, right none, bottom none, left 4@0 (none) | top none, right none, bottom 1@0, left none (none) |  |
| controls | light, normal@1 | option row | selected and disabled | hover | top none, right none, bottom none, left 3@3 (none) | top none, right none, bottom none, left 4@0 (none) | top none, right none, bottom 1@0, left none (none) |  |
| controls | light, normal@1 | option row | selected and disabled | pressed | top none, right none, bottom none, left 3@3 (none) | top none, right none, bottom none, left 4@0 (none) | top none, right none, bottom 1@0, left none (none) |  |
| controls | light, normal@1 | link | plain | rest | top none, right none, bottom 1@-1, left none (none) | none (none) | none (none) |  |
| controls | light, normal@1 | link | plain | hover | top none, right none, bottom 2@-2, left none (none) | none (none) | none (none) |  |
| controls | light, normal@1 | link | plain | focus | top 2@-4, right 2@-4, bottom 2@-4 + 1@-1, left 2@-4 (2 px #15161c) | top 2@-4 dashed, right 2@-4 dashed, bottom none, left 2@-4 dashed (2 px #15161c) | top 2@-4 dashed, right 2@-4 dashed, bottom none, left 2@-4 dashed (2 px #15161c) |  |
| controls | light, normal@1 | link | plain | focus+hover | top 2@-4, right 2@-4, bottom 4@-4, left 2@-4 (2 px #15161c) | top 2@-4 dashed, right 2@-4 dashed, bottom none, left 2@-4 dashed (2 px #15161c) | top 2@-4 dashed, right 2@-4 dashed, bottom none, left 2@-4 dashed (2 px #15161c) |  |
| controls | light, normal@1 | link | plain | pressed | top none, right none, bottom 3@-3, left none (none) | none (none) | none (none) |  |
| controls | light, normal@1 | link link-alone | plain | rest | top none, right none, bottom 1@3, left none (none) | top none, right none, bottom 1@3, left none (none) | none (none) |  |
| controls | light, normal@1 | link link-alone | plain | hover | top none, right none, bottom 2@2, left none (none) | top none, right none, bottom 2@2, left none (none) | none (none) |  |
| controls | light, normal@1 | link link-alone | plain | focus | top 2@-4, right 2@-4, bottom 2@-4 + 1@3, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 1@3, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | link link-alone | plain | focus+hover | top 2@-4, right 2@-4, bottom 2@-4 + 2@2, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@2, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| controls | light, normal@1 | link link-alone | plain | pressed | top none, right none, bottom 3@1, left none (none) | top none, right none, bottom 3@1, left none (none) | none (none) |  |
| form-errors | light, normal@1 | link | plain | rest | none (none) | none (none) | none (none) |  |
| form-errors | light, normal@1 | link | plain | hover | none (none) | none (none) | none (none) |  |
| form-errors | light, normal@1 | link | plain | focus | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| form-errors | light, normal@1 | link | plain | focus+hover | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| form-errors | light, normal@1 | link | plain | pressed | none (none) | none (none) | none (none) |  |
| form-errors | light, normal@1 | field in | error | rest | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error | hover | 3@0 (3 px #8a423b) | 3@0 (3 px #8a423b) | 2@0 (2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error | focus | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error | focus+hover | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error | pressed | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | button btn | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| form-errors | light, normal@1 | button btn | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | button btn | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| form-errors | light, normal@1 | button btn | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | button btn | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | field in | readonly | rest | top none, right none, bottom 1@0, left none (none) | none (none) | 1@0 (1 px #7883b2) |  |
| form-errors | light, normal@1 | field in | readonly | hover | top none, right none, bottom 1@0, left none (none) | none (none) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | field in | readonly | focus | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #7883b2) |  |
| form-errors | light, normal@1 | field in | readonly | focus+hover | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | field in | readonly | pressed | top 2@-4, right 2@-4, bottom 2@-4 + 1@0, left 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | field in | error and readonly | rest | top none, right none, bottom 2@0, left none (none) | top none, right none, bottom 2@0, left none (none) | 2@0 (2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error and readonly | hover | top none, right none, bottom 2@0, left none (none) | top none, right none, bottom 2@0, left none (none) | 2@0 (2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error and readonly | focus | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error and readonly | focus+hover | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| form-errors | light, normal@1 | field in | error and readonly | pressed | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4, bottom 2@-4 + 2@0, left 2@-4 (2 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | button btn.quiet | plain | rest | none (none) | none (none) | 1@0 (1 px #817f88) |  |
| form-errors | light, normal@1 | button btn.quiet | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | button btn.quiet | plain | focus | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| form-errors | light, normal@1 | button btn.quiet | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | button btn.quiet | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | field in | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| form-errors | light, normal@1 | field in | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | field in | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| form-errors | light, normal@1 | field in | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | field in | plain | pressed | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | select select | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| form-errors | light, normal@1 | select select | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | select select | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| form-errors | light, normal@1 | select select | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected | rest | top 1@-1, right 3@0 dashed, bottom 3.5@-0.5, left 3.5@-0.5 dashed (1 px #817f88) | top 1@0, right 1@0, bottom 5@0, left 1@0 (1 px #15161c) | 1@0 (1 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected | hover | top 1.5@-0.5, right 3@0 dashed, bottom 3.5@-0.5, left 3.5@-0.5 dashed (1.51 px #15161c) | top 1@0, right 1@0, bottom none, left 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected | focus | top 2@-4 + 1@-1, right 2@-4 + 3@0 dashed, bottom 2@-4 + 3.5@-0.5, left 2@-4 + 3.5@-0.5 dashed (2 px #15161c + 1 px #817f88) | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4 + 5@0, left 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | top 2@-4 + 1@0, right 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected | focus+hover | top 2@-4 + 1.5@-0.5, right 2@-4 + 3@0 dashed, bottom 2@-4 + 3.5@-0.5, left 2@-4 + 3.5@-0.5 dashed (2 px #15161c + 1.51 px #15161c) | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4, left 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected | pressed | top 3.5@-0.5, right 3@0, bottom 3.5@-0.5, left 3.5@-0.5 (3.51 px #15161c) | top 3@0, right 3@0, bottom none, left 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | plain | rest | none (none) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| form-errors | light, normal@1 | radio seg-item | plain | hover | top 1.5@-0.5, right 1@0, bottom 1.5@-0.5, left none (1.51 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | plain | focus | top 2@-4, right 2@-4, bottom 2@-4, left 4@-4 dashed (2 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | top 2@-4 + 1@0, right 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| form-errors | light, normal@1 | radio seg-item | plain | focus+hover | top 2@-4 + 1.5@-0.5, right 2@-4 + 1@0, bottom 2@-4 + 1.5@-0.5, left 2@-4 + 1@0 (2 px #15161c + 1.51 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | plain | pressed | top 3.5@-0.5, right 3@0, bottom 3.5@-0.5, left none (3.51 px #15161c) | 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected and error | rest | top 2@-2, right 3@0 dashed, bottom 2@-2 + 3@0, left 2@-2 + 3@0 dashed (2 px #8a423b) | top 2@0, right 1@0 + 1@1, bottom 2@0 + 4@2, left 2@0 (2 px #8a423b) | 1@0 (1 px #8a423b) |  |
| form-errors | light, normal@1 | radio seg-item | selected and error | hover | top 2@-2 + 1@0, right 3@0 dashed, bottom 2@-2 + 3@0, left 2@-2 + 3@0 dashed (2 px #8a423b + 1 px #15161c) | top 1@0, right 1@0, bottom none, left 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected and error | focus | top 2@-4 + 2@-2, right 2@-4 + 3@0 dashed, bottom 2@-4 + 2@-2 + 3@0, left 2@-4 + 2@-2 + 3@0 dashed (2 px #15161c + 2 px #8a423b) | top 2@-4 + 2@0, right 2@-4 + 2@0, bottom 2@-4 + 2@0 + 4@2, left 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | top 2@-4 + 1@0, right 1@0, bottom 2@-4 + 1@0, left 2@-4 + 1@0 (2 px #15161c + 1 px #8a423b) |  |
| form-errors | light, normal@1 | radio seg-item | selected and error | focus+hover | top 2@-4 + 2@-2 + 1@0, right 2@-4 + 3@0 dashed, bottom 2@-4 + 2@-2 + 3@0, left 2@-4 + 2@-2 + 3@0 dashed (2 px #15161c + 2 px #8a423b + 1 px #15161c) | top 2@-4 + 1@0, right 2@-4 + 1@0, bottom 2@-4, left 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | radio seg-item | selected and error | pressed | top 2@-2 + 3@0, right 3@0, bottom 2@-2 + 3@0, left 2@-2 + 3@0 (2 px #8a423b + 3 px #15161c) | top 3@0, right 3@0, bottom none, left 3@0 (3 px #15161c) | 2@0 + 2@4 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | radio opt.ring | selected | rest | 1@0 (1.1 px #2a2a30) | 1@0 (1.1 px #292a2f) | none (none) |  |
| form-errors | light, normal@1 | radio opt.ring | selected | hover | 2@-1 (2.04 px #1e1f25) | 2@-1 (2.03 px #1d1e24) | none (none) |  |
| form-errors | light, normal@1 | radio opt.ring | selected | focus | 2@-4 + 1@0 (2 px #15161c + 1.1 px #2a2a30) | 2@-4 + 1@0 (2 px #15161c + 1.1 px #292a2f) | 2@-4 (2 px #15161c) |  |
| form-errors | light, normal@1 | radio opt.ring | selected | focus+hover | 2@-4 + 1@-2 + 2@-1 (1.95 px #15161c + 1.06 px #e8e6e9 + 2.04 px #1e1f25) | 2@-4 + 1@-2 + 2@-1 (1.95 px #15161c + 1.06 px #e8e6e9 + 2.03 px #1d1e24) | 2@-4 (2 px #15161c) |  |
| form-errors | light, normal@1 | radio opt.ring | selected | pressed | 3@-3 + 1@0 + 2@1 (2.95 px #15161c + 1 px #14161b + 2.09 px #15161c) | 3@-3 + 1@0 + 2@1 (2.95 px #15161c + 1 px #14161b + 2.09 px #15161c) | none (none) |  |
| form-errors | light, normal@1 | radio opt.ring | plain | rest | 1@0 (1.11 px #8c8a93) | 1@0 (1.11 px #8b8992) | 1@0 (1.11 px #8c8a92) |  |
| form-errors | light, normal@1 | radio opt.ring | plain | hover | 1@0 (1.1 px #2b2a31) | 1@0 (1.1 px #292a2f) | 2@0 (1.99 px #15161c) |  |
| form-errors | light, normal@1 | radio opt.ring | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1.11 px #8c8a93) | 2@-4 + 1@0 (2 px #15161c + 1.11 px #8b8992) | 2@-4 + 1@0 (2 px #15161c + 1.11 px #8c8a92) |  |
| form-errors | light, normal@1 | radio opt.ring | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1.1 px #2b2a31) | 2@-4 + 1@0 (2 px #15161c + 1.1 px #292a2f) | 2@-4 + 2@0 (2 px #15161c + 1.99 px #15161c) |  |
| form-errors | light, normal@1 | radio opt.ring | plain | pressed | 3@0 (3.02 px #15161c) | 3@0 (3 px #15161c) | 2@0 + 2@2 (1.99 px #15161c + 1.92 px #fdfbfe) |  |
| form-errors | light, normal@1 | field in.num | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| form-errors | light, normal@1 | field in.num | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | field in.num | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| form-errors | light, normal@1 | field in.num | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | field in.num | plain | pressed | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | select select | disabled | rest | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| form-errors | light, normal@1 | select select | disabled | hover | none (none) | top none, right none, bottom 1@0, left none (none) | 1@0 dashed (1 px #817f88) |  |
| form-errors | light, normal@1 | switch opt.switch | selected | rest | top none, right 3@0, bottom none, left none (none) | top none, right 4@0, bottom none, left none (none) | top none, right 4@0, bottom none, left none (none) |  |
| form-errors | light, normal@1 | switch opt.switch | selected | hover | top none, right 2@1, bottom none, left none (none) | top none, right 3@1, bottom none, left none (none) | top none, right 5@0, bottom none, left none (none) |  |
| form-errors | light, normal@1 | switch opt.switch | selected | focus | top 2@-4, right 2@-4 + 3@0, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 4@0, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 4@0, bottom 2@-4, left 2@-4 (2 px #15161c) |  |
| form-errors | light, normal@1 | switch opt.switch | selected | focus+hover | top 2@-4, right 2@-4 + 2@1, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 3@1, bottom 2@-4, left 2@-4 (2 px #15161c) | top 2@-4, right 2@-4 + 5@0, bottom 2@-4, left 2@-4 (2 px #15161c) |  |
| form-errors | light, normal@1 | switch opt.switch | selected | pressed | top none, right 1@0 + 2@1 + 1@3 + 1@4, bottom none, left none (none) | top none, right 1@0 + 2@1 + 1@3 + 2@4, bottom none, left none (none) | top none, right 5@0, bottom none, left none (none) |  |
| form-errors | light, normal@1 | field area | plain | rest | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) | 1@0 (1 px #817f88) |  |
| form-errors | light, normal@1 | field area | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | field area | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) | 2@-4 + 1@0 (2 px #15161c + 1 px #817f88) |  |
| form-errors | light, normal@1 | field area | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | field area | plain | pressed | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | checkbox opt.tick | error | rest | 2@0 (2.16 px #8a423b) | 2@0 (2 px #8a423b) | 2@0 (2 px #8a423b) |  |
| form-errors | light, normal@1 | checkbox opt.tick | error | hover | 3@0 (3 px #8a423b) | 3@0 (3 px #8a423b) | 2@0 (2 px #8a423b) |  |
| form-errors | light, normal@1 | checkbox opt.tick | error | focus | 2@-4 + 2@0 (1.98 px #15161c + 2.16 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| form-errors | light, normal@1 | checkbox opt.tick | error | focus+hover | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 3@0 (2 px #15161c + 3 px #8a423b) | 2@-4 + 2@0 (2 px #15161c + 2 px #8a423b) |  |
| form-errors | light, normal@1 | checkbox opt.tick | error | pressed | top 2@-2 + 1@0, right 5@-2, bottom 2@-2 + 1@0, left 5@-2 (1.94 px #8a423b + 1 px #89423a) | 5@-2 (5 px #8a423b) | 2@2 (2 px #fdfbfe) |  |
| form-errors | light, normal@1 | checkbox opt.tick | selected and disabled | rest | top 1@0 dashed + 3@1, right 1@0 + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed + 3@1, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88) |  |
| form-errors | light, normal@1 | checkbox opt.tick | selected and disabled | hover | top 1@0 dashed + 3@1, right 1@0 + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed + 3@1, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88) |  |
| form-errors | light, normal@1 | checkbox opt.tick | selected and disabled | pressed | top 1@0 dashed + 3@1, right 1@0 + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed + 3@1, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 + 3@1 (1 px #817f88 + 3 px #f3f1f4) | top 1@0 dashed, right 1@0 dashed + 3@1, bottom 1@0 dashed + 3@1, left 1@0 dashed + 3@1 (1 px #817f88) |  |
| form-errors | light, normal@1 | button btn.first | plain | rest | none (none) | none (none) | none (none) |  |
| form-errors | light, normal@1 | button btn.first | plain | hover | 1@4 (1 px #fdfbfe) | top none, right none, bottom 2@5, left none (none) | 2@2 (2 px #fdfbfe) |  |
| form-errors | light, normal@1 | button btn.first | plain | focus | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) | 2@-4 (2 px #15161c) |  |
| form-errors | light, normal@1 | button btn.first | plain | focus+hover | 2@-4 + 1@4 (2 px #15161c + 1 px #fdfbfe) | top 2@-4, right 2@-4, bottom 2@-4 + 2@5, left 2@-4 (2 px #15161c) | 2@-4 + 2@2 (2 px #15161c + 2 px #fdfbfe) |  |
| form-errors | light, normal@1 | button btn.first | plain | pressed | 3@4 (3 px #fdfbfe) | 3@4 (3 px #fdfbfe) | 2@2 + 2@6 (2 px #fdfbfe + 2 px #fdfbfe) |  |
| form-errors | light, normal@1 | button btn.danger | plain | rest | 1@0 (1 px #8a423b) | 1@0 (1 px #8a423b) | 1@0 (1 px #8a423b) |  |
| form-errors | light, normal@1 | button btn.danger | plain | hover | 1@0 (1 px #15161c) | 1@0 (1 px #15161c) | 2@0 (2 px #15161c) |  |
| form-errors | light, normal@1 | button btn.danger | plain | focus | 2@-4 + 1@0 (2 px #15161c + 1 px #8a423b) | 2@-4 + 1@0 (2 px #15161c + 1 px #8a423b) | 2@-4 + 1@0 (2 px #15161c + 1 px #8a423b) |  |
| form-errors | light, normal@1 | button btn.danger | plain | focus+hover | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 1@0 (2 px #15161c + 1 px #15161c) | 2@-4 + 2@0 (2 px #15161c + 2 px #15161c) |  |
| form-errors | light, normal@1 | button btn.danger | plain | pressed | 3@0 (3 px #15161c) | 3@0 (3 px #15161c) | 2@2 + 2@6 (2 px #fdfbfe + 2 px #fdfbfe) |  |
| items | light, normal@1 | menuitem item | plain | rest | top 1@-12 + 1@-8, right 1@-12 + 1@-8, bottom none, left 1@-12 + 1@-8 (1 px #7883b2 + 1 px #817f88) | top unread, right 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5, bottom none, left 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 (1 px #eceaed + 1 px #ebe9ec + 1 px #e9e7ea + 1 px #e8e6e9 + 1.75 px #e6e4e7 + 1.25 px #dad8db + 1 px #817f88) | top 2@-2, right 2@-2, bottom none, left 2@-2 (2 px #817f88) |  |
| items | light, normal@1 | menuitem item | plain | hover | top 1@-12 + 1@-8 + 1@0, right 1@-12 + 1@-8 + 1@0 dashed, bottom 2@-1, left 1@-12 + 1@-8 + 1@0 dashed (1 px #7883b2 + 1 px #817f88 + 1 px #15161c) | top unread, right 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 4@-4 + 1@0, bottom 2@-1, left 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 4@-4 + 1@0 (1 px #eceaed + 1 px #ebe9ec + 1 px #e9e7ea + 1 px #e8e6e9 + 1.75 px #e6e4e7 + 1.25 px #dad8db + 1 px #817f88 + 4 px #fdfbfe + 1 px #15161c) | top 2@-2, right 2@-2, bottom none, left 2@-2 + 2@0 (2 px #817f88) |  |
| items | light, normal@1 | menuitem item | plain | focus | top 1@-12 + 1@-8 + 2@3, right 1@-12 + 1@-8 + 2@3, bottom 2@3, left 1@-12 + 1@-8 + 2@3 (1 px #7883b2 + 1 px #817f88 + 2 px #15161c) | top unread, right 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 2@4, bottom 2@4, left 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 2@4 (1 px #eceaed + 1 px #ebe9ec + 1 px #e9e7ea + 1 px #e8e6e9 + 1.75 px #e6e4e7 + 1.25 px #dad8db + 1 px #817f88 + 2 px #15161c) | top 2@-2 + 2@2, right 2@-2 + 2@2, bottom 2@2, left 2@-2 + 2@2 (2 px #817f88 + 2 px #15161c) |  |
| items | light, normal@1 | menuitem item | plain | focus+hover | top 1@-12 + 1@-8 + 1@0 + 2@3, right 1@-12 + 1@-8 + 1@0 dashed + 2@3, bottom 2@-1 + 2@3, left 1@-12 + 1@-8 + 1@0 dashed + 2@3 (1 px #7883b2 + 1 px #817f88 + 1 px #15161c + 2 px #15161c) | top unread, right 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 4@-4 + 1@0 + 2@4, bottom 2@-1 + 2@4, left 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 4@-4 + 1@0 + 2@4 (1 px #eceaed + 1 px #ebe9ec + 1 px #e9e7ea + 1 px #e8e6e9 + 1.75 px #e6e4e7 + 1.25 px #dad8db + 1 px #817f88 + 4 px #fdfbfe + 1 px #15161c + 2 px #15161c) | top 2@-2 + 2@2, right 2@-2 + 2@2, bottom 2@2, left 2@-2 + 4@0 (2 px #817f88 + 2 px #15161c) |  |
| items | light, normal@1 | menuitem item | plain | pressed | top 1@-12 + 1@-8 + 3@0, right 1@-12 + 1@-8 + 3@0, bottom 4@-1, left 1@-12 + 1@-8 + 3@0 (1 px #7883b2 + 1 px #817f88 + 3 px #15161c) | top unread, right 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 4@-4 + 3@0, bottom 4@-1, left 1@-12 + 1@-11 + 1@-10 + 1@-9 + 2@-8 + 1@-6 + 1@-5 + 4@-4 + 3@0 (1 px #eceaed + 1 px #ebe9ec + 1 px #e9e7ea + 1 px #e8e6e9 + 1.75 px #e6e4e7 + 1.25 px #dad8db + 1 px #817f88 + 4 px #fdfbfe + 3 px #15161c) | top 2@-2, right 2@-2, bottom none, left 2@-2 + 2@0 + 2@4 (2 px #817f88) |  |
| items | light, normal@1 | menuitemcheckbox item | selected | rest | top none, right none, bottom none, left 3@3 (none) | top 2@-6, right 1@-6 + 1@-5, bottom none, left 1@-6 + 1@-5 + 4@0 (2 px #15161c) | none (none) |  |
| items | light, normal@1 | menuitemcheckbox item | selected | hover | top 1@0, right 1@0 dashed, bottom 1@0, left 1@0 dashed + 3@3 (1 px #15161c) | top 2@-6 + 1@0, right 1@-6 + 1@-5 + 1@0, bottom 1@0, left 1@-6 + 1@-5 + 5@0 (2 px #15161c + 1 px #15161c) | top none, right none, bottom none, left 2@0 (none) |  |
| items | light, normal@1 | menuitemcheckbox item | selected | focus | top 2@3, right 2@3, bottom 2@3, left 3@3 (2 px #15161c) | top 2@-6 + 2@4, right 1@-6 + 1@-5 + 2@4, bottom 2@4, left 1@-6 + 1@-5 + 6@0 (2 px #15161c + 2 px #15161c) | 2@2 (2 px #15161c) |  |
| items | light, normal@1 | menuitemcheckbox item | selected | focus+hover | top 1@0 + 2@3, right 1@0 dashed + 2@3, bottom 1@0 + 2@3, left 1@0 dashed + 3@3 (1 px #15161c + 2 px #15161c) | top 2@-6 + 1@0 + 2@4, right 1@-6 + 1@-5 + 1@0 + 2@4, bottom 1@0 + 2@4, left 1@-6 + 1@-5 + 6@0 (2 px #15161c + 1 px #15161c + 2 px #15161c) | top 2@2, right 2@2, bottom 2@2, left 4@0 (2 px #15161c) |  |
| items | light, normal@1 | menuitemcheckbox item | selected | pressed | top 3@0, right 3@0, bottom 3@0, left 6@0 (3 px #15161c) | top 2@-6 + 3@0, right 1@-6 + 1@-5 + 3@0, bottom 3@0, left 1@-6 + 1@-5 (2 px #15161c + 3 px #15161c) | top none, right none, bottom none, left 2@0 + 2@4 (none) |  |
| items | light, normal@1 | menuitem item | disabled | rest | top none, right 1@-8, bottom 1@-8, left 1@-8 (none) | top none, right 1@-5, bottom 1@-5, left 1@-5 (none) | top none, right 2@-2, bottom 1@-1, left 2@-2 (none) |  |
| items | light, normal@1 | menuitem item | disabled | hover | top none, right 1@-8, bottom 1@-8, left 1@-8 (none) | top none, right 1@-5, bottom 1@-5, left 1@-5 (none) | top none, right 2@-2, bottom 1@-1, left 2@-2 (none) |  |
| items | light, normal@1 | menuitem item | disabled | pressed | top none, right 1@-8, bottom 1@-8, left 1@-8 (none) | top none, right 1@-5, bottom 1@-5, left 1@-5 (none) | top none, right 2@-2, bottom 1@-1, left 2@-2 (none) |  |
| rows | light, normal@1 | option row | plain | rest | top none, right none, bottom none, left unread (none) | top none, right 1@-1, bottom 1@0, left 1@-1 (none) | top none, right 1@-1, bottom 1@0, left 1@-1 (none) |  |
| rows | light, normal@1 | option row | plain | hover | top 1@0, right 1@-1 + 1@0, bottom 1@0, left unread (1 px #15161c) | top none, right 1@-1, bottom 2@0, left 1@-1 (none) | top none, right 1@-1, bottom 1@0, left 1@-1 + 2@0 (none) |  |
| rows | light, normal@1 | option row | plain | focus | top 2@3, right 2@3, bottom 2@3, left unread (2 px #15161c) | top 2@4, right 1@-1 + 2@4, bottom 1@0 + 2@4, left 1@-1 + 2@4 (2 px #15161c) | top 2@2, right 1@-1 + 2@2, bottom 1@0 + 2@2, left 1@-1 + 2@2 (2 px #15161c) |  |
| rows | light, normal@1 | option row | plain | focus+hover | top 1@0 + 2@3, right 1@-1 + 1@0 + 2@3, bottom 1@0 + 2@3, left unread (1 px #15161c + 2 px #15161c) | top 2@4, right 1@-1 + 2@4, bottom 2@0 + 2@4, left 1@-1 + 2@4 (2 px #15161c) | top 2@2, right 1@-1 + 2@2, bottom 1@0 + 2@2, left 1@-1 + 4@0 (2 px #15161c) |  |
| rows | light, normal@1 | option row | plain | pressed | top 3@0, right 1@-1 + 3@0, bottom 3@0, left unread (3 px #15161c) | top 3@0, right 1@-1 + 3@0, bottom 4@0, left 1@-1 + 3@0 (3 px #15161c) | top none, right 1@-1, bottom 1@0, left 1@-1 + 2@0 + 2@4 (none) |  |
| rows | light, normal@1 | option row | selected | rest | top none, right none, bottom none, left unread (none) | top 1@-1, right 1@-1, bottom 1@0, left 1@-1 + 4@0 (1 px #817f88) | top 1@-1, right 1@-1, bottom 1@0, left 1@-1 (1 px #817f88) |  |
| rows | light, normal@1 | option row | selected | hover | top 1@0, right 1@-1 + 1@0, bottom 1@0, left unread (1 px #15161c) | top 1@-1, right 1@-1, bottom 2@0, left 1@-1 + 4@0 (1 px #817f88) | top 1@-1, right 1@-1, bottom 1@0, left 1@-1 + 2@0 (1 px #817f88) |  |
| rows | light, normal@1 | option row | selected | focus | top 2@3, right 2@3, bottom 2@3, left unread (2 px #15161c) | top 1@-1 + 2@4, right 1@-1 + 2@4, bottom 1@0 + 2@4, left 1@-1 + 6@0 (1 px #817f88 + 2 px #15161c) | top 1@-1 + 2@2, right 1@-1 + 2@2, bottom 1@0 + 2@2, left 1@-1 + 2@2 (1 px #817f88 + 2 px #15161c) |  |
| rows | light, normal@1 | option row | selected | focus+hover | top 1@0 + 2@3, right 1@-1 + 1@0 + 2@3, bottom 1@0 + 2@3, left unread (1 px #15161c + 2 px #15161c) | top 1@-1 + 2@4, right 1@-1 + 2@4, bottom 2@0 + 2@4, left 1@-1 + 6@0 (1 px #817f88 + 2 px #15161c) | top 1@-1 + 2@2, right 1@-1 + 2@2, bottom 1@0 + 2@2, left 1@-1 + 4@0 (1 px #817f88 + 2 px #15161c) |  |
| rows | light, normal@1 | option row | selected | pressed | top 3@0, right 1@-1 + 3@0, bottom 3@0, left unread (3 px #15161c) | top 3.5@-0.5, right 1@-1 + 3@0, bottom 4@0, left 1@-1 + 4@0 (3.51 px #15161c) | top 1@-1, right 1@-1, bottom 1@0, left 1@-1 + 2@0 + 2@4 (1 px #817f88) |  |
