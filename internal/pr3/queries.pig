SET default_parallel 2;
customers = LOAD '/pr3/input/customers' USING PigStorage('\t') AS (customer_id:chararray, customer_name:chararray, city:chararray);
products = LOAD '/pr3/input/products' USING PigStorage('\t') AS (product_id:chararray, product_name:chararray, category:chararray, price_kopecks:long);
purchases = LOAD '/pr3/input/purchases' USING PigStorage('\t') AS (purchase_id:chararray, customer_id:chararray, product_id:chararray, quantity:long);

q1 = FILTER products BY price_kopecks >= 10000L;
STORE q1 INTO '/pr3/pig/q1' USING PigStorage('\t');

g2 = GROUP purchases BY customer_id;
q2 = FOREACH g2 GENERATE group AS customer_id, COUNT(purchases) AS purchase_count, SUM(purchases.quantity) AS units;
STORE q2 INTO '/pr3/pig/q2' USING PigStorage('\t');

customer_join = JOIN purchases BY customer_id, customers BY customer_id USING 'replicated';
q3 = FOREACH customer_join GENERATE purchases::purchase_id AS purchase_id, customers::customer_id AS customer_id,
     customers::customer_name AS customer_name, customers::city AS city, purchases::product_id AS product_id, purchases::quantity AS quantity;
STORE q3 INTO '/pr3/pig/q3' USING PigStorage('\t');

product_join = JOIN purchases BY product_id, products BY product_id USING 'replicated';
amounts4 = FOREACH product_join GENERATE products::category AS category, purchases::quantity AS quantity,
           (purchases::quantity * products::price_kopecks) AS amount;
g4 = GROUP amounts4 BY category;
q4 = FOREACH g4 GENERATE group AS category, SUM(amounts4.quantity) AS units, SUM(amounts4.amount) AS revenue_kopecks;
STORE q4 INTO '/pr3/pig/q4' USING PigStorage('\t');

city_product_join = JOIN q3 BY product_id, products BY product_id USING 'replicated';
amounts5 = FOREACH city_product_join GENERATE q3::city AS city, products::category AS category,
           q3::quantity AS quantity, (q3::quantity * products::price_kopecks) AS amount;
g5 = GROUP amounts5 BY (city, category);
q5 = FOREACH g5 GENERATE FLATTEN(group) AS (city, category), SUM(amounts5.quantity) AS units, SUM(amounts5.amount) AS revenue_kopecks;
STORE q5 INTO '/pr3/pig/q5' USING PigStorage('\t');
