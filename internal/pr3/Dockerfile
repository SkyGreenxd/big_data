FROM eclipse-temurin:8-jdk-jammy
ARG HADOOP_VERSION=2.10.2
ARG HIVE_VERSION=2.3.9
ARG PIG_VERSION=0.17.0
RUN apt-get update && apt-get install -y --no-install-recommends curl aria2 python3 procps make \
    && rm -rf /var/lib/apt/lists/*
RUN set -eu; \
    aria2c --console-log-level=warn --summary-interval=60 -x 8 -s 8 -d /tmp https://archive.apache.org/dist/hadoop/common/hadoop-${HADOOP_VERSION}/hadoop-${HADOOP_VERSION}.tar.gz -o hadoop.tgz; \
    tar -xzf /tmp/hadoop.tgz -C /opt; mv /opt/hadoop-${HADOOP_VERSION} /opt/hadoop; rm /tmp/hadoop.tgz
RUN set -eu; \
    aria2c --console-log-level=warn --summary-interval=60 -x 8 -s 8 -d /tmp https://archive.apache.org/dist/hive/hive-${HIVE_VERSION}/apache-hive-${HIVE_VERSION}-bin.tar.gz -o hive.tgz; \
    tar -xzf /tmp/hive.tgz -C /opt; mv /opt/apache-hive-${HIVE_VERSION}-bin /opt/hive; rm /tmp/hive.tgz
RUN set -eu; \
    aria2c --console-log-level=warn --summary-interval=60 -x 8 -s 8 -d /tmp https://archive.apache.org/dist/pig/pig-${PIG_VERSION}/pig-${PIG_VERSION}.tar.gz -o pig.tgz; \
    tar -xzf /tmp/pig.tgz -C /opt; mv /opt/pig-${PIG_VERSION} /opt/pig; rm /tmp/pig.tgz
ENV HADOOP_HOME=/opt/hadoop HADOOP_CONF_DIR=/opt/hadoop/etc/hadoop HIVE_HOME=/opt/hive PIG_HOME=/opt/pig
ENV PATH=/opt/hadoop/bin:/opt/hadoop/sbin:/opt/hive/bin:/opt/pig/bin:$PATH

RUN printf '%s\n' \
    '<configuration>' \
    '  <property><name>fs.defaultFS</name><value>hdfs://localhost:9000</value></property>' \
    '</configuration>' \
    > "$HADOOP_CONF_DIR/core-site.xml"

RUN printf '%s\n' \
    '<configuration>' \
    '  <property><name>dfs.replication</name><value>1</value></property>' \
    '  <property><name>dfs.webhdfs.enabled</name><value>true</value></property>' \
    '  <property><name>dfs.namenode.name.dir</name><value>file:///data/name</value></property>' \
    '  <property><name>dfs.datanode.data.dir</name><value>file:///data/data</value></property>' \
    '  <property><name>dfs.namenode.http-address</name><value>127.0.0.1:50070</value></property>' \
    '</configuration>' \
    > "$HADOOP_CONF_DIR/hdfs-site.xml"

RUN printf '%s\n' \
    '<configuration>' \
    '  <property><name>mapreduce.framework.name</name><value>local</value></property>' \
    '  <property><name>mapreduce.jobtracker.address</name><value>local</value></property>' \
    '</configuration>' \
    > "$HADOOP_CONF_DIR/mapred-site.xml"

WORKDIR /work
ENTRYPOINT ["make", "inside"]
