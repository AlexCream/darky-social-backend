package main

import (
	"context"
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
	mongoDB "darky.foxowdv.net/internal/mongo"

	//INICIO SEGMENTO NUEVO
	_ "go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	//FIN SEGMENTO NUEVO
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
	blog     *models.BlogsModel
	bookmark *models.BookmarkModel

	mongoClient *mongoDB.MongoClient

	// Session
	jwtKey         []byte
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

func openMongo(uri string) (*mongo.Client, error) {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(uri).SetServerAPIOptions(serverAPI)

	// En v2, Connect ya verifica la conexión inicial, pero un Ping nunca sobra
	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, err
	}

	// Verificación de conexión (Ping)
	// Usamos un contexto con timeout para no bloquear si Mongo está caído
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return client, nil
}

func main() {
	// Define command line flags
	addr := flag.String("addr", ":3000", "HTTP network address")
	godotenv.Load("/etc/.env")
	dsn := os.Getenv("DB_DSN")
	prod := os.Getenv("PROD") == "true"
	mongoURI := os.Getenv("MONGODB_URI")
	flag.Parse()

	// Logs
	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stdout, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	// Initialize database (MySQL)
	db, err := openDB(dsn)
	if err != nil {
		errorLog.Fatal(err)
	}

	monClient, err := openMongo(mongoURI)
	if err != nil {
		errorLog.Fatal("Error conectando a MongoDB: ", err)
	}

	defer func() {
		if err = monClient.Disconnect(context.TODO()); err != nil {
			errorLog.Fatal(err)
		}
	}()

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
		blog:     &models.BlogsModel{DB: db},
		bookmark: &models.BookmarkModel{DB: db},

		mongoClient: &mongoDB.MongoClient{MDB: monClient},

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
