-- examples/sql/01-init.sql
-- Create test tables for replication demo

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    full_name VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    region VARCHAR(20) DEFAULT 'us-east-1'
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    stock_quantity INTEGER DEFAULT 0,
    category VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    region VARCHAR(20) DEFAULT 'us-east-1'
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id),
    product_id INTEGER REFERENCES products(id),
    quantity INTEGER NOT NULL,
    total_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    region VARCHAR(20) DEFAULT 'us-east-1'
);

-- Create indexes for better performance
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_region ON users(region);
CREATE INDEX idx_products_category ON products(category);
CREATE INDEX idx_products_region ON products(region);
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_region ON orders(region);

-- Insert sample data
INSERT INTO users (username, email, full_name, region) VALUES
('john_doe', 'john@example.com', 'John Doe', 'us-east-1'),
('jane_smith', 'jane@example.com', 'Jane Smith', 'us-east-1'),
('bob_wilson', 'bob@example.com', 'Bob Wilson', 'eu-west-1'),
('alice_brown', 'alice@example.com', 'Alice Brown', 'ap-south-1');

INSERT INTO products (name, description, price, stock_quantity, category, region) VALUES
('Laptop Pro', 'High-performance laptop', 1299.99, 50, 'electronics', 'us-east-1'),
('Wireless Mouse', 'Ergonomic wireless mouse', 29.99, 200, 'electronics', 'us-east-1'),
('Coffee Mug', 'Ceramic coffee mug', 12.99, 100, 'home', 'eu-west-1'),
('T-Shirt', 'Cotton t-shirt', 19.99, 150, 'clothing', 'ap-south-1');

INSERT INTO orders (user_id, product_id, quantity, total_amount, status, region) VALUES
(1, 1, 1, 1299.99, 'completed', 'us-east-1'),
(2, 2, 2, 59.98, 'pending', 'us-east-1'),
(3, 3, 3, 38.97, 'shipped', 'eu-west-1'),
(4, 4, 1, 19.99, 'completed', 'ap-south-1');

-- Create a function to update the updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers to automatically update the updated_at column
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_products_updated_at BEFORE UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_orders_updated_at BEFORE UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Enable logical replication (for PostgreSQL)
-- This would typically be done at the database level
-- ALTER SYSTEM SET wal_level = logical;
-- ALTER SYSTEM SET max_replication_slots = 10;
-- ALTER SYSTEM SET max_wal_senders = 10;