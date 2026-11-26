package pr2

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strings"
)

type Product struct {
	ID   string
	Name string
}

type GeneratorConfig struct {
	Orders   int
	Products int
	MinItems int
	MaxItems int
	Seed     int64
}

var names = []string{
	"Кофе", "Молоко", "Сахар", "Печенье", "Шоколад",
	"Макароны", "Томатный соус", "Сыр", "Оливковое масло", "Базилик",
	"Чай", "Мёд", "Лимон", "Пряники", "Варенье",
	"Шампунь", "Кондиционер", "Мыло", "Гель для душа", "Зубная паста",
	"Тетрадь", "Ручка", "Карандаш", "Ластик", "Линейка",
	"Хлеб", "Масло", "Яйца", "Ветчина", "Йогурт",
}

func Generate(c GeneratorConfig, catalogOut, ordersOut io.Writer) error {
	products := make([]Product, c.Products)
	for i := 0; i < len(products); i++ {
		name := fmt.Sprintf("Товар %06d", i+1)
		if i < len(names) {
			name = names[i]
		}

		products[i] = Product{ID: fmt.Sprintf("p%06d", i+1), Name: name}
	}

	catalog := bufio.NewWriter(catalogOut)
	orders := bufio.NewWriter(ordersOut)

	for i := 0; i < len(products); i++ {
		product := products[i]
		_, _ = fmt.Fprintf(catalog, "%s\t%s\n", product.ID, product.Name)
	}

	rng := rand.New(rand.NewSource(c.Seed))
	for n := 0; n < c.Orders; n++ {
		size := c.MinItems + rng.Intn(c.MaxItems-c.MinItems+1)
		anchor := rng.Intn(c.Products)
		groupStart := anchor / 5 * 5

		groupEnd := groupStart + 5
		if groupEnd > c.Products {
			groupEnd = c.Products
		}

		ids := []string{products[anchor].ID}

		group := make([]int, 0, 5)
		rest := make([]int, 0, c.Products)

		for i := 0; i < len(products); i++ {
			if i == anchor {
				continue
			}

			if i >= groupStart && i < groupEnd {
				group = append(group, i)
			} else {
				rest = append(rest, i)
			}
		}

		rng.Shuffle(len(group), func(i, j int) { group[i], group[j] = group[j], group[i] })
		rng.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })

		for len(ids) < size {
			pool := &rest
			if len(group) > 0 && (len(rest) == 0 || rng.Float64() < 0.8) {
				pool = &group
			}

			index := (*pool)[len(*pool)-1]
			*pool = (*pool)[:len(*pool)-1]

			ids = append(ids, products[index].ID)
		}

		_, _ = fmt.Fprintln(orders, strings.Join(ids, " "))
	}
	// Both buffered writers report earlier write errors on Flush.
	return errors.Join(catalog.Flush(), orders.Flush())
}
