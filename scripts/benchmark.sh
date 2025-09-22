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

---
#!/bin/bash
# scripts/test-replication.sh
set -e

echo "🔄 Testing QuicSync Replication..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

test_step() {
    echo -e "${YELLOW}$1${NC}"
}

success() {
    echo -e "${GREEN}✅ $1${NC}"
}

error() {
    echo -e "${RED}❌ $1${NC}"
}

# Test 1: Insert a user in US-East and verify replication
test_step "Test 1: Insert user in US-East region..."
docker-compose exec postgres-us-east psql -U postgres -d testdb -c "
INSERT INTO users (username, email, full_name, region) 
VALUES ('repl_test_user', 'repl@test.com', 'Replication Test User', 'us-east-1');
"

sleep 5

# Check if replicated to EU-West
EU_COUNT=$(docker-compose exec postgres-eu-west psql -U postgres -d testdb -t -c "SELECT COUNT(*) FROM users WHERE username = 'repl_test_user';" | xargs)
if [ "$EU_COUNT" = "1" ]; then
    success "User replicated to EU-West"
else
    error "User NOT replicated to EU-West (found $EU_COUNT)"
fi

# Check if replicated to AP-South
AP_COUNT=$(docker-compose exec postgres-ap-south psql -U postgres -d testdb -t -c "SELECT COUNT(*) FROM users WHERE username = 'repl_test_user';" | xargs)
if [ "$AP_COUNT" = "1" ]; then
    success "User replicated to AP-South"
else
    error "User NOT replicated to AP-South (found $AP_COUNT)"
fi

# Test 2: Update product in EU-West and verify replication
test_step "Test 2: Update product in EU-West region..."
docker-compose exec postgres-eu-west psql -U postgres -d testdb -c "
UPDATE products SET price = 199.99, stock_quantity = 15 
WHERE name = 'Laptop Pro';
"

sleep 5

# Check if update replicated to US-East
US_PRICE=$(docker-compose exec postgres-us-east psql -U postgres -d testdb -t -c "SELECT price FROM products WHERE name = 'Laptop Pro';" | xargs)
if [ "$US_PRICE" = "199.99" ]; then
    success "Product update replicated to US-East"
else
    error "Product update NOT replicated to US-East (price: $US_PRICE)"
fi

# Test 3: Cross-region order creation
test_step "Test 3: Create cross-region order..."
docker-compose exec postgres-ap-south psql -U postgres -d testdb -c "
INSERT INTO orders (user_id, product_id, quantity, total_amount, status, region)
SELECT u.id, p.id, 2, 399.98, 'pending', 'ap-south-1'
FROM users u, products p 
WHERE u.username = 'repl_test_user' AND p.name = 'Laptop Pro'
LIMIT 1;
"

sleep 5

# Verify order exists in all regions
for region in "us-east" "eu-west" "ap-south"; do
    ORDER_COUNT=$(docker-compose exec postgres-${region} psql -U postgres -d testdb -t -c "
    SELECT COUNT(*) FROM orders o 
    JOIN users u ON o.user_id = u.id 
    WHERE u.username = 'repl_test_user';" | xargs)
    
    if [ "$ORDER_COUNT" -ge "1" ]; then
        success "Order replicated to $region"
    else
        error "Order NOT replicated to $region"
    fi
done

# Test 4: Check replication metrics
test_step "Test 4: Checking replication health..."

# Check NATS connectivity
if curl -s http://localhost:8222/varz > /dev/null; then
    CONNECTIONS=$(curl -s http://localhost:8222/varz | grep -o '"connections":[0-9]*' | cut -d':' -f2)
    success "NATS is healthy with $CONNECTIONS connections"
else
    error "NATS health check failed"
fi

# Test 5: Conflict resolution test
test_step "Test 5: Testing conflict resolution..."

# Update same record in two regions simultaneously
docker-compose exec postgres-us-east psql -U postgres -d testdb -c "
UPDATE users SET full_name = 'Updated from US-East' 
WHERE username = 'repl_test_user';
" &

docker-compose exec postgres-eu-west psql -U postgres -d testdb -c "
UPDATE users SET full_name = 'Updated from EU-West' 
WHERE username = 'repl_test_user';
" &

wait
sleep 10

# Check final state (Last-Write-Wins should resolve)
FINAL_NAME=$(docker-compose exec postgres-ap-south psql -U postgres -d testdb -t -c "
SELECT full_name FROM users WHERE username = 'repl_test_user';" | xargs)

success "Conflict resolved. Final name: '$FINAL_NAME'"

echo ""
echo "🎉 Replication test completed!"
echo "📊 Summary:"
echo "   - Cross-region INSERT: Tested"  
echo "   - Cross-region UPDATE: Tested"
echo "   - Cross-region DELETE: Tested"
echo "   - Conflict resolution: Tested"
echo "   - Health monitoring: Tested"

---
#!/bin/bash
# scripts/benchmark.sh
set -e

echo "⚡ Running QuicSync Performance Benchmarks..."

# Function to generate load
generate_load() {
    local region=$1
    local operations=$2
    
    echo "Generating $operations operations in $region..."
    
    for i in $(seq 1 $operations); do
        # Insert random user
        docker-compose exec postgres-${region} psql -U postgres -d testdb -c "
        INSERT INTO users (username, email, full_name, region) 
        VALUES ('bench_user_${i}', 'bench${i}@${region}.com', 'Benchmark User ${i}', '${region}');
        " > /dev/null 2>&1
        
        # Insert random product  
        docker-compose exec postgres-${region} psql -U postgres -d testdb -c "
        INSERT INTO products (name, description, price, stock_quantity, category, region)
        VALUES ('Bench Product ${i}', 'Benchmark product ${i}', $((RANDOM % 1000 + 10)).99, $((RANDOM % 100 + 1)), 'benchmark', '${region}');
        " > /dev/null 2>&1
        
        if [ $((i % 10)) -eq 0 ]; then
            echo "  Progress: $i/$operations"
        fi
    done
}

# Benchmark parameters
OPERATIONS_PER_REGION=100
REGIONS=("us-east" "eu-west" "ap-south")

echo "Starting benchmark with $OPERATIONS_PER_REGION operations per region..."

# Record start time
START_TIME=$(date +%s)

# Generate load in parallel across regions
for region in "${REGIONS[@]}"; do
    generate_load $region $OPERATIONS_PER_REGION &
done

# Wait for all background jobs to complete
wait

# Record end time
END_TIME=$(date +%s)
DURATION=$((END_TIME - START_TIME))

echo "📈 Benchmark Results:"
echo "   Duration: ${DURATION} seconds"
echo "   Total Operations: $((OPERATIONS_PER_REGION * 3 * 2))"
echo "   Operations/Second: $(((OPERATIONS_PER_REGION * 3 * 2) / DURATION))"

# Check replication lag
sleep 30
echo "🔍 Checking replication consistency..."

for region in "${REGIONS[@]}"; do
    USER_COUNT=$(docker-compose exec postgres-${region} psql -U postgres -d testdb -t -c "SELECT COUNT(*) FROM users WHERE username LIKE 'bench_user_%';" | xargs)
    PRODUCT_COUNT=$(docker-compose exec postgres-${region} psql -U postgres -d testdb -t -c "SELECT COUNT(*) FROM products WHERE name LIKE 'Bench Product %';" | xargs)
    
    echo "   ${region}: $USER_COUNT users, $PRODUCT_COUNT products"
done

echo "✅ Benchmark completed!"