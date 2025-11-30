package main

import (
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/alexedwards/scs/mysqlstore"
	"github.com/alexedwards/scs/v2"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"

	"darky.foxowdv.net/internal/models"
)

// Global application dependencies
type application struct {
	// Logging
	errorLog *log.Logger
	infoLog  *log.Logger

	// Models table date gateway
	user     *models.UserModel
	follower *models.FollowersModel
	tags     *models.TagsModel
	profile  *models.ProfileModel
	jwtKey   []byte

	// Session
	sessionManager *scs.SessionManager
}

// Openning database connection pool
func openDB(dsn string) (*sql.DB, error) {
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
	godotenv.Load("/etc/.env")
	dsn := os.Getenv("DB_DSN")
	prod := os.Getenv("PROD") == "true"
	flag.Parse()

	// Logs
	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stdout, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	// Initialize database
	db, err := openDB(dsn)
	if err != nil {
		errorLog.Fatal(err)
	}

	defer db.Close()

	// Setup session manager
	sessionManager := scs.New()
	sessionManager.Store = mysqlstore.New(db)
	sessionManager.Lifetime = (24 * time.Hour) * 24

	sessionManager.Cookie.Name = "session"
	sessionManager.Cookie.HttpOnly = true
	sessionManager.Cookie.Secure = prod
	sessionManager.Cookie.SameSite = http.SameSiteNoneMode
	sessionManager.Cookie.Partitioned = true
	sessionManager.Cookie.Path = "/"

	// Initialize app
	app := &application{
		errorLog: errorLog,
		infoLog:  infoLog,
		// user: &models.UserModel{DB: db},
		// Universifique los modelos en un solo paquete
		user:     &models.UserModel{DB: db},
		follower: &models.FollowersModel{DB: db},
		tags:     &models.TagsModel{DB: db},
		profile:  &models.ProfileModel{DB: db},

		sessionManager: sessionManager,
	}

	// Initialize server
	srv := &http.Server{
		Addr:     *addr,
		ErrorLog: errorLog,
		Handler:  app.routes(),
	}

	// Start server
	infoLog.Printf("Starting server on %s", *addr)
	err = srv.ListenAndServe()
	errorLog.Fatal(err)
}
