ALTER TABLE products ADD COLUMN category_id INT NOT NULL DEFAULT 1;
ALTER TABLE products ADD CONSTRAINT fk_product_category FOREIGN KEY (category_id) REFERENCES categories(id);



