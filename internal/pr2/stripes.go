package pr2

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// writeStripe leaves write errors in w for the caller to collect with Flush.
func writeStripe(w *bufio.Writer, key string, stripe map[string]int64) {
	ids := slices.Sorted(maps.Keys(stripe))
	_, _ = fmt.Fprintf(w, "%s\t", key)

	for _, id := range ids {
		_, _ = fmt.Fprintf(w, "%s:%d ", id, stripe[id])
	}

	_, _ = fmt.Fprintln(w)
}

func MapStripes(in io.Reader, out io.Writer) error {
	w := bufio.NewWriter(out)
	err := Lines(in, func(line string) {
		items := items(line)
		if len(items) < 2 {
			return
		}

		for i, item := range items[:len(items)-1] {
			stripe := make(map[string]int64)
			for _, neighbor := range items[i+1:] {
				stripe[neighbor] = 1
			}

			writeStripe(w, item, stripe)
		}
	})

	return errors.Join(err, w.Flush())
}

func ReduceStripes(in io.Reader, out io.Writer) error {
	w := bufio.NewWriter(out)

	var current string

	totals := make(map[string]int64)
	err := Lines(in, func(line string) {
		key, value, _ := strings.Cut(line, "\t")
		if key != current {
			if current != "" {
				writeStripe(w, current, totals)
			}

			current = key
			totals = make(map[string]int64)
		}

		entries := strings.Fields(value)
		for _, entry := range entries {
			id, count, _ := strings.Cut(entry, ":")
			totals[id] += number(count)
		}
	})

	if current != "" {
		writeStripe(w, current, totals)
	}

	return errors.Join(err, w.Flush())
}
