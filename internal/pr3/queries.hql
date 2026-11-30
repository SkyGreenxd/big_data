SET hive.auto.convert.join=false;
SET hive.ignore.mapjoin.hint=false;
SET hive.cbo.enable=false;
CREATE DATABASE shop;
USE shop;

CREATE EXTERNAL TABLE customers (
    customer_id STRING,
    customer_name STRING,
    city STRING
)
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t' STORED AS TEXTFILE
LOCATION '/pr3/input/customers';

CREATE EXTERNAL TABLE products (
    product_id STRING,
    product_name STRING,
    category STRING,
    price_kopecks BIGINT
)
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t' STORED AS TEXTFILE
LOCATION '/pr3/input/products';

CREATE EXTERNAL TABLE purchases (
    purchase_id STRING,
    customer_id STRING,
    product_id STRING,
    quantity BIGINT
)
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t' STORED AS TEXTFILE
LOCATION '/pr3/input/purchases';

INSERT OVERWRITE DIRECTORY '/pr3/hive/q1'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT product_id, product_name, category, price_kopecks FROM products WHERE price_kopecks >= 10000;

INSERT OVERWRITE DIRECTORY '/pr3/hive/q2'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT customer_id, COUNT(*), SUM(quantity) FROM purchases GROUP BY customer_id;

INSERT OVERWRITE DIRECTORY '/pr3/hive/q3'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT /*+ MAPJOIN(c) */ s.purchase_id, c.customer_id, c.customer_name, c.city, s.product_id, s.quantity
FROM customers c JOIN purchases s ON c.customer_id = s.customer_id;

INSERT OVERWRITE DIRECTORY '/pr3/hive/q4'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT /*+ MAPJOIN(p) */ p.category, SUM(s.quantity), SUM(s.quantity * p.price_kopecks)
FROM products p JOIN purchases s ON p.product_id = s.product_id GROUP BY p.category;

CREATE EXTERNAL TABLE purchases_with_customers (
    purchase_id STRING,
    customer_id STRING,
    customer_name STRING,
    city STRING,
    product_id STRING,
    quantity BIGINT
)
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t' STORED AS TEXTFILE
LOCATION '/pr3/hive/q3';

INSERT OVERWRITE DIRECTORY '/pr3/hive/q5'
ROW FORMAT DELIMITED FIELDS TERMINATED BY '\t'
SELECT /*+ MAPJOIN(p) */ s.city, p.category, SUM(s.quantity), SUM(s.quantity * p.price_kopecks)
FROM purchases_with_customers s JOIN products p ON s.product_id = p.product_id
GROUP BY s.city, p.category;
DROP DATABASE shop CASCADE;
