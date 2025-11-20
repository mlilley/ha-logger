#!/bin/bash

set -e
set -x

# Requires psql and jq.
# (mac) $ brew install libpq && brew link --force libpq

CONFIG_FILE="config.json"

host=$(jq -r '.persistence.host' "$CONFIG_FILE")
port=$(jq -r '.persistence.port' "$CONFIG_FILE")
username=$(jq -r '.persistence.username' "$CONFIG_FILE")
password=$(jq -r '.persistence.password' "$CONFIG_FILE")
dbname=$(jq -r '.persistence.dbname' "$CONFIG_FILE")

sql_create_db="CREATE DATABASE $dbname;"

export PGPASSWORD="$password"
psql -U $username -p $port -h $host -c "$sql_create_db"
unset PGPASSWORD