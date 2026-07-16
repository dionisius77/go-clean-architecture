package xmodule

import (
	"fmt"
	"time"

	"gorm.io/gorm/logger"

	"go-clean-architecture/lib/db/pg_dorm"
	"go-clean-architecture/services/__SERVICE__/config"

	"github.com/dionisius77/dorm"
	"github.com/sirupsen/logrus"
)

func MustConnect(cfg config.Config) *dorm.DB {
	modelRoot := fmt.Sprintf("services/%s/postgres/models", cfg.ServiceName)
	snapshotPath := fmt.Sprintf("services/%s/postgres/schemas/current.snapshot.json", cfg.ServiceName)
	db, err := pg_dorm.Connect(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUserName,
		cfg.DBPassword,
		cfg.DBDatabaseName,
		cfg.DBSchema,
		modelRoot,
		snapshotPath,
		true,
		cfg.Env != "prod",
		500,
		pg_dorm.SetPrintLog(
			cfg.DBLogEnable,
			logger.LogLevel(cfg.DBLogLevel),
			time.Duration(cfg.DBLogThreshold)*time.Millisecond,
		),
		pg_dorm.SetTimezone(cfg.DBTimezone),
	)
	if err != nil {
		logrus.Fatalf("Failed to initialize PostgreSQL: %v", err)
	}
	return db
}
