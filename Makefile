GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT_DIR := .bin/golangci-lint/$(GOLANGCI_LINT_VERSION)
GOLANGCI_LINT := $(GOLANGCI_LINT_DIR)/golangci-lint

.PHONY: build build-pr1 build-pr2 linux up up-pr1 pr1 pr2

build: build-pr1 build-pr2 build-pr3 build-pr4

build-pr1:
	mkdir -p bin
	go build -o bin/pr1 ./cmd/pr1

build-pr2:
	mkdir -p bin
	go build -o bin/pr2 ./cmd/pr2

linux:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/pr2-linux ./cmd/pr2

up:
	docker compose -f internal/pr2/compose.yaml up -d

up-pr1:
	docker compose -f internal/pr1/docker-compose.yaml up -d

pr1: build-pr1
	$(MAKE) up-pr1
	bash internal/pr1/scripts/wait-ready.sh
	./bin/pr1 localhost 9870 root

pr2: build-pr2 linux
	docker compose -f internal/pr1/docker-compose.yaml stop
	docker compose -f internal/pr2/compose.yaml up -d --wait --wait-timeout 180
	@set -eu; \
	local_dir=internal/pr2/data; \
	hdfs_dir=/shop/pr2; \
	./bin/pr2 generate --orders 10000 --products 30 --out "$$local_dir"; \
	./bin/pr2 upload --src "$$local_dir" --dst "$$hdfs_dir/input"; \
	docker compose -f internal/pr2/compose.yaml exec -T namenode hdfs dfs -rm -r -f "$$hdfs_dir/pairs" "$$hdfs_dir/stripes"; \
	for algorithm in pairs stripes; do \
	  docker compose -f internal/pr2/compose.yaml exec -T resourcemanager mapred streaming \
	    -D "mapreduce.job.name=shop-$$algorithm" -D mapreduce.job.reduces=2 \
	    -D mapreduce.input.fileinputformat.split.maxsize=1048576 \
	    -files /work/bin/pr2-linux#pr2 \
	    -input "$$hdfs_dir/input/orders.txt" -output "$$hdfs_dir/$$algorithm" \
	    -mapper "pr2 map --algorithm $$algorithm" \
	    -combiner "pr2 reduce --algorithm $$algorithm" \
	    -reducer "pr2 reduce --algorithm $$algorithm"; \
	done; \
	./bin/pr2 compare --pairs "$$hdfs_dir/pairs" --stripes "$$hdfs_dir/stripes"; \
	./bin/pr2 recommend --algorithm pairs --catalog "$$hdfs_dir/input/catalog.tsv" --results "$$hdfs_dir/pairs" --product 'Кофе'; \
	echo "Results: $$hdfs_dir; local data: $$local_dir"

.PHONY: pr3 pr4
pr3:
	$(MAKE) -C internal/pr3 run

pr4:
	$(MAKE) -C internal/pr4 run

.PHONY: build-pr3 build-pr4
build-pr3:
	mkdir -p bin
	go build -o bin/pr3 ./cmd/pr3

build-pr4:
	mkdir -p bin
	go build -o bin/pr4 ./cmd/pr4

.PHONY: lint fmt

lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run ./...

fmt: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) fmt ./...

$(GOLANGCI_LINT):
	@set -eu; \
	installer=$$(mktemp); \
	trap 'rm -f "$$installer"' EXIT; \
	curl -fsSL https://golangci-lint.run/install.sh -o "$$installer"; \
	sh "$$installer" -b "$(GOLANGCI_LINT_DIR)" "$(GOLANGCI_LINT_VERSION)"
