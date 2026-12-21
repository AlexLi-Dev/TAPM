// Author: Lutong.li
package tapm

import (
	"context"
	"net/http"
)

type server struct {
	mux *http.ServeMux
	*http.Server
}

func NewHttpServer(addr string) *server {
	mux := http.NewServeMux()
	serve := &http.Server{Addr: addr, Handler: mux}
	httpserver := &server{mux, serve}
	globalStart = append(globalStart, httpserver)
	globalCloser = append(globalCloser, httpserver)
	return httpserver
}

func (h *server) Handle(pattern string, handler http.Handler) {
	h.mux.Handle(pattern, handler)
}

func (h *server) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	h.mux.HandleFunc(pattern, handler)
}

func (h *server) Start() {
	go func() {
		err := h.ListenAndServe()
		if err != nil {
			panic(err)
		}
	}()
}

func (h *server) Close() {
	err := h.Shutdown(context.Background())
	if err != nil {
		panic(err)
	}
}
