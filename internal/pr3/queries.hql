SET hive.execution.engine=mr;
SET hive.exec.mode.local.auto=false;
SET hive.auto.convert.join=false;
SET mapreduce.job.reduces=2;
CREATE DATABASE ${hiveconf:DB};
USE ${hiveconf:DB};
CREATE EXTERNAL TABLE customers (customer_id STRING, customer_name STRING, city STRING)
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t' STORED AS TEXTFILE
LOCATION '${hiveconf:INPUT}/customers';
CREATE EXTERNAL TABLE products (product_id STRING, product_name STRING, category STRING, price_kopecks BIGINT)
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t' STORED AS TEXTFILE
LOCATION '${hiveconf:INPUT}/products';
CREATE EXTERNAL TABLE purchases (purchase_id STRING, customer_id STRING, product_id STRING, quantity BIGINT)
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t' STORED AS TEXTFILE
LOCATION '${hiveconf:INPUT}/purchases';

INSERT OVERWRITE DIRECTORY '${hiveconf:OUTPUT}/q1'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT product_id, product_name, category, price_kopecks FROM products WHERE price_kopecks >= 10000;

INSERT OVERWRITE DIRECTORY '${hiveconf:OUTPUT}/q2'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT customer_id, COUNT(*), SUM(quantity) FROM purchases GROUP BY customer_id;

INSERT OVERWRITE DIRECTORY '${hiveconf:OUTPUT}/q3'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT s.purchase_id, c.customer_id, c.customer_name, c.city, s.product_id, s.quantity
FROM customers c JOIN purchases s ON c.customer_id = s.customer_id;

INSERT OVERWRITE DIRECTORY '${hiveconf:OUTPUT}/q4'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT p.category, SUM(s.quantity), SUM(s.quantity * p.price_kopecks)
FROM products p JOIN purchases s ON p.product_id = s.product_id GROUP BY p.category;

INSERT OVERWRITE DIRECTORY '${hiveconf:OUTPUT}/q5'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT c.city, p.category, SUM(s.quantity), SUM(s.quantity * p.price_kopecks)
FROM purchases s JOIN customers c ON s.customer_id = c.customer_id
JOIN products p ON s.product_id = p.product_id GROUP BY c.city, p.category;
DROP DATABASE ${hiveconf:DB} CASCADE;
