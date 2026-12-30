// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"math/big"
	"slices"
	"strconv"
	"strings"
)

const (
	bothEnds    = 2
	fewestMarks = 2
	leastAtEnds = 3
	mostClaims  = 3
	mostSeries  = 4
)

// Claims is what a trend claims: how many values stand at each end, and of which series.
type Claims struct {
	Ends   *Number  `json:"ends"`
	Series []string `json:"series"`
}

// Mark is the place of a value of a trend.
type Mark struct {
	Long  string `json:"long"`
	Short string `json:"short"`
}

// Series is one line of a trend. A value that is missing is nil.
type Series struct {
	Name string    `json:"name"`
	Said string    `json:"said"`
	Runs []*Number `json:"runs"`
	Code bool      `json:"code"`
}

func (claims *Claims) check() error {
	const ends, series = memberClaims + "/ends", memberClaims + "/" + memberSeries

	switch {
	case claims.Ends == nil:
		return refuse(ErrAbsent, ends, "", addIt)
	case claims.Series == nil:
		return refuse(ErrAbsent, series, "", addIt)
	case !claims.Ends.IsInt() || claims.Ends.Cmp(big.NewRat(leastAtEnds, 1)) < 0:
		digits, _ := claims.Ends.FloatPrec()

		return refuse(ErrCount, ends, claims.Ends.FloatString(digits),
			"write a whole number, "+strconv.Itoa(leastAtEnds)+" or more")
	case len(claims.Series) == 0 || len(claims.Series) > mostClaims:
		return refuse(ErrCount, series, strconv.Itoa(len(claims.Series)),
			"name 1 at least, "+strconv.Itoa(mostClaims)+" at most")
	default:
		return nil
	}
}

func (mark *Mark) texts(field string) []text {
	return []text{
		{field: field + "/" + memberLong, words: mark.Long},
		{field: field + "/" + memberShort, words: mark.Short},
	}
}

func (series *Series) values() int {
	values := 0

	for _, run := range series.Runs {
		if run.measured() {
			values++
		}
	}

	return values
}

// CheckAsked wants what a claim cannot be judged without.
func (result *Result) checkAsked() error {
	for _, asked := range []struct {
		name  string
		there bool
	}{
		{name: memberPhrase, there: result.Phrase != ""},
		{name: memberRule, there: result.Rule != nil},
		{name: memberStatistic, there: result.Statistic != ""},
	} {
		if !asked.there {
			return refuse(ErrAbsent, asked.name, "", addIt+", or leave the claims out")
		}
	}

	if !*result.Rule.Apart {
		return refuse(ErrChoice, memberRule+"/"+memberApart, "false",
			"write true: a claim holds only where no value of one end reaches one of the other")
	}

	return result.Claims.check()
}

func (result *Result) checkClaims() error {
	claims := result.Claims
	if claims == nil {
		return nil
	}

	err := result.checkAsked()
	if err != nil {
		return err
	}

	names := make([]string, 0, len(result.Series))
	for index := range result.Series {
		names = append(names, result.Series[index].Name)
	}

	for index, name := range claims.Series {
		field := at(memberClaims+"/"+memberSeries, index)

		switch {
		case !slices.Contains(names, name):
			return refuse(ErrUnnamed, field, name,
				"write one of these: "+strings.Join(names, comma))
		case slices.Contains(claims.Series[:index], name):
			return refuse(ErrNames, field, name, "name each series once")
		default:
		}
	}

	return result.checkEnds()
}

// CheckEnds wants a value for each place of both ends, in each series that the claims compare:
// those named.
func (result *Result) checkEnds() error {
	claims := result.Claims

	for index := range result.Series {
		name, half := result.Series[index].Name, result.Series[index].values()/bothEnds
		claim := slices.Index(claims.Series, name)

		switch {
		case claim < 0, claims.Ends.Cmp(big.NewRat(int64(half), 1)) <= 0:
		case half >= leastAtEnds:
			return refuse(ErrCount, memberClaims+"/ends", claims.Ends.RatString(),
				"write "+strconv.Itoa(half)+" at most, half of the values of "+name+
					", or name another series")
		default:
			return refuse(ErrCount, at(memberClaims+"/"+memberSeries, claim), name,
				leaveItOut+", or the claims: it has too few values for two ends")
		}
	}

	return nil
}

// CheckTrend checks what only a trend has. Its series are checked as the things of any kind are.
func (result *Result) checkTrend() error {
	if result.Kind != Trend {
		return nil
	}

	marks := len(result.Marks)
	if marks < fewestMarks {
		return refuse(ErrCount, memberMarks, strconv.Itoa(marks),
			"write "+strconv.Itoa(fewestMarks)+" at least")
	}

	for index := range result.Marks {
		if result.Marks[index].Long == "" {
			return refuse(ErrAbsent, at(memberMarks, index)+"/"+memberLong, "", addIt)
		}
	}

	for _, series := range result.all() {
		if len(series.Runs) != marks {
			return refuse(ErrCount, series.field+"/"+memberRuns, strconv.Itoa(len(series.Runs)),
				"write "+strconv.Itoa(marks)+", one for each mark, and null where there is none")
		}
	}

	return result.checkClaims()
}
