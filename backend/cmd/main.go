package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	_ "modernc.org/sqlite"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/repository/pgsql_repo"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/repository/sqlite_repo"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/seed"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	http_transport "github.com/Ilyusha206420/first-day-of-internship/backend/internal/transport/http"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type Config struct {
	AdminUsername string `env:"ADMIN_USERNAME,required"`
	AdminPassword string `env:"ADMIN_PASSWORD,required"`

	DBType string `env:"DB_TYPE,required"`

	DBG bool `env:"DEBUG"`

	JWTSecret          string `env:"JWT_SECRET,required"`
	EmailEncryptionKey string `env:"EMAIL_ENCRYPTION_KEY,required"`

	PGHost string `env:"POSTGRES_HOST" envDefault:"localhost"`
	PGUser string `env:"POSTGRES_USER"`
	PGPass string `env:"POSTGRES_PASSWORD"`

	SQLitePath string `env:"SQLITE_PATH"`
}

type user_repository interface {
	services.AuthUserRepository
	services.SessionUserRepository
	http_transport.GameUserRepository
	Add(ctx context.Context, user *domain.User) error
	SetRole(ctx context.Context, userID int64, role string) error
}

type token_repository interface {
	services.SessionTokenRepository
}

type university_repository interface {
	http_transport.AdminUniversityRepository
	http_transport.SignupUniversityRepository
}

type graph_repository interface {
	seed.GraphSeederRepository
	services.GameNodeRepository
}

type assessment_repository interface {
	seed.TestSeederRepository
	services.AssessmentRepository
}

func main() {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(fmt.Errorf("error with loading environment: %v", err))
	}

	var cfg Config
	if err = env.Parse(&cfg); err != nil {
		log.Fatal(fmt.Errorf("error with pasing environment %v", err))
	}
	emailCipher, err := security.NewEmailCipher(cfg.EmailEncryptionKey)
	if err != nil {
		log.Fatal(fmt.Errorf("configure email encryption: %w", err))
	}
	dataCipher, err := security.NewPersonalDataCipher(cfg.EmailEncryptionKey)
	if err != nil {
		log.Fatal(fmt.Errorf("configure personal data encryption: %w", err))
	}

	var db *sqlx.DB
	var ur user_repository
	var tr token_repository
	var gr graph_repository
	var ar assessment_repository
	var universities university_repository
	var dialogs services.DialogRepository

	switch cfg.DBType {
	case "postgres":
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=mydb sslmode=disable", cfg.PGHost, cfg.PGUser, cfg.PGPass)
		db, err = sqlx.Connect("pgx", dsn)
		if err != nil {
			log.Fatal(fmt.Errorf("Error with connecting postgres database: %v", err))
		}

		ur = pgsql_repo.NewUserRepository(db, emailCipher, dataCipher)
		if err = pgsql_repo.MigrateUserSchema(db); err != nil {
			log.Fatal(fmt.Errorf("migrate users and dialog schema: %w", err))
		}
		universities = pgsql_repo.NewUniversityRepository(db, dataCipher)
		dialogs = pgsql_repo.NewDialogRepository(db, dataCipher)
		ar = pgsql_repo.NewAssessmentRepository(db)
		tr = pgsql_repo.NewTokenRepo(db, ur)
		gr = pgsql_repo.NewGraphRepo(db)
	case "sqlite":
		dsn := cfg.SQLitePath + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)"
		db, err = sqlx.Connect("sqlite", dsn)
		if err != nil {
			log.Fatal(fmt.Errorf("error with connecting databse: %v", err))
		}

		err = sqlite_repo.CreateTebles(db, "./db_scripts/sqlite/create.sql")
		if err != nil {
			log.Fatal(fmt.Errorf("error with creating tables: %v", err))
		}

		ur = sqlite_repo.NewUserRepository(db, emailCipher, dataCipher)
		universities = sqlite_repo.NewUniversityRepository(db, dataCipher)
		dialogs = sqlite_repo.NewDialogRepository(db, dataCipher)
		ar = sqlite_repo.NewAssessmentRepository(db)
		tr = sqlite_repo.NewTokenRepo(db, ur)
		gr = sqlite_repo.NewGraphRepo(db)
	default:
		log.Fatal(fmt.Errorf("can't get DB_TYPE, variable getted: %v, excepted sqlite or postgres", cfg.DBType))
	}

	defer db.Close()

	dialogService := services.NewDialogService(dialogs)
	if err := dialogService.FinishOpenSessions(context.Background()); err != nil {
		log.Fatal(fmt.Errorf("close unfinished dialog sessions: %w", err))
	}

	if err := seed.CompareAndSeed(
		context.Background(),
		"./data/graph/dialogs.json",
		gr,
	); err != nil {
		log.Fatal(fmt.Errorf("error with synchronizing dialog graph: %w", err))
	}
	if err := seed.CompareAndSeedTests(
		context.Background(),
		"./data/tests/tests.json",
		ar,
	); err != nil {
		log.Fatal(fmt.Errorf("error with synchronizing assessment tests: %w", err))
	}

	admin, err := ur.FindByName(context.Background(), cfg.AdminUsername)
	if err != nil {
		log.Fatal(fmt.Errorf("error with loading admin user: %v", err))
	}

	if admin == nil {
		admin, err = domain.NewUser(cfg.AdminUsername, cfg.AdminPassword)
		if err != nil {
			log.Fatal(fmt.Errorf("error with creating admin user: %v", err))
		}
		admin.Role = domain.RoleAdmin
		err = ur.Add(context.Background(), admin)
		if err != nil {
			log.Fatal(fmt.Errorf("error with saving admin user: %v", err))
		}
	}
	if err := ur.SetRole(context.Background(), admin.ID, domain.RoleAdmin); err != nil {
		log.Fatal(fmt.Errorf("error with promoting admin user: %w", err))
	}

	as := services.NewAuthService(ur, emailCipher)
	ss := services.NewSessionService(ur, tr, cfg.JWTSecret, 15*time.Minute, 30*24*time.Hour)
	ah := http_transport.NewAuthHandler(as, ss, universities, 15*time.Minute, 30*24*time.Hour, !cfg.DBG)
	adminHandler := http_transport.NewAdminHandler(as, ur, universities, dataCipher)
	gs := services.NewGameService(gr)
	assessmentService := services.NewAssessmentService(ar)
	gh := http_transport.NewGameHandler(gs, dialogService, ur)
	assessmentHandler := http_transport.NewAssessmentHandler(assessmentService, dialogService, gs, ur)
	dh := http_transport.NewDialogHistoryHandler(dialogService, ur)

	r := gin.Default()
	r.Use(http_transport.RateLimitMiddleware(60, time.Minute))

	authGroup := r.Group("/api/auth")
	{
		authGroup.GET("/universities", ah.PublicUniversities)
		authGroup.POST("/register", ah.Register)
		authGroup.POST("/login", ah.Login)
		authGroup.POST("/refresh", ah.Refresh)
		authGroup.POST("/logout", ah.Logout)
	}

	protected := r.Group("/api")
	protected.Use(http_transport.AuthMiddleware(ss))
	{
		protected.GET("/me", adminHandler.Me)
		protected.POST("/game/start", gh.Start)
		protected.POST("/game/move", gh.Move)
		protected.POST("/game/ending", gh.StartEnding)
		protected.GET("/tests", assessmentHandler.List)
		protected.POST("/game/tests", assessmentHandler.Select)
		protected.GET("/game/diagnoses", assessmentHandler.Diagnoses)
		protected.POST("/game/diagnosis", assessmentHandler.SelectDiagnosis)
		protected.GET("/dialogs", dh.List)
		protected.GET("/dialogs/:id", dh.Get)
		admin := protected.Group("/admin")
		{
			admin.POST("/users", adminHandler.CreateUser)
			admin.POST("/universities", adminHandler.CreateUniversity)
			admin.GET("/universities", adminHandler.ListUniversities)
		}
	}

	r.Run()
}
