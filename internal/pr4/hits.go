package pr4

import (
	"bufio"
	"errors"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/SkyGreenxd/bigdata/pkg/stream"
)

func num(s string) float64 {
	n, _ := strconv.ParseFloat(s, 64)

	return n
}

func value(n float64) string { return strconv.FormatFloat(n, 'g', 17, 64) }

func mapScores(stage string, f []string, emit func(...string)) {
	emit(f[0], "V", f[1], f[2])
	neighbors := strings.Fields(f[3])
	sort.Strings(neighbors)

	for i, neighbor := range neighbors {
		if i > 0 && neighbor == neighbors[i-1] {
			continue
		}

		score := f[2]
		if stage == "hub" {
			score = f[1]
		}

		emit(neighbor, "E", f[0], score)
	}
}

func reduceScores(stage, id string, rows [][]string, emit func(...string)) {
	var authority, hub, total float64

	neighbors := []string{}

	for _, f := range rows {
		if f[1] == "V" {
			authority, hub = num(f[2]), num(f[3])
		} else {
			total += num(f[3])
			neighbors = append(neighbors, f[2])
		}
	}

	sort.Strings(neighbors)

	if stage == "authority" {
		authority = total
	} else {
		hub = total
	}

	emit(id, value(authority), value(hub), strings.Join(neighbors, " "))
}

func normalizeScore(score, norm float64) float64 {
	if norm == 0 {
		return score
	}
	return score / norm
}

func runMapper(stage string, in io.Reader, emit func(...string)) error {
	switch stage {
	case "authority":
		return stream.Rows(in, func(fields []string) {
			mapScores(stage, fields, emit)
		})
	case "hub":
		norm, err := readAuthorityNorm()
		if err != nil {
			return err
		}

		return stream.Rows(in, func(fields []string) {
			fields[1] = value(normalizeScore(num(fields[1]), norm))
			mapScores(stage, fields, emit)
		})
	case "norm-authority", "normalize-hub":
		scoreColumn := 1
		if stage == "normalize-hub" {
			scoreColumn = 2
		}
		return stream.Rows(in, func(fields []string) {
			score := num(fields[scoreColumn])
			emit("norm", value(score*score))
		})
	}

	return nil
}

func runReducer(stage string, in io.Reader, emit func(...string)) error {
	switch stage {
	case "authority", "hub":
		return stream.Groups(in, func(key string, rows [][]string) {
			reduceScores(stage, key, rows, emit)
		})
	case "norm-authority", "normalize-hub":
		var sum float64
		err := stream.Rows(in, func(fields []string) {
			sum += num(fields[1])
		})
		if err != nil {
			return err
		}

		norm := math.Sqrt(sum)
		if stage == "normalize-hub" {
			return writeNormalizedHubs(norm, emit)
		}
		emit("norm", value(norm))
	}

	return nil
}

func Run(args []string, in io.Reader, out io.Writer) error {
	mode, stage := args[0], args[1]
	w := bufio.NewWriter(out)
	emit := stream.Emitter(w)

	var err error
	switch mode {
	case "map":
		err = runMapper(stage, in, emit)
	case "reduce":
		err = runReducer(stage, in, emit)
	}

	return errors.Join(err, w.Flush())
}
