package httpx

import (
	"net/http"

	"github.com/DylanSp/eagle-in-the-fog/internal/version"
)

// GameplayVersionHeader belongs to the private gameplay transport.
const GameplayVersionHeader = "Eagle-Gameplay-Version"

// RequireGameplayVersion guards private gameplay application logic.
func RequireGameplayVersion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		versions := r.Header.Values(GameplayVersionHeader)
		if len(versions) != 1 || version.CheckGameplay(versions[0]) != nil {
			WriteError(w, IncompatibleProtocol)
			return
		}
		next.ServeHTTP(w, r)
	})
}
