package stream

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func Lines(in io.Reader, consume func(string)) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 64*1024*1024)

	for scanner.Scan() {
		consume(scanner.Text())
	}

	return scanner.Err()
}

func Rows(in io.Reader, consume func([]string)) error {
	return Lines(in, func(line string) { consume(strings.Split(line, "\t")) })
}

func Groups(in io.Reader, consume func(string, [][]string)) error {
	var (
		key  string
		rows [][]string
	)

	err := Rows(in, func(f []string) {
		if len(rows) > 0 && f[0] != key {
			consume(key, rows)
			rows = nil
		}

		key = f[0]
		rows = append(rows, f)
	})

	if len(rows) > 0 {
		consume(key, rows)
	}

	return err
}

// Emitter writes tab-separated rows. Pass a buffered writer and check Flush
// to collect any write errors.
func Emitter(out io.Writer) func(...string) {
	return func(fields ...string) {
		_, _ = fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
