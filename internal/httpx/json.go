package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"
)

const DefaultBodyLimit int64 = 64 * 1024

// JSON handles an object request with a single allowed method. The caller
// supplies a positive byte limit, or zero for DefaultBodyLimit. reportFailure
// can emit a fixed operator event when application work fails. Response values
// must contain only the caller's explicitly authorized fields.
func JSON[Input, Output any](method string, maxBytes int64, action func(*http.Request, Input) (Output, error), reportFailure func()) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			WriteError(w, MethodNotAllowed)
			return
		}
		var input Input
		if problem := decodeJSON(w, r, maxBytes, &input); problem != 0 {
			WriteError(w, problem)
			return
		}

		output, err := action(r, input)
		var encoded []byte
		if err == nil {
			encoded, err = json.Marshal(output)
		}
		if err != nil {
			if reportFailure != nil {
				reportFailure()
			}
			WriteError(w, InternalFailure)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(encoded)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, limit int64, dst any) Problem {
	mediaTypes := r.Header.Values("Content-Type")
	if len(mediaTypes) != 1 {
		return UnsupportedMediaType
	}
	mediaType, params, err := mime.ParseMediaType(mediaTypes[0])
	charset, specified := params["charset"]
	if err != nil || mediaType != "application/json" || specified && !strings.EqualFold(charset, "utf-8") {
		return UnsupportedMediaType
	}
	if limit <= 0 {
		limit = DefaultBodyLimit
	}
	if r.ContentLength > limit {
		return RequestTooLarge
	}
	if r.Body == nil {
		return InvalidRequest
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return RequestTooLarge
	}
	if err != nil {
		return InvalidRequest
	}
	document := bytes.TrimSpace(body)
	if len(document) == 0 || document[0] != '{' || !utf8.Valid(body) {
		return InvalidRequest
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return InvalidRequest
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return InvalidRequest
	}
	return 0
}
