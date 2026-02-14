package main

import (
	"context"
	"database/sql"
	"flag"
	_ "github.com/go-sql-driver/mysql"
	"jgcxtech.com/go-web-dev/internal/middleware"
	"jgcxtech.com/go-web-dev/internal/user"
	"jgcxtech.com/go-web-dev/internal/config/serverconfig"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const defaultAddr = "localhost:8080"

var (
	httpAddr = flag.String("http", defaultAddr, "HTTP service address to listen for incoming requests on")
)

func main() {

	flag.Parse()
	ctx := context.Background()
	_, err := serverconfig.Init(ctx)
	if err != nil {
		log.Fatalln(err)
	}

	db, err := sql.Open("mysql", "root:harbork4275@tcp(192.168.3.92:3306)/testdb")
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	repo := user.NewRepository(db)
	sev := user.NewService(repo)
	handler := user.NewHandler(sev)

	mux := http.NewServeMux()
	// common middleware
	cmw := middleware.Chain(
		middleware.RequestLog(),
		middleware.RateLimit(),
		middleware.Timeout(60*time.Second),
	)
	//with auth middleware
	amw := middleware.Chain(
		middleware.RequestLog(),
		middleware.RateLimit(),
		middleware.JWTAuth(),
		middleware.Timeout(60*time.Second),
	)
	mux.Handle("POST /api/v1/register", cmw(http.HandlerFunc(handler.Register)))
	mux.Handle("GET /api/v1/user/{id}", amw(http.HandlerFunc(handler.GetProfile)))
	mux.Handle("POST /api/v1/login", cmw(http.HandlerFunc(handler.Login)))
	mux.Handle("GET /api/v1/test", http.HandlerFunc(handler.Test))

	srv := &http.Server{
		Addr:    *httpAddr,
		Handler: mux,
	}

	go func() {
		log.Println("Starting server:", *httpAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalln(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("shutdowning server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalln(err)
	}
	log.Println("The server has been safely logged out")

}
