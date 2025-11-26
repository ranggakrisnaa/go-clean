-- Create replication user for replicas
CREATE USER replicator WITH REPLICATION ENCRYPTED PASSWORD 'replicator_password';
GRANT CONNECT ON DATABASE golang_clean_architecture TO replicator;

-- Create extension if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
