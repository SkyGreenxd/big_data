package pr2

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/SkyGreenxd/bigdata/pkg/webhdfs"
)

type Recommendation struct {
	Product Product
	Count   int64
}

func ReadCatalog(in io.Reader) ([]Product, error) {
	var products []Product

	err := Lines(in, func(line string) {
		id, name, _ := strings.Cut(line, "\t")
		products = append(products, Product{ID: id, Name: name})
	})

	return products, err
}

func WalkResults(fs *webhdfs.Client, dir, algorithm string, consume func(string, string, int64)) error {
	files, err := fs.List(dir)
	if err != nil {
		return err
	}

	for i := 0; i < len(files); i++ {
		file := files[i]
		if !strings.HasPrefix(file.PathSuffix, "part-") {
			continue
		}

		r, err := fs.OpenReader(path.Join(dir, file.PathSuffix))
		if err != nil {
			return err
		}

		readErr := Lines(r, func(line string) {
			key, value, _ := strings.Cut(line, "\t")
			if algorithm == "pairs" {
				a, b, _ := strings.Cut(key, ",")
				consume(a, b, number(value))
			} else {
				entries := strings.Fields(value)
				for i := 0; i < len(entries); i++ {
					b, count, _ := strings.Cut(entries[i], ":")
					consume(key, b, number(count))
				}
			}
		})
		if err := errors.Join(readErr, r.Close()); err != nil {
			return err
		}
	}

	return nil
}

func Recommend(fs *webhdfs.Client, dir, algorithm string, products []Product, name string, limit int) ([]Recommendation, error) {
	var target string

	for i := 0; i < len(products); i++ {
		product := products[i]
		if strings.EqualFold(product.Name, strings.TrimSpace(name)) {
			target = product.ID
		}
	}

	counts := make(map[string]int64)

	err := WalkResults(fs, dir, algorithm, func(a, b string, count int64) {
		if a == target {
			counts[b] += count
		} else if b == target {
			counts[a] += count
		}
	})
	if err != nil {
		return nil, err
	}

	var result []Recommendation

	for i := 0; i < len(products); i++ {
		product := products[i]
		if counts[product.ID] > 0 {
			result = append(result, Recommendation{product, counts[product.ID]})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Count != result[j].Count {
			return result[i].Count > result[j].Count
		}

		return result[i].Product.Name < result[j].Product.Name
	})

	return result[:min(limit, len(result))], nil
}

func Compare(fs *webhdfs.Client, pairsDir, stripesDir string) (int, error) {
	pairs := make(map[string]int64)

	err := WalkResults(fs, pairsDir, "pairs", func(a, b string, count int64) { pairs[a+","+b] += count })
	if err != nil {
		return 0, err
	}

	total := len(pairs)

	err = WalkResults(fs, stripesDir, "stripes", func(a, b string, count int64) { pairs[a+","+b] -= count })
	if err != nil {
		return 0, err
	}

	keys := slices.Sorted(maps.Keys(pairs))
	for i := 0; i < len(keys); i++ {
		pair := keys[i]
		if pairs[pair] != 0 {
			return 0, fmt.Errorf("different counts for %s", pair)
		}
	}

	return total, nil
}
