#!/bin/bash

# Script to test if the database credentials in .env are working
# Use this after setting up the database with correct user and password

echo "Testing database connection..."

# Check if all required Go modules are available
go mod tidy

# Run the database test
./test_db

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ Database connection successful!"
    echo "Your application should now be able to connect to PostgreSQL."
    echo ""
    echo "To start your application, run:"
    echo "go run main.go"
else
    echo ""
    echo "❌ Database connection failed!"
    echo ""
    echo "Make sure you have:"
    echo "1. Created the database and user in PostgreSQL"
    echo "2. Used the correct credentials in .env file"
    echo "3. PostgreSQL server running on localhost:5432"
    echo ""
    echo "Current configuration in .env:"
    grep DB_URL .env
fi