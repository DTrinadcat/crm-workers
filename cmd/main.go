package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"

	"github.com/DTrinadcat/crm-workers/handler"
	"github.com/DTrinadcat/crm-workers/migrations"
	"github.com/DTrinadcat/crm-workers/store"
)

func main() {

	if err := godotenv.Load(".env.local"); err != nil {
		fmt.Println("Wrong .env.local load")
	}

	DBName, DBUsername, DBPassword := os.Getenv("DB"), os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD")

	dsn := fmt.Sprintf("postgres://%s:%s@localhost:5432/%s?sslmode=disable", DBUsername, DBPassword, DBName)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("No connection with PostgreSQL:", err)
	}

	if err := migrations.Run(db); err != nil {
		log.Fatal("Migration Error:", err)
	}

	log.Println("BD Ready")

	psqlDB := store.NewPSQLStore(db)

	mux := handler.NewRouter(psqlDB)

	http.ListenAndServe(":8080", mux)

}
