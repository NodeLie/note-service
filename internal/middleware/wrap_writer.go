package middleware

import "net/http"

type wrapWriter struct {
	http.ResponseWriter
	code  int
	wrote bool
}

func (w *wrapWriter) Status() int {
	if w.code == 0 {
		return http.StatusOK // по умолчанию
	}
	return w.code
}

func (w *wrapWriter) WriteHeader(code int) {
	if !w.wrote { // ← защита от повторного вызова
		w.code = code
		w.ResponseWriter.WriteHeader(code)
		w.wrote = true
	}
}

func (w *wrapWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		// если Write вызывается без WriteHeader, выставляем 200 OK
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
