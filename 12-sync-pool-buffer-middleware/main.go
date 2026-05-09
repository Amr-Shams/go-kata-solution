package main

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
)

var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

type bodyWrapper struct {
	io.Reader
	originalBody io.ReadCloser
	buf          *bytes.Buffer
}

func (b *bodyWrapper) Close() error {
	err := b.originalBody.Close()
	if b.buf != nil {
		bufferPool.Put(b.buf)
		b.buf = nil
	}
	return err
}

func AuditBody(max_len int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// aquire pool
		buf := bufferPool.Get().(*bytes.Buffer)
		buf.Reset()

		// read from a limited io read
		limited := io.LimitReader(r.Body, max_len)

		// tee read from the limited
		tee := io.TeeReader(limited, buf)

		// read the limited TeeReader
		if _, err := io.Copy(io.Discard, tee); err != nil {
			slog.Error("audit body failed to read body", "error", err)
			bufferPool.Put(buf)
			http.Error(w, "audit body failed to read body", http.StatusInternalServerError)
			return
		}

		// rebuild the body
		r.Body = &bodyWrapper{
			Reader:       io.MultiReader(bytes.NewReader(buf.Bytes()), r.Body),
			originalBody: r.Body,
			buf:          buf,
		}

		// audit
		slog.Info("audit body",
			"size", buf.Len(),
			"body", buf.String(),
		)

		// serve next handler
		next.ServeHTTP(w, r)
	})
}

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Printf("Handler received: %s\n", string(body))
	})

	auditHandler := AuditBody(100, handler)

	// Mock request
	req, _ := http.NewRequest("POST", "/", bytes.NewReader([]byte("hello world")))
	auditHandler.ServeHTTP(nil, req)
}
