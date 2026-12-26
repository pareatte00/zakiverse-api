package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/logger"
)

func InitDB(conf config.ConfigConstant, credential config.ConfigCredential) *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		credential.DatabaseHost,
		credential.DatabasePort,
		credential.DatabaseUsername,
		credential.DatabasePassword,
		credential.DatabaseName,
		credential.DatabaseSslMode,
		conf.Application.Timezone,
	)

	if credential.DatabaseOptions != "" {
		dsn += " " + credential.DatabaseOptions
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open PostgreSQL: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping PostgreSQL: %v", err)
	}

	db.SetMaxIdleConns(conf.Database.MaxIdleConnection)
	db.SetMaxOpenConns(conf.Database.MaxOpenConnection)
	db.SetConnMaxLifetime(time.Duration(conf.Database.MaxConnectionLifetime) * time.Minute)
	db.SetConnMaxIdleTime(time.Duration(conf.Database.MaxConnectionIdleTime) * time.Minute)

	logger.Info("Connected to PostgreSQL",
		logger.Field("host", credential.DatabaseHost),
		logger.Field("port", credential.DatabasePort),
		logger.Field("database", credential.DatabaseName),
		logger.Field("options", credential.DatabaseOptions),
		logger.Field("max_open_connections", conf.Database.MaxOpenConnection),
	)

	if conf.Database.ApplyScript {
		ApplyScripts(db)
	}
	return db
}
