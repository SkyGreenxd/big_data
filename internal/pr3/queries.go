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

func mapper(stage, source string, fields []string, emit func(...string)) {
	switch stage {
	case "select":
		unitPrice := num(fields[3])
		if unitPrice >= 10000 {
			emit(fields...)
		}
	case "stats":
		customerID := fields[1]
		quantity := fields[3]
		emit(customerID, "1", quantity)
	case "customers":
		if source == "customers" {
			customerID := fields[0]
			customerName := fields[1]
			city := fields[2]
			emit(customerID, "customer", customerName, city)
		} else {
			purchaseID := fields[0]
			customerID := fields[1]
			productID := fields[2]
			quantity := fields[3]
			emit(customerID, "purchase", purchaseID, productID, quantity)
		}
	case "products":
		if source == "products" {
			productID := fields[0]
			category := fields[2]
			unitPrice := fields[3]
			emit(productID, "product", category, unitPrice)
		} else {
			productID := fields[2]
			quantity := fields[3]
			emit(productID, "purchase", quantity)
		}
	case "city":
		if source == "products" {
			productID := fields[0]
			category := fields[2]
			unitPrice := fields[3]
			emit(productID, "product", category, unitPrice)
		} else {
			city := fields[3]
			productID := fields[4]
			quantity := fields[5]
			emit(productID, "purchase", city, quantity)
		}
	case "category":
		category := fields[0]
		quantity := fields[1]
		lineTotal := fields[2]
		emit(category, quantity, lineTotal)
	case "city-category":
		city := fields[0]
		category := fields[1]
		quantity := fields[2]
		lineTotal := fields[3]
		emit(city+","+category, quantity, lineTotal)
	}
}

func reducer(stage, key string, rows [][]string, emit func(...string)) {
	switch stage {
	case "stats", "category", "city-category":
		var a, b int64
		for i := range len(rows) {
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
		for i := range len(rows) {
			if rows[i][1] != "purchase" {
				dimension = rows[i]
			}
		}

		if dimension == nil {
			return
		}

		for i := range len(rows) {
			f := rows[i]
			if f[1] != "purchase" {
				continue
			}

			switch stage {
			case "customers":
				purchaseID := f[2]
				customerID := key
				customerName := dimension[2]
				city := dimension[3]
				productID := f[3]
				quantity := f[4]
				emit(purchaseID, customerID, customerName, city, productID, quantity)
			case "products":
				category := dimension[2]
				quantity := f[2]
				unitPrice := num(dimension[3])
				lineTotal := num(quantity) * unitPrice
				emit(category, quantity, text(lineTotal))
			case "city":
				city := f[2]
				category := dimension[2]
				quantity := f[3]
				unitPrice := num(dimension[3])
				lineTotal := num(quantity) * unitPrice
				emit(city, category, quantity, text(lineTotal))
			}
		}
	}
}

func Run(args []string, in io.Reader, out io.Writer) error {
	mode, stage := args[0], args[1]
	source := getSource()

	outputBuffer := bufio.NewWriter(out)
	emit := stream.Emitter(outputBuffer)

	var err error

	switch {
	case mode == "map":
		err = stream.Rows(in, func(f []string) {
			mapper(stage, source, f, emit)
		})
	case mode == "reduce" && stage == "select":
		err = stream.Rows(in, func(f []string) {
			emit(f...)
		})
	case mode == "reduce":
		err = stream.Groups(in, func(key string, rows [][]string) {
			reducer(stage, key, rows, emit)
		})
	}

	return errors.Join(err, outputBuffer.Flush())
}

func getSource() string {
	source := os.Getenv("mapreduce_map_input_file")

	if strings.Contains(source, "customers") {
		source = "customers"
	}

	if strings.Contains(source, "products") {
		source = "products"
	}

	return source
}
