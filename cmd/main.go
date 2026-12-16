package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"

	"github.com/DTrinadcat/crm-workers/handler"
	"github.com/DTrinadcat/crm-workers/migrations"
	"github.com/DTrinadcat/crm-workers/store"
)

func main() {

	// В контекст прилетает сигнал об остановке сервера
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{}

	if err := godotenv.Load(".env.local"); err != nil {
		fmt.Println("Wrong .env.local load")
	}

	DBName, DBUsername, DBPassword, DBPort, DBHost, APPPort := os.Getenv("DB"), os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_PORT"), os.Getenv("DB_HOST"), os.Getenv("APP_PORT")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", DBUsername, DBPassword, DBHost, DBPort, DBName)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatal("No connection with PostgreSQL:", err)
	}

	if err := migrations.Run(db); err != nil {
		log.Fatal("Migration Error:", err)
	}

	log.Println("BD Ready")

	psqlDB := store.NewPSQLStore(db)

	mux := handler.NewRouter(psqlDB)

	srv.Addr = ":" + APPPort
	srv.Handler = mux
	srv.ReadTimeout = 13 * time.Second
	srv.WriteTimeout = 13 * time.Second

	errCh := make(chan error, 1)

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		log.Println("Server error:", err)
	case <-ctx.Done():
		// Ловим остановку
		log.Println("Shutting down...")

		// Ждем ещё пять секунд (не понимаю зачем)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// Только потом обрываем подключение
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Println("Shutdown error:", err)
		}
	}

}
