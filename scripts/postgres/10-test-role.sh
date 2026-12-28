#!/bin/sh
set -eu
EAGLE_PG_TEST_PASSWORD=$(cat /run/eagle/test-password)
export EAGLE_PG_TEST_PASSWORD
psql --no-psqlrc --quiet --username postgres --dbname postgres --set ON_ERROR_STOP=1 <<'SQL'
\getenv test_password EAGLE_PG_TEST_PASSWORD
CREATE ROLE eagle_test LOGIN CREATEDB NOSUPERUSER NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'test_password';
SQL
unset EAGLE_PG_TEST_PASSWORD
