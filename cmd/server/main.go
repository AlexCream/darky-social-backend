package main

import (
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"

		"darky.foxowdv.net/internal/models"
)

// Global application dependencies
type application struct {
	// Logging
	errorLog				*log.Logger
	infoLog					*log.Logger

	// Models table date gateway
	user					*models.UserModel
	jwtKey  				[]byte
}


// Openning database connection pool
func openDB (dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}
	 return db, nil
}


func main() {
	// Define command line flags
	addr := flag.String("addr", ":3000", "HTTP network address")
	dsn := flag.String("dsn", "darky:pass@tcp(mysql:3306)/darky?parseTime=true", "MySQL data source name")
	flag.Parse()


	// Logs
	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stdout, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)


	// Initialize database
	db, err := openDB(*dsn)
	if err != nil {
		errorLog.Fatal(err)
	}

	defer db.Close()

	// Initialize app
	app := &application {
		errorLog: errorLog,
		infoLog: infoLog,

		user: &models.UserModel{DB: db},
	}


	// Initialize server
	srv := &http.Server{
		Addr: *addr,
		ErrorLog: errorLog,
		Handler: app.routes(),
	}

	// Start server
	infoLog.Printf("Starting server on %s", *addr)
	err = srv.ListenAndServe()
	errorLog.Fatal(err)

}
