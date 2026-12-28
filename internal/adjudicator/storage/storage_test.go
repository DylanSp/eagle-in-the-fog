package storage

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestConnectionSettings(t *testing.T) {
	t.Setenv("PGSERVICE", "")
	t.Setenv("PGHOST", "unrelated.example")
	t.Setenv("PGPORT", "1")
	t.Setenv("PGUSER", "unrelated_user")
	t.Setenv("PGDATABASE", "unrelated_db")
	t.Setenv("PGPASSWORD", "unrelated_password")
	t.Setenv("PGSSLMODE", "disable")
	t.Setenv("PGSSLCERT", "/nonexistent-certificate")
	t.Setenv("PGSSLCERTMODE", "require")
	t.Setenv("PGOPTIONS", "-c search_path=unrelated")
	settings := Settings{Host: "database.example", Port: 5432, User: "operator", Database: "test", Password: "sentinelPassword"}
	cfg, err := poolConfig(settings)
	if err != nil {
		t.Fatal(err)
	}
	conn := cfg.ConnConfig
	if conn.Host != settings.Host || conn.Port != settings.Port || conn.User != settings.User ||
		conn.Database != settings.Database || conn.Password != settings.Password {
		t.Fatal("implicit environment selected connection settings")
	}
	if conn.TLSConfig == nil || conn.TLSConfig.InsecureSkipVerify || conn.TLSConfig.ServerName != settings.Host ||
		conn.TLSConfig.MinVersion != tls.VersionTLS12 || len(conn.Fallbacks) != 0 || conn.SSLCertMode != "disable" {
		t.Fatal("PostgreSQL must verify the configured host over TLS without plaintext fallback")
	}
	if len(conn.RuntimeParams) != 1 || conn.RuntimeParams["search_path"] != "public" {
		t.Fatal("implicit environment set server parameters")
	}
	assertSafe(t, settings, "sentinelPassword")
	t.Setenv("PGSERVICE", "sentinelService")
	_, err = Open(t.Context(), settings)
	if err == nil {
		t.Fatal("expected inherited service settings to be rejected")
	}
	assertSafe(t, err, "sentinelService")
}

func TestInvalidConnectionSettingsAreRedacted(t *testing.T) {
	for _, host := range []string{"", "/sentinel/socket", "one.example,two.example", "@sentinel", "host:5432", "host%2fsentinel"} {
		settings := Settings{Host: host, Port: 5432, User: "operator", Database: "test", Password: "sentinelPassword"}
		_, err := Open(t.Context(), settings)
		if err == nil {
			t.Fatal("accepted a missing or unsafe host")
		}
		assertSafe(t, err, "sentinel")
	}
}

func TestSafeErrorPreservesClassification(t *testing.T) {
	cause := fmt.Errorf("sentinelPassword: %w", context.Canceled)
	err := safeError("postgresql: connect", cause)
	if !errors.Is(err, context.Canceled) || errors.Unwrap(err) != nil {
		t.Fatal("expected context classification without exposing the cause")
	}
	assertSafe(t, err, "sentinelPassword")
}

func assertSafe(t *testing.T, value any, secret string) {
	t.Helper()
	if strings.Contains(fmt.Sprintf("%v %+v %#v %q", value, value, value, value), secret) {
		t.Fatal("value disclosed a secret")
	}
}
