package http

import (
	"Demo1/base/cache_handler/cache"
	"net/http"
	"strings"
)

type Server struct {
	cache.Cache
}

type cacheHandler struct {
	*Server
}

func (h *cacheHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := strings.Split(r.URL.EscapedPath(), "/")[2]
	if len(key) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

}

func (s *Server) Listen() {
}

func New(c cache.Cache) *Server {
	return &Server{c}
}
