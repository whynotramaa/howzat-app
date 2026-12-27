package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"
)

const worthSqueezing = 1024

var squeezers = sync.Pool{New: func() any {
	z, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	return z
}}

type squeezed struct {
	http.ResponseWriter
	status int
	begun  bool
	zipped *gzip.Writer
}

func Squeeze(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		s := &squeezed{ResponseWriter: w}
		defer s.finish()
		next.ServeHTTP(s, r)
	})
}

func (s *squeezed) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *squeezed) WriteHeader(status int) {
	if s.begun || s.status != 0 {
		return
	}
	s.status = status
	if s.Header().Get("Content-Type") != "application/json" {
		s.begin(0)
	}
}

func (s *squeezed) begin(size int) {
	s.begun = true
	h := s.Header()
	if h.Get("Content-Type") == "application/json" && h.Get("Content-Encoding") == "" {
		h.Add("Vary", "Accept-Encoding")
		if size >= worthSqueezing {
			h.Set("Content-Encoding", "gzip")
			h.Del("Content-Length")
			s.zipped = squeezers.Get().(*gzip.Writer)
			s.zipped.Reset(s.ResponseWriter)
		}
	}
	if s.status != 0 {
		s.ResponseWriter.WriteHeader(s.status)
	}
}

func (s *squeezed) Write(b []byte) (int, error) {
	if !s.begun {
		s.begin(len(b))
	}
	if s.zipped != nil {
		return s.zipped.Write(b)
	}
	return s.ResponseWriter.Write(b)
}

func (s *squeezed) finish() {
	if !s.begun && s.status != 0 {
		s.begin(0)
	}
	if s.zipped != nil {
		_ = s.zipped.Close()
		squeezers.Put(s.zipped)
	}
}
