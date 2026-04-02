-- Categories
INSERT INTO categories (name) VALUES
('Footwear'), ('Apparel'), ('Equipment'), ('Accessories');

-- Products (Prices: 25, 50, 100, 150, 200 for easier math)
INSERT INTO products (name, price, description, category_id, stock) VALUES
('Running Shoes', 120.00, 'High-performance foam', 1, 50),
('Yoga Mat', 45.00, 'Non-slip 6mm', 3, 100),
('Cotton T-Shirt', 25.00, 'Breathable fabric', 2, 200),
('Dumbbell Set', 80.00, 'Adjustable 20kg', 3, 30),
('Gym Bag', 35.00, 'Water resistant', 4, 60),
('Tennis Racket', 150.00, 'Carbon fiber', 3, 20);

-- Customers
INSERT INTO customers (name, email, password, address) VALUES
('John Doe', 'john@gmail.com', 'pass123', '123 Maple St'),
('Jane Smith', 'jane@yahoo.com', 'pass456', '456 Oak Ave'),
('Mike Ross', 'mike@pearson.com', 'pass789', '789 Wall St'),
('Rachel Zane', 'rachel@legal.com', 'pass000', '101 Broadway');

-- Payment Methods
INSERT INTO payment_methods (name) VALUES ('Credit Card'), ('E-Wallet'), ('Bank Transfer');

-- TRANSACTION 1: John Doe buys 2 Running Shoes ($240)
SET @t1 = UUID();
SET @pm_cc = (SELECT payment_method_id FROM payment_methods WHERE name = 'Credit Card' LIMIT 1);
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) VALUES (@t1, 2, @pm_cc);
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@t1, 1, 2, 240.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) VALUES (@t1, @pm_cc, 240.00);

-- TRANSACTION 2: Jane Smith buys 1 Yoga Mat and 2 T-shirts ($45 + $50 = $95)
SET @t2 = UUID();
SET @pm_ew = (SELECT payment_method_id FROM payment_methods WHERE name = 'E-Wallet' LIMIT 1);
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) VALUES (@t2, 3, @pm_ew);
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@t2, 2, 1, 45.00), (@t2, 3, 2, 50.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) VALUES (@t2, @pm_ew, 95.00);

-- Transaction 3: Admin buys a High-end Racket
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 1, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 6, 1, 150.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 150.00 FROM payment_methods LIMIT 1;

-- Transaction 4: John buys 3 T-shirts
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 2, payment_method_id FROM payment_methods LIMIT 1 OFFSET 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 3, 3, 75.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 75.00 FROM payment_methods LIMIT 1 OFFSET 1;

-- Transaction 5: Mike Ross buys Yoga Mat & Gym Bag
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 4, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 2, 1, 45.00), (@tid, 5, 1, 35.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 80.00 FROM payment_methods LIMIT 1;

-- Transaction 6: Jane Smith buys 2 Dumbbells
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 3, payment_method_id FROM payment_methods LIMIT 1 OFFSET 2;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 4, 2, 160.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 160.00 FROM payment_methods LIMIT 1 OFFSET 2;

-- Transaction 7: Rachel Zane buys Running Shoes
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 5, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 1, 1, 120.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 120.00 FROM payment_methods LIMIT 1;

-- Transaction 8: Admin buys 10 T-shirts (Bulk)
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 1, payment_method_id FROM payment_methods LIMIT 1 OFFSET 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 3, 10, 250.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 250.00 FROM payment_methods LIMIT 1 OFFSET 1;

-- Transaction 9: John buys Tennis Racket & Shoes
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 2, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 6, 1, 150.00), (@tid, 1, 1, 120.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 270.00 FROM payment_methods LIMIT 1;

-- Transaction 10: Mike buys 4 Yoga Mats
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id)
SELECT @tid, 4, payment_method_id FROM payment_methods LIMIT 1 OFFSET 2;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 2, 4, 180.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price)
SELECT @tid, payment_method_id, 180.00 FROM payment_methods LIMIT 1 OFFSET 2;

-- Transaction 11-15: Quick Singles
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) VALUES
(UUID(), 3, (SELECT payment_method_id FROM payment_methods LIMIT 1)),
(UUID(), 5, (SELECT payment_method_id FROM payment_methods LIMIT 1)),
(UUID(), 2, (SELECT payment_method_id FROM payment_methods LIMIT 1)),
(UUID(), 4, (SELECT payment_method_id FROM payment_methods LIMIT 1)),
(UUID(), 1, (SELECT payment_method_id FROM payment_methods LIMIT 1));

-- Transaction 16-22: Assorted Items
-- Note: Manually linking these for variety in reports
SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) SELECT @tid, 3, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 5, 2, 70.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) SELECT @tid, payment_method_id, 70.00 FROM payment_methods LIMIT 1;

SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) SELECT @tid, 5, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 4, 1, 80.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) SELECT @tid, payment_method_id, 80.00 FROM payment_methods LIMIT 1;

SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) SELECT @tid, 2, payment_method_id FROM payment_methods LIMIT 1 OFFSET 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 1, 1, 120.00), (@tid, 3, 1, 25.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) SELECT @tid, payment_method_id, 145.00 FROM payment_methods LIMIT 1 OFFSET 1;

SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) SELECT @tid, 4, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 6, 2, 300.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) SELECT @tid, payment_method_id, 300.00 FROM payment_methods LIMIT 1;

SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) SELECT @tid, 1, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 2, 2, 90.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) SELECT @tid, payment_method_id, 90.00 FROM payment_methods LIMIT 1;

SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) SELECT @tid, 3, payment_method_id FROM payment_methods LIMIT 1 OFFSET 2;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 3, 5, 125.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) SELECT @tid, payment_method_id, 125.00 FROM payment_methods LIMIT 1 OFFSET 2;

SET @tid = UUID();
INSERT INTO transactions (transaction_id, customer_id, payment_method_id) SELECT @tid, 2, payment_method_id FROM payment_methods LIMIT 1;
INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (@tid, 5, 3, 105.00);
INSERT INTO payments (transaction_id, payment_method_id, total_price) SELECT @tid, payment_method_id, 105.00 FROM payment_methods LIMIT 1;