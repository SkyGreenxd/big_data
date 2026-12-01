.PHONY: run build
ITERATIONS ?= 3
COMPOSE = docker compose -f ../pr2/compose.yaml
HDFS = $(COMPOSE) exec -T namenode hdfs dfs
STREAM = $(COMPOSE) exec -T resourcemanager mapred streaming
build:
	mkdir -p ../../bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ../../bin/pr4-linux ../../cmd/pr4
run: build
	docker compose -f ../pr1/docker-compose.yaml stop
	$(COMPOSE) up -d --wait --wait-timeout 180
	$(HDFS) -rm -r -f /pr4
	$(COMPOSE) exec -T resourcemanager /work/bin/pr4-linux upload < graph.tsv
	@set -e; i=0; while [ $$i -lt $(ITERATIONS) ]; do \
	  $(STREAM) -files /work/bin/pr4-linux -input /pr4/current -output /pr4/authority -mapper 'pr4-linux map authority' -reducer 'pr4-linux reduce authority'; \
	  $(STREAM) -D mapreduce.job.reduces=1 -files /work/bin/pr4-linux -input /pr4/authority -output /pr4/authority-norm -mapper 'pr4-linux map norm-authority' -reducer 'pr4-linux reduce norm-authority'; \
	  $(STREAM) -files /work/bin/pr4-linux -input /pr4/authority -output /pr4/hub -mapper 'pr4-linux map hub' -reducer 'pr4-linux reduce hub'; \
	  $(HDFS) -rm -r /pr4/current /pr4/authority /pr4/authority-norm; \
	  $(STREAM) -D mapreduce.job.reduces=1 -files /work/bin/pr4-linux -input /pr4/hub -output /pr4/current -mapper 'pr4-linux map normalize-hub' -reducer 'pr4-linux reduce normalize-hub'; \
	  $(HDFS) -rm -r /pr4/hub; \
	  i=$$((i+1)); \
	done
	$(HDFS) -cat '/pr4/current/part-*' > result.tsv
	LC_ALL=C awk -F '\t' '{ printf "%s\t%.3f\t%.3f\t%s\n", $$1, $$2, $$3, $$4 }' result.tsv > result.tsv.tmp && mv result.tsv.tmp result.tsv
	cat result.tsv
