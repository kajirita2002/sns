package accesslog

import "net/http"

// WrapResponseWriter has status code and size with http.ResponseWriter.
type WrapResponseWriter struct {
	http.ResponseWriter
	code int
	size int
}

// NewWrapResponseWriter returns new WrapResponseWriter.
func NewWrapResponseWriter(w http.ResponseWriter) *WrapResponseWriter {
	return &WrapResponseWriter{
		ResponseWriter: w,
		code:           http.StatusOK,
	}
}

// StatusCode returns status code.s
func (w *WrapResponseWriter) StatusCode() int {
	return w.code
}

// Size returns body size.
func (w *WrapResponseWriter) Size() int {
	return w.size
}

// WriteHeader for http.ResponseWriter interface.
func (w *WrapResponseWriter) WriteHeader(code int) {
	w.ResponseWriter.WriteHeader(code)
	w.code = code
}

// Write for http.ResponseWriter interface.
func (w *WrapResponseWriter) Write(body []byte) (int, error) {
	n, err := w.ResponseWriter.Write(body)
	if err == nil {
		w.size += n
	}
	return n, err
}
