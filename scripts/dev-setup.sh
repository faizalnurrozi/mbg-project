#!/bin/bash

# Quick start script for development
set -e

echo "🚀 Starting MBG Inventory System Development Environment"
echo ""

# Check if .env exists
if [ ! -f .env ]; then
    echo "📝 Creating .env file from template..."
    cp .env.example .env
    echo "✅ .env file created. Please review and update if needed."
fi

# Start Docker containers
echo "🐳 Starting Docker containers..."
docker-compose up -d

# Wait for databases to be ready
echo "⏳ Waiting for databases to be ready..."
sleep 5

# Check PostgreSQL
echo "🔍 Checking PostgreSQL connection..."
until docker-compose exec -T postgres pg_isready -U mbg_user -d mbg_inventory > /dev/null 2>&1; do
    echo "   PostgreSQL is unavailable - sleeping"
    sleep 2
done
echo "✅ PostgreSQL is ready"

# Check Redis
echo "🔍 Checking Redis connection..."
until docker-compose exec -T redis redis-cli ping > /dev/null 2>&1; do
    echo "   Redis is unavailable - sleeping"
    sleep 2
done
echo "✅ Redis is ready"

echo ""
echo "✨ Development environment is ready!"
echo ""
echo "📊 Services running:"
echo "   - PostgreSQL: localhost:5432"
echo "   - MySQL: localhost:3306"
echo "   - Redis: localhost:6379"
echo "   - Redis Commander: http://localhost:8081"
echo ""
echo "🔧 Next steps:"
echo "   1. Run migrations: make migrate-up"
echo "   2. Generate proto code: make proto"
echo "   3. Start the server: make run"
echo ""
echo "To stop: docker-compose down"
