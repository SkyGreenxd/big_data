.PHONY: run build
ITERATIONS ?= 3
NORMALIZE ?= 1
COMPOSE = docker compose -f ../pr2/compose.yaml
STREAM = $(COMPOSE) exec -T resourcemanager mapred streaming -D mapreduce.job.reduces=2 -files /work/bin/pr4-linux
build:
	mkdir -p ../../bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ../../bin/pr4-linux ../../cmd/pr4
run: build
	docker compose -f ../pr1/docker-compose.yaml stop
	$(COMPOSE) up -d --wait --wait-timeout 180
	$(COMPOSE) cp graph.tsv namenode:/tmp/pr4-graph.tsv
	$(COMPOSE) exec -T namenode hdfs dfs -rm -r -f /pr4
	$(COMPOSE) exec -T namenode hdfs dfs -mkdir -p /pr4
	$(COMPOSE) exec -T namenode hdfs dfs -put /tmp/pr4-graph.tsv /pr4/current
	@set -e; i=0; while [ $$i -lt $(ITERATIONS) ]; do \
	  $(STREAM) -input /pr4/current -output /pr4/authority -mapper 'pr4-linux map authority' -reducer 'pr4-linux reduce authority'; \
	  $(STREAM) -input /pr4/authority -output /pr4/hub -mapper 'pr4-linux map hub' -reducer 'pr4-linux reduce hub'; \
	  $(COMPOSE) exec -T namenode hdfs dfs -rm -r /pr4/current /pr4/authority; \
	  if [ $(NORMALIZE) = 1 ]; then \
	    $(COMPOSE) exec -T resourcemanager mapred streaming -D mapreduce.job.reduces=1 -files /work/bin/pr4-linux -input /pr4/hub -output /pr4/norm -mapper 'pr4-linux map norm' -reducer 'pr4-linux reduce norm'; \
	    $(COMPOSE) exec -T namenode hdfs dfs -cat '/pr4/norm/part-*' > ../../bin/norms.tsv; \
	    $(COMPOSE) exec -T resourcemanager mapred streaming -D mapreduce.job.reduces=2 -files /work/bin/pr4-linux,/work/bin/norms.tsv -input /pr4/hub -output /pr4/current -mapper 'pr4-linux map normalize' -reducer 'pr4-linux reduce normalize'; \
	    $(COMPOSE) exec -T namenode hdfs dfs -rm -r /pr4/hub /pr4/norm; \
	  else $(COMPOSE) exec -T namenode hdfs dfs -mv /pr4/hub /pr4/current; fi; \
	  i=$$((i+1)); \
	done
	$(COMPOSE) exec -T namenode hdfs dfs -cat '/pr4/current/part-*' > result.tsv
	cat result.tsv
