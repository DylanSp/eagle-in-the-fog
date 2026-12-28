package main

import (
	"net/http"

	"github.com/DylanSp/eagle-in-the-fog/internal/ghq/web"
)

func playerAssets() http.Handler {
	return web.Handler()
}
