#!/bin/bash
set -e

echo "Creating databases..."

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE inventory_db;
    CREATE DATABASE order_db;
EOSQL

echo "Databases inventory_db and order_db created successfully!"
