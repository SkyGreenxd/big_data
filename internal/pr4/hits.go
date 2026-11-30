package pr4

import (
	"bufio"
	"errors"
	"io"
	"math"
	"os"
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
	// V carries both scores and keeps vertices with no edge contributions in the reduce input.
	emit(f[0], "V", f[1], f[2])
	neighbors := strings.Fields(f[3])
	sort.Strings(neighbors)

	for i, neighbor := range neighbors {
		if i > 0 && neighbor == neighbors[i-1] {
			continue
		}

		// In the hub pass, the list contains incoming neighbors from the authority pass.
		score := f[2]
		if stage == "hub" {
			score = f[1]
		}

		// E is keyed by the recipient and carries the sender ID and its contribution.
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
			// Senders form the incoming list in the authority pass and the outgoing list in the hub pass.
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

func Run(args []string, in io.Reader, out io.Writer) error {
	mode, stage := args[0], args[1]

	var normA, normH float64

	// Hadoop distributes the two global norms in a local file for each normalize mapper.
	if stage == "normalize" && mode == "map" {
		data, err := os.ReadFile("norms.tsv")
		if err != nil {
			return err
		}

		f := strings.Fields(string(data))
		normA, normH = num(f[1]), num(f[2])
	}

	w := bufio.NewWriter(out)
	emit := stream.Emitter(w)

	var err error
	if mode == "reduce" && (stage == "authority" || stage == "hub") {
		err = stream.Groups(in, func(key string, rows [][]string) {
			reduceScores(stage, key, rows, emit)
		})
	} else {
		var sumA, sumH float64

		err = stream.Rows(in, func(f []string) {
			if mode == "map" {
				switch stage {
				case "authority", "hub":
					mapScores(stage, f, emit)
				case "norm":
					emit("norm", value(num(f[1])*num(f[1])), value(num(f[2])*num(f[2])))
				case "normalize":
					a, h := num(f[1]), num(f[2])
					if normA != 0 {
						a /= normA
					}

					if normH != 0 {
						h /= normH
					}

					emit(f[0], value(a), value(h), f[3])
				}
			} else if stage == "norm" {
				sumA += num(f[1])
				sumH += num(f[2])
			} else {
				emit(f...)
			}
		})

		if mode == "reduce" && stage == "norm" {
			emit("norm", value(math.Sqrt(sumA)), value(math.Sqrt(sumH)))
		}
	}

	return errors.Join(err, w.Flush())
}
