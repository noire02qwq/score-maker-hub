package server

import (
	"net/http"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/service"
)

func NewHTTPServer(cfg *conf.Config, api *service.API) *khttp.Server {
	opts := []khttp.ServerOption{
		khttp.Address(cfg.Server.HTTPAddr),
		khttp.Timeout(60 * time.Second),
		khttp.Filter(corsFilter),
	}
	srv := khttp.NewServer(opts...)
	api.Register(srv)
	return srv
}

func corsFilter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
