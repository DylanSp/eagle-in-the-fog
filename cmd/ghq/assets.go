package main

import "net/http"

func playerAssets() http.Handler {
	return http.NotFoundHandler()
}
