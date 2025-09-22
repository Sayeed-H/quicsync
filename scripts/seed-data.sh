#!/bin/bash
# scripts/seed-data.sh
set -e

echo "🌱 Seeding test data across regions..."

# Function to insert test data into a specific database
seed_database() {
    local port=$1
    local region=$2
    
    echo "Seeding $region database (port $port)..."
    
    # Insert region-specific users
    docker-compose exec postgres-us-east psql -U postgres -d testdb -c "
    INSERT INTO users (username, email, full_name, region) VALUES
    ('user_${region}_1', 'user1@${region}.com', 'User One ${region}', '${region}'),
    ('user_${region}_2', 'user2@${region}.com', 'User Two ${region}', '${region}')
    ON CONFLICT (username) DO NOTHING;
    "
    
    # Insert region-specific products
    docker-compose exec postgres-us-east psql -U postgres -d testdb -c "
    INSERT INTO products (name, description, price, stock_quantity, category, region) VALUES
    ('Product ${region} A', 'Region specific product A', 99.99, 10, 'regional', '${region}'),
    ('Product ${region} B', 'Region specific product B', 149.99, 5, 'regional', '${region}')
    ON CONFLICT DO NOTHING;
    "
}

# Seed each region
seed_database 5432 "us-east-1"
seed_database 5433 "eu-west-1" 
seed_database 5434 "ap-south-1"

echo "✅ Test data seeded successfully!"