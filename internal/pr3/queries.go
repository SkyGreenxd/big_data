package pr3

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/SkyGreenxd/bigdata/pkg/stream"
)

func num(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)

	return n
}

func text(n int64) string { return strconv.FormatInt(n, 10) }

type replicatedJoin map[string][][]string

func initializeReplicatedJoin(path string) (replicatedJoin, error) {
	fs, err := newHDFSClient()
	if err != nil {
		return nil, err
	}

	file, err := fs.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	lookup := make(replicatedJoin)
	err = stream.Rows(file, func(fields []string) {
		id := fields[0]
		lookup[id] = append(lookup[id], fields)
	})

	return lookup, err
}

func (join replicatedJoin) Map(key string, row []string, emitMatch func(reference, row []string)) {
	matches := join[key]
	for i := 0; i < len(matches); i++ {
		emitMatch(matches[i], row)
	}
}

func mapper(stage string, fields []string, join replicatedJoin, emit func(...string)) {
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
		join.Map(fields[1], fields, func(customer, purchase []string) {
			purchaseID := purchase[0]
			customerID := purchase[1]
			productID := purchase[2]
			quantity := purchase[3]
			customerName := customer[1]
			city := customer[2]
			emit(purchaseID, customerID, customerName, city, productID, quantity)
		})
	case "products":
		join.Map(fields[2], fields, func(product, purchase []string) {
			category := product[2]
			quantity := purchase[3]
			unitPrice := num(product[3])
			lineTotal := num(quantity) * unitPrice
			emit(category, quantity, text(lineTotal))
		})
	case "city":
		join.Map(fields[4], fields, func(product, purchase []string) {
			city := purchase[3]
			category := product[2]
			quantity := purchase[5]
			unitPrice := num(product[3])
			lineTotal := num(quantity) * unitPrice
			emit(city+","+category, quantity, text(lineTotal))
		})
	}
}

func reducer(stage, key string, rows [][]string, emit func(...string)) {
	var a, b int64
	for _, row := range rows {
		a += num(row[1])
		b += num(row[2])
	}

	if stage == "city" {
		key = strings.ReplaceAll(key, ",", "\t")
	}
	emit(key, text(a), text(b))
}

func Run(args []string, in io.Reader, out io.Writer) error {
	mode, stage := args[0], args[1]

	outputBuffer := bufio.NewWriter(out)
	emit := stream.Emitter(outputBuffer)

	var err error

	switch {
	case mode == "map":
		var join replicatedJoin

		switch stage {
		case "customers":
			join, err = initializeReplicatedJoin(hdfsInputDir + "/customers/data.tsv")
		case "products", "city":
			join, err = initializeReplicatedJoin(hdfsInputDir + "/products/data.tsv")
		}
		if err != nil {
			return err
		}

		err = stream.Rows(in, func(f []string) {
			mapper(stage, f, join, emit)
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
