#!/bin/sh
set -eu

install -d -m 0700 -o postgres -g postgres /run/eagle
for input in admin-password test-password server.crt server.key; do
    install -m 0400 -o postgres -g postgres "/run/eagle-input/$input" "/run/eagle/$input"
done
install -m 0400 -o postgres -g postgres /opt/eagle-postgres/pg_hba.conf /run/eagle/pg_hba.conf
install -m 0555 /opt/eagle-postgres/10-test-role.sh /docker-entrypoint-initdb.d/10-test-role.sh

exec docker-entrypoint.sh postgres \
    -c ssl=on \
    -c ssl_min_protocol_version=TLSv1.2 \
    -c ssl_cert_file=/run/eagle/server.crt \
    -c ssl_key_file=/run/eagle/server.key \
    -c hba_file=/run/eagle/pg_hba.conf
