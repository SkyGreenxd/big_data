package pr2

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

func MapPairs(in io.Reader, out io.Writer) error {
	w := bufio.NewWriter(out)
	err := Lines(in, func(line string) {
		items := items(line)
		for i := 0; i < len(items); i++ {
			for j := i + 1; j < len(items); j++ {
				_, _ = fmt.Fprintf(w, "%s,%s\t1\n", items[i], items[j])
			}
		}
	})

	// Flush also reports any earlier buffered write error.
	return errors.Join(err, w.Flush())
}

func ReducePairs(in io.Reader, out io.Writer) error {
	w := bufio.NewWriter(out)

	var (
		current string
		total   int64
	)

	err := Lines(in, func(line string) {
		key, count, _ := strings.Cut(line, "\t")
		if key != current {
			if current != "" {
				_, _ = fmt.Fprintf(w, "%s\t%d\n", current, total)
			}

			current, total = key, 0
		}

		total += number(count)
	})

	if current != "" {
		_, _ = fmt.Fprintf(w, "%s\t%d\n", current, total)
	}
	// Flush also reports any earlier buffered write error.
	return errors.Join(err, w.Flush())
}
