#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
secrets=.secrets/dev-postgres

check_secrets() {
    for file in admin-password test-password ca.pem server.crt server.key; do
        if [ ! -s "$secrets/$file" ]; then
            printf 'Missing %s. Run scripts/dev-postgres.sh prepare on a fresh checkout.\n' "$secrets/$file" >&2
            exit 1
        fi
    done
}

prepare() {
    umask 077
    mkdir -p .secrets
    if [ -d "$secrets" ]; then
        check_secrets
        return
    fi

    lock="$secrets.lock"
    if ! mkdir "$lock"; then
        printf 'Cannot acquire the PostgreSQL preparation lock.\n' >&2
        exit 1
    fi
    trap 'rmdir "$lock"' EXIT
    if [ -d "$secrets" ]; then
        check_secrets
        return
    fi
    staging=$(mktemp -d .secrets/dev-postgres.XXXXXX)
    trap 'rm -rf "$staging"; rmdir "$lock"' EXIT

    openssl rand -hex 32 > "$staging/admin-password"
    openssl rand -hex 32 > "$staging/test-password"
    openssl req -x509 -newkey rsa:3072 -sha256 -nodes -days 365 \
        -subj '/CN=Eagle local PostgreSQL test CA' \
        -addext 'basicConstraints=critical,CA:TRUE,pathlen:0' \
        -addext 'keyUsage=critical,keyCertSign,cRLSign' \
        -keyout "$staging/ca.key" -out "$staging/ca.pem"
    openssl req -new -newkey rsa:2048 -sha256 -nodes -subj '/CN=127.0.0.1' \
        -keyout "$staging/server.key" -out "$staging/server.csr"
    cat > "$staging/server.ext" <<'CERT'
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature,keyEncipherment
extendedKeyUsage=serverAuth
subjectAltName=IP:127.0.0.1
CERT
    openssl x509 -req -sha256 -days 365 -in "$staging/server.csr" \
        -CA "$staging/ca.pem" -CAkey "$staging/ca.key" -CAserial "$staging/ca.srl" \
        -CAcreateserial -extfile "$staging/server.ext" -out "$staging/server.crt"
    openssl verify -verify_ip 127.0.0.1 -CAfile "$staging/ca.pem" "$staging/server.crt"
    rm "$staging/ca.key" "$staging/ca.srl" "$staging/server.csr" "$staging/server.ext"
    mv "$staging" "$secrets"
}

case "${1:-}" in
    prepare)
        prepare
        ;;
    test)
        shift
        check_secrets
        port="${EAGLE_DEV_POSTGRES_PORT:-55432}"
        password=$(cat "$secrets/test-password")
        # Go runs the tests from internal/adjudicator/storage.
        export EAGLE_TEST_POSTGRES_DSN="postgresql://eagle_test:$password@127.0.0.1:$port/postgres?sslmode=verify-full&sslrootcert=../../../$secrets/ca.pem"
        exec go test -tags=integration -count=1 "$@" ./internal/adjudicator/storage/...
        ;;
    *)
        printf 'Usage: %s prepare | test [go test flags]\n' "$0" >&2
        exit 2
        ;;
esac
