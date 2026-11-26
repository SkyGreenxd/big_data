package pr3

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/SkyGreenxd/bigdata/pkg/stream"
)

func num(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)

	return n
}

func text(n int64) string { return strconv.FormatInt(n, 10) }

func mapper(stage, source string, f []string, emit func(...string)) {
	switch stage {
	case "select":
		if num(f[3]) >= 10000 {
			emit(f...)
		}
	case "stats":
		emit(f[1], "1", f[3])
	case "customers":
		if source == "customers" {
			emit(f[0], "C", f[1], f[2])
		} else {
			emit(f[1], "S", f[0], f[2], f[3])
		}
	case "products":
		if source == "products" {
			emit(f[0], "P", f[2], f[3])
		} else {
			emit(f[2], "S", f[3])
		}
	case "city":
		if source == "products" {
			emit(f[0], "P", f[2], f[3])
		} else {
			emit(f[4], "S", f[3], f[5])
		}
	case "category":
		emit(f[0], f[1], f[2])
	case "city-category":
		emit(f[0]+","+f[1], f[2], f[3])
	}
}

func reducer(stage, key string, rows [][]string, emit func(...string)) {
	switch stage {
	case "stats", "category", "city-category":
		var a, b int64
		for i := 0; i < len(rows); i++ {
			a += num(rows[i][1])
			b += num(rows[i][2])
		}

		if stage == "city-category" {
			emit(strings.ReplaceAll(key, ",", "\t"), text(a), text(b))
		} else {
			emit(key, text(a), text(b))
		}
	case "customers", "products", "city":
		var dimension []string

		for i := 0; i < len(rows); i++ {
			if rows[i][1] != "S" {
				dimension = rows[i]
			}
		}

		if dimension == nil {
			return
		}

		for i := 0; i < len(rows); i++ {
			f := rows[i]
			if f[1] != "S" {
				continue
			}

			switch stage {
			case "customers":
				emit(f[2], key, dimension[2], dimension[3], f[3], f[4])
			case "products":
				emit(dimension[2], f[2], text(num(f[2])*num(dimension[3])))
			case "city":
				emit(f[2], dimension[2], f[3], text(num(f[3])*num(dimension[3])))
			}
		}
	}
}

func Run(args []string, in io.Reader, out io.Writer) error {
	mode, stage := args[0], args[1]

	source := os.Getenv("mapreduce_map_input_file")
	if source == "" {
		source = os.Getenv("map_input_file")
	}

	if len(args) > 2 {
		source = args[2]
	}

	if strings.Contains(source, "customers") {
		source = "customers"
	}

	if strings.Contains(source, "products") {
		source = "products"
	}

	w := bufio.NewWriter(out)
	emit := stream.Emitter(w)

	var err error
	if mode == "map" {
		err = stream.Rows(in, func(f []string) { mapper(stage, source, f, emit) })
	} else if stage == "select" {
		err = stream.Rows(in, func(f []string) { emit(f...) })
	} else {
		err = stream.Groups(in, func(key string, rows [][]string) { reducer(stage, key, rows, emit) })
	}

	return errors.Join(err, w.Flush())
}
