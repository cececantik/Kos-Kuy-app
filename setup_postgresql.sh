#!/bin/bash

# Script to help set up PostgreSQL for the koskuy project

echo "Setting up PostgreSQL for koskuy..."

echo ""
echo "=== OPTION 1: Using Docker (Recommended) ==="
echo "Run the following command to start PostgreSQL in a Docker container:"
echo "sudo docker run --name koskuy-postgres -e POSTGRES_USER=koskuy_user -e POSTGRES_PASSWORD=koskuy_password -e POSTGRES_DB=koskuy_db -p 5432:5432 -d postgres:13"
echo ""

echo "=== OPTION 2: Install PostgreSQL natively ==="
echo "1. Install PostgreSQL:"
echo "   sudo apt update"
echo "   sudo apt install postgresql postgresql-contrib"
echo "   sudo systemctl start postgresql"
echo "   sudo systemctl enable postgresql"
echo ""
echo "2. Set up the database and user:"
echo "   sudo -u postgres psql"
echo ""
echo "3. In the PostgreSQL prompt, run:"
echo "   CREATE USER koskuy_user WITH PASSWORD 'koskuy_password';"
echo "   CREATE DATABASE koskuy_db OWNER koskuy_user;"
echo "   GRANT ALL PRIVILEGES ON DATABASE koskuy_db TO koskuy_user;"
echo "   \q"
echo ""

echo "=== OPTION 3: Install Docker Compose Plugin ==="
echo "If you want to use the docker-compose.yml file I created, you'll need to:"
echo "sudo apt update"
echo "sudo apt install docker-compose-plugin"
echo ""

echo "=== VERIFYING THE SETUP ==="
echo "After setting up PostgreSQL using any of the above options:"
echo "1. Verify PostgreSQL is running:"
echo "   For Docker: docker ps"
echo "   For native: sudo systemctl status postgresql"
echo ""
echo "2. Test your Go application:"
echo "   cd /home/syacretary/Project/koskuy"
echo "   go run main.go"
echo ""

echo "Your application is already configured to connect to PostgreSQL using the settings in your .env file:"
echo "DB_URL=postgresql://koskuy_user:koskuy_password@localhost:5432/koskuy_db"