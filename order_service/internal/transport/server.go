package transport

import (
	"context"
	"fmt"
	"net/http"
	"testask/pkg/logger"
	"time"
)

type ServiceInterface interface {
	GetOrder(string) ([]byte, error)
	CreateOrder([]byte) error
}

type Server struct {
	Ctx context.Context
	Srv *http.Server
	Brk *Broker
}

type ServerConfig struct {
	Port string `env:"SERVER_PORT"`
	KafkaConfig
}

func New(cfg *ServerConfig, service ServiceInterface, ctx context.Context) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/order/", func(w http.ResponseWriter, r *http.Request) {
		GetOrderHandler(w, r, service, ctx)
	})

	brk := NewBroker(cfg, ctx, service)

	srv := http.Server{Addr: fmt.Sprintf(":%s", cfg.Port), Handler: mux}
	server := Server{ctx, &srv, brk}
	return &server
}

func (s *Server) Start() {
	lg := logger.LoggerFromCtx(s.Ctx).Lg

	lg.Info("starting reading from broker...")
	go s.Brk.Read()

	lg.Info(fmt.Sprintf("starting http server on %s...", s.Srv.Addr))
	err := s.Srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		panic(err)
	}
}

func (s *Server) Stop() {
	lg := logger.LoggerFromCtx(s.Ctx).Lg
	ctxToSend, _ := context.WithTimeout(context.Background(), time.Minute)
	err := s.Srv.Shutdown(ctxToSend)
	if err != nil {
		lg.Error("http server badly stopped")
	} else {
		lg.Info("http server stopped gracefully")
	}

	s.Brk.Stop()
}
