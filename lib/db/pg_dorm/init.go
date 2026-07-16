package pg_dorm

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dionisius77/dorm"
	driver_pg "github.com/dionisius77/dorm/driver/postgres"
	"github.com/dionisius77/dorm/orm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type mysql struct {
	DBHost         string
	DBPort         int
	DBUserName     string
	DBPassword     string
	DBDatabaseName string
	DBSchema       string
	DBTimezone     string

	printLog     bool
	logLevel     logger.LogLevel
	logThreshold time.Duration

	maxIdleConnection             int
	maxOpenConnection             int
	connectionMaxLifetimeInSecond int
	namingStrategy                schema.Namer

	PreflightEnabled bool
	ModelRoot        string
	SnapshotPath     string

	Tracing            bool
	SlowQueryThreshold int
}
type mysqlOption func(*mysql)

func Connect(DBHost string, DBPort int, DBUserName string, DBPassword string, DBDatabaseName string, DBSchema string, ModelRoot, SnapshotPath string, PreflightEnabled bool, enableTrace bool, slowQueryTreshold int, options ...mysqlOption) (*dorm.DB, error) {
	db := &mysql{
		DBHost:         DBHost,
		DBPort:         DBPort,
		DBUserName:     DBUserName,
		DBPassword:     DBPassword,
		DBDatabaseName: DBDatabaseName,
		DBSchema:       DBSchema,
		DBTimezone:     "Etc/UTC",

		printLog:     false,
		logLevel:     logger.Silent,
		logThreshold: 200 * time.Millisecond,

		maxIdleConnection:             5,
		maxOpenConnection:             10,
		connectionMaxLifetimeInSecond: 60,
		namingStrategy:                nil,

		PreflightEnabled: PreflightEnabled,
		ModelRoot:        ModelRoot,
		SnapshotPath:     SnapshotPath,

		Tracing:            enableTrace,
		SlowQueryThreshold: slowQueryTreshold,
	}

	for _, o := range options {
		o(db)
	}

	return connect(db)
}

func connect(param *mysql) (*dorm.DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=%s search_path=%s",
		param.DBHost, param.DBUserName, param.DBPassword, param.DBDatabaseName, param.DBPort, param.DBTimezone, param.DBSchema)

	db, err := dorm.Open(
		ctx,
		driver_pg.New(driver_pg.Config{
			DSN:              dsn,
			Timezone:         param.DBTimezone,
			MaxOpenConns:     param.maxOpenConnection,
			MaxIdleConns:     param.maxIdleConnection,
			ConnMaxLifetime:  time.Duration(param.connectionMaxLifetimeInSecond),
			SchemaName:       param.DBSchema,
			PreflightEnabled: true,
			ModelRoot:        param.ModelRoot,
			SnapshotPath:     param.SnapshotPath,
		}),
		dorm.WithObservability(orm.ObservabilityConfig{
			Tracing:            param.Tracing,
			Metrics:            true,
			TraceSQL:           orm.TraceSQLStatementWithArgs,
			SQLLogging:         orm.SQLLogSlow,
			SlowQueryThreshold: time.Duration(time.Duration(param.SlowQueryThreshold).Milliseconds()),
		}),
	)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	// 👉 Pasang plugin otelgorm
	// if err := db.Use(otelgorm.NewPlugin()); err != nil {
	// 	log.Fatalf("Failed to init otelgorm: %v", err)
	// }
	return db, err
}

func SetMaxIdleConns(conns int) mysqlOption {
	return func(c *mysql) {
		if conns > 0 {
			c.maxIdleConnection = conns
		}
	}
}

func SetMaxOpenConns(conns int) mysqlOption {
	return func(c *mysql) {
		if conns > 0 {
			c.maxOpenConnection = conns
		}
	}
}

func SetConnMaxLifetime(conns int) mysqlOption {
	return func(c *mysql) {
		if conns > 0 {
			c.connectionMaxLifetimeInSecond = conns
		}
	}
}

func SetNamingStrategy(namingStrategy schema.Namer) mysqlOption {
	return func(c *mysql) {
		c.namingStrategy = namingStrategy
	}
}

// SetPrintLog level: 1=silent, 2=Error, 3=Warn, 4=Info. latencyThreshold: suggestion 200ms.
func SetPrintLog(isenable bool, level logger.LogLevel, latencyThreshold time.Duration) mysqlOption {
	return func(c *mysql) {
		if latencyThreshold > 0 {
			c.printLog = isenable
			c.logLevel = level
			c.logThreshold = latencyThreshold
		}
	}
}

func SetTimezone(timezone string) mysqlOption {
	return func(c *mysql) {
		if timezone == "" {
			c.DBTimezone = "Etc/UTC"
		} else {
			c.DBTimezone = timezone
		}
	}
}
