package pr2

import (
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/SkyGreenxd/bigdata/pkg/stream"
)

func Lines(in io.Reader, consume func(string)) error {
	return stream.Lines(in, consume)
}

func number(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)

	return n
}

func items(line string) []string {
	ids := strings.Fields(line)
	sort.Strings(ids)

	n := 0
	for _, id := range ids {
		if n == 0 || id != ids[n-1] {
			ids[n] = id
			n++
		}
	}

	return ids[:n]
}
