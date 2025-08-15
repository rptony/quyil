-- Run this script as a PostgreSQL superuser to set up the database
-- psql -U postgres -f scripts/setup-db.sql

-- Connect to the quyildb database
\c quyildb;

-- Create the pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Create the UUID extension (needed for migrations)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Grant privileges to the quyil user
GRANT ALL ON SCHEMA public TO quyil;
GRANT CREATE ON SCHEMA public TO quyil;