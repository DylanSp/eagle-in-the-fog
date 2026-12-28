package storage

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Settings identifies one PostgreSQL database. Roots can be nil to use system
// roots. Supply credentials from trusted adjudicator configuration.
type Settings struct {
	Host     string
	Port     uint16
	Database string
	User     string
	Password string
	Roots    *x509.CertPool
}

type Store struct {
	pool *pgxpool.Pool
}

var ErrCommit = errors.New("postgresql: commit failed")

// Open verifies connectivity. Close the returned store when work has stopped.
func Open(ctx context.Context, settings Settings) (*Store, error) {
	config, err := poolConfig(settings)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, safeError("postgresql: initialize pool", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, safeError("postgresql: connect", err)
	}
	return &Store{pool: pool}, nil
}

func poolConfig(s Settings) (*pgxpool.Config, error) {
	if !validHost(s.Host) || s.Port == 0 || s.User == "" || s.Database == "" || s.Password == "" ||
		strings.ContainsRune(s.User+s.Database+s.Password, 0) {
		return nil, errors.New("postgresql: invalid connection settings")
	}
	// pgxpool requires a parsed configuration. Initialize it from a fixed
	// template without caller values. Disable inherited service file lookup.
	if os.Getenv("PGSERVICE") != "" {
		return nil, errors.New("postgresql: PGSERVICE is unsupported with explicit settings")
	}
	config, err := pgxpool.ParseConfig("host=127.0.0.1 port=5432 user=placeholder dbname=placeholder password=placeholder sslmode=disable sslcertmode=disable sslnegotiation=postgres target_session_attrs=any min_protocol_version=3.0 max_protocol_version=3.0 channel_binding=prefer require_auth=password,md5,scram-sha-256,none pool_max_conns=4 connect_timeout=5")
	if err != nil {
		return nil, errors.New("postgresql: initialize connection settings")
	}
	conn := config.ConnConfig
	conn.Host, conn.Port = s.Host, s.Port
	conn.Database, conn.User, conn.Password = s.Database, s.User, s.Password
	conn.RuntimeParams = map[string]string{"search_path": "public"}
	conn.Fallbacks = nil
	roots := s.Roots
	if roots != nil {
		roots = roots.Clone()
	}
	conn.TLSConfig = &tls.Config{ServerName: s.Host, RootCAs: roots, MinVersion: tls.VersionTLS12}
	return config, nil
}

func validHost(host string) bool {
	if address, err := netip.ParseAddr(host); err == nil {
		return address.Zone() == ""
	}
	if len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

func (s *Store) Close() {
	s.pool.Close()
}

// OpenDedicated opens a physical session outside the pool. The caller owns it
// and must close it, including when session-scoped work fails.
func (s *Store) OpenDedicated(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.ConnectConfig(ctx, s.pool.Config().ConnConfig)
	if err != nil {
		return nil, safeError("postgresql: open dedicated session", err)
	}
	return conn, nil
}

// WithTx runs work once. The callback must use only the supplied transaction
// for storage work and must leave commit and rollback to WithTx.
func (s *Store) WithTx(ctx context.Context, work func(pgx.Tx) error) error {
	return s.withTx(ctx, pgx.TxOptions{}, func(tx pgx.Tx) error {
		return safeError("postgresql: transaction callback failed", work(tx))
	})
}

func (s *Store) withTx(ctx context.Context, options pgx.TxOptions, work func(pgx.Tx) error) (err error) {
	tx, err := s.pool.BeginTx(ctx, options)
	if err != nil {
		return safeError("postgresql: begin transaction", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if rollback := tx.Rollback(cleanup); rollback != nil && !errors.Is(rollback, pgx.ErrTxClosed) {
			err = errors.Join(err, errors.New("postgresql: rollback failed"))
		}
	}()
	if err := work(tx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(ErrCommit, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return errors.Join(ErrCommit, safeError("postgresql: transaction did not commit", err))
	}
	return nil
}

type operationError struct {
	message string
	cause   error
}

func (e operationError) Error() string { return e.message }
func (e operationError) Is(target error) bool {
	return errors.Is(e.cause, target)
}

// Format also keeps Go-syntax formatting from exposing an underlying error.
func (e operationError) Format(out fmt.State, verb rune) {
	if verb == 'q' {
		fmt.Fprintf(out, "%q", e.message)
		return
	}
	fmt.Fprint(out, e.message)
}

func safeError(message string, cause error) error {
	if cause == nil {
		return nil
	}
	return operationError{message: message, cause: cause}
}

func (s Settings) String() string   { return "postgresql settings [redacted]" }
func (s Settings) GoString() string { return s.String() }
