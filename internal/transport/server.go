package server

import (
	"context"
	"hse-project/internal/models"
	"net/http"
	"time"
)

type Service interface {
	Hello() []byte
	DatabaseTest(ctx context.Context, cmd string) (string, error)
	Register(ctx context.Context, login, password string) (string, error)
	Login(ctx context.Context, login, password string) (string, error)
	CreateOrder(ctx context.Context) (string, error)
	GetOrders(ctx context.Context) ([]models.Order, error)
}
type TokenManager interface {
	New(userID string) (string, error)
	Parse(tokenStr string) (string, error)
}

type Server struct {
	mux     *http.ServeMux
	service Service
	addr    string
	httpSrv *http.Server
	tm      TokenManager
}

func NewServer(s Service, port string, tm TokenManager) *Server {
	addr := ":" + port
	mux := http.NewServeMux()

	httpSrv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	server := &Server{
		mux:     mux,
		service: s,
		addr:    addr,
		httpSrv: httpSrv,
		tm:      tm,
	}

	server.initializeHandlers()

	return server
}

func (s *Server) initializeHandlers() {
	hello := http.HandlerFunc(s.HelloHandler)
	dbTest := http.HandlerFunc(s.DatabaseTestHandler)
	register := http.HandlerFunc(s.RegisterHandler)
	login := http.HandlerFunc(s.LoginHandler)
	createOrder := http.HandlerFunc(s.CreateOrder)
	getOrders := http.HandlerFunc(s.GetOrders)

	auth := AuthMiddleware(s.tm)

	s.mux.Handle("GET /api/v1/hello", logsMiddleware(hello))
	s.mux.Handle("POST /api/v1/dbtest", logsMiddleware(dbTest))
	s.mux.Handle("POST /api/v1/register", logsMiddleware(register))
	s.mux.Handle("POST /api/v1/login", logsMiddleware(login))
	s.mux.Handle("POST /api/v1/orders", logsMiddleware(auth(createOrder)))
	s.mux.Handle("GET /api/v1/orders", logsMiddleware(auth(getOrders)))
}

func (s *Server) Start() error {
	err := s.httpSrv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}

func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.httpSrv.Shutdown(ctx)
}
