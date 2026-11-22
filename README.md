# Практические работы по обработке больших данных

```text
go.mod
cmd/
  pr1/main.go       WebHDFS CLI
  pr2/main.go       генерация, MapReduce и рекомендации
  pr3/main.go       запросы MapReduce
  pr4/main.go       HITS
internal/
  pr1/              первая работа: код, документация и Docker Compose
  pr2/              вторая работа: код, данные и окружение Hadoop
  pr3/              третья работа: Go, Hive, Pig, данные и Docker
  pr4/              четвёртая работа: HITS и граф
pkg/
  webhdfs/          общий клиент HDFS
  stream/           чтение строк, TSV и группировка по ключу
```

Все работы используют один `go.mod`. Сборка всех программ: `make build`.

## Вторая работа

Запуск: `make pr2`.

через Pairs:

```bash
./bin/pr2 recommend --catalog /shop/pr2/input/catalog.tsv --results /shop/pr2/pairs --product 'Молоко'
```

через Stripes:

```bash
./bin/pr2 recommend --algorithm stripes --catalog /shop/pr2/input/catalog.tsv --results /shop/pr2/stripes --product 'Молоко'
```

Проверка совпадения всех частот:

```bash
./bin/pr2 compare --pairs /shop/pr2/pairs --stripes /shop/pr2/stripes
```

Ввод товара с клавиатуры:

```bash
./bin/pr2 recommend --catalog /shop/pr2/input/catalog.tsv --results /shop/pr2/pairs
```

## Форматы данных

`catalog.tsv`: ID и название товара через табуляцию. `orders.txt`: один заказ на строку, ID товаров через пробел. Вход считается корректным; ID не содержат пробелов, табуляций, запятых и двоеточий.

Pairs: `p000001,p000002<TAB>3`. Stripes: `p000001<TAB>p000002:3 p000003:2`. `<TAB>` обозначает табуляцию. Mapper сортирует товары и удаляет повторы. Пара хранится один раз: меньший ID первым, внутренний цикл начинается с `i + 1`. Советник ищет товар с любой стороны пары. Reducer получает записи, отсортированные Hadoop по ключу; тот же reducer используется как combiner.

Алгоритмы находятся в `internal/pr2/pairs.go` и `internal/pr2/stripes.go`. JSON в данных практики не используется; JSON в общем клиенте WebHDFS нужен для HTTP-протокола Hadoop.

## Работы 3 и 4

- [Работа 3](internal/pr3/README.md): `make pr3`.
- [Работа 4](internal/pr4/README.md): `make pr4 ITERATIONS=3`.
