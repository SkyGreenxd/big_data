.PHONY: run build inside mr
run: build
	docker compose -f ../pr2/compose.yaml stop
	docker compose run --build --rm lab
build:
	mkdir -p ../../bin
	CGO_ENABLED=0 GOOS=linux go build -o ../../bin/pr3-linux ../../cmd/pr3
inside:
	mkdir -p /data/name /data/data /tmp/pr3 result
	hdfs namenode -format -nonInteractive > /tmp/pr3/format.log 2>&1
	hdfs namenode > /tmp/pr3/namenode.log 2>&1 &
	hdfs datanode > /tmp/pr3/datanode.log 2>&1 &
	sleep 5
	hdfs dfsadmin -safemode wait
	hdfs dfs -mkdir -p /pr3/input
	hdfs dfs -put data/* /pr3/input/
	$(MAKE) mr
	cd /tmp/pr3 && schematool -dbType derby -initSchema > /work/result/metastore.log 2>&1
	cd /tmp/pr3 && hive --hiveconf DB=shop --hiveconf INPUT=/pr3/input --hiveconf OUTPUT=/pr3/hive -f /work/queries.hql > /work/result/hive.log 2>&1
	pig -x mapreduce -param INPUT=/pr3/input -param OUTPUT=/pr3/pig queries.pig > result/pig.log 2>&1
	@set -e; for engine in mr hive pig; do for q in q1 q2 q3 q4 q5; do hdfs dfs -cat "/pr3/$$engine/$$q/*" | LC_ALL=C sort > result/$$engine-$$q.tsv; done; done; for q in q1 q2 q3 q4 q5; do diff result/mr-$$q.tsv result/hive-$$q.tsv; diff result/mr-$$q.tsv result/pig-$$q.tsv; done
	@echo 'Hive, Pig, MapReduce: all five results agree'

STREAM = hadoop jar /opt/hadoop/share/hadoop/tools/lib/hadoop-streaming-*.jar -D mapreduce.job.reduces=2 -files /work/bin/pr3-linux\#pr3
mr:
	$(STREAM) -input /pr3/input/products -output /pr3/mr/q1 -mapper 'pr3 map select' -reducer 'pr3 reduce select'
	$(STREAM) -input /pr3/input/purchases -output /pr3/mr/q2 -mapper 'pr3 map stats' -reducer 'pr3 reduce stats'
	$(STREAM) -input /pr3/input/customers -input /pr3/input/purchases -output /pr3/mr/q3 -mapper 'pr3 map customers' -reducer 'pr3 reduce customers'
	$(STREAM) -input /pr3/input/products -input /pr3/input/purchases -output /pr3/mr/product-details -mapper 'pr3 map products' -reducer 'pr3 reduce products'
	$(STREAM) -input /pr3/mr/product-details -output /pr3/mr/q4 -mapper 'pr3 map category' -reducer 'pr3 reduce category'
	$(STREAM) -input /pr3/input/products -input /pr3/mr/q3 -output /pr3/mr/city-details -mapper 'pr3 map city' -reducer 'pr3 reduce city'
	$(STREAM) -input /pr3/mr/city-details -output /pr3/mr/q5 -mapper 'pr3 map city-category' -reducer 'pr3 reduce city-category'
