package routers

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"
)

type gzipResponseWriter struct {
	http.ResponseWriter
	threshold   int
	statusCode  int
	wroteHeader bool
	bypass      bool
	gzipWriter  *gzip.Writer
	buf         bytes.Buffer
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	if g.wroteHeader {
		return
	}
	g.statusCode = code
	g.wroteHeader = true
}

func (g *gzipResponseWriter) Write(p []byte) (int, error) {
	if g.bypass {
		return g.ResponseWriter.Write(p)
	}
	if g.gzipWriter != nil {
		return g.gzipWriter.Write(p)
	}

	if !g.wroteHeader {
		g.statusCode = http.StatusOK
		g.wroteHeader = true
	}

	// 已由下游设置 Content-Encoding（如预压缩静态文件）或无响应体状态码则直接透传
	if g.Header().Get("Content-Encoding") != "" || g.statusCode == http.StatusNoContent || g.statusCode == http.StatusNotModified {
		g.bypass = true
		g.ResponseWriter.WriteHeader(g.statusCode)
		return g.ResponseWriter.Write(p)
	}

	if g.buf.Len()+len(p) < g.threshold {
		return g.buf.Write(p)
	}

	if err := g.startGzip(); err != nil {
		return 0, err
	}
	if g.buf.Len() > 0 {
		if _, err := g.gzipWriter.Write(g.buf.Bytes()); err != nil {
			return 0, err
		}
		g.buf.Reset()
	}
	return g.gzipWriter.Write(p)
}

func (g *gzipResponseWriter) startGzip() error {
	gz, err := gzip.NewWriterLevel(g.ResponseWriter, gzip.BestSpeed)
	if err != nil {
		return err
	}
	g.gzipWriter = gz
	g.Header().Del("Content-Length")
	g.Header().Set("Content-Encoding", "gzip")
	g.Header().Add("Vary", "Accept-Encoding")
	g.ResponseWriter.WriteHeader(g.statusCode)
	return nil
}

func (g *gzipResponseWriter) finish() {
	if g.gzipWriter != nil {
		_ = g.gzipWriter.Close()
		return
	}
	if g.bypass {
		return
	}
	if g.wroteHeader {
		g.ResponseWriter.WriteHeader(g.statusCode)
	}
	if g.buf.Len() > 0 {
		_, _ = g.ResponseWriter.Write(g.buf.Bytes())
	}
}

func GzipMiddleware(next http.Handler, threshold int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		grw := &gzipResponseWriter{
			ResponseWriter: w,
			threshold:      threshold,
			statusCode:     http.StatusOK,
		}
		defer grw.finish()
		next.ServeHTTP(grw, r)
	})
}
