-- SQL script to create the necessary database and user for koskuy
-- Run this command to execute: sudo -u postgres psql -f setup_db.sql

-- Create the user with the specified password
CREATE USER koskuy_user WITH PASSWORD 'koskuy_password';

-- Create the database owned by the user
CREATE DATABASE koskuy_db OWNER koskuy_user;

-- Grant all privileges on the database to the user
GRANT ALL PRIVILEGES ON DATABASE koskuy_db TO koskuy_user;

-- Connect to the newly created database
\c koskuy_db

-- Grant all privileges on schema to the user
GRANT ALL ON SCHEMA public TO koskuy_user;

-- Exit the PostgreSQL prompt
\q