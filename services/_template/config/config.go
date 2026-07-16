package config

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

const (
	TimeFormat = "2006-01-02 15:04:05-0700"
)

type Config struct {
	Env         string `envconfig:"ENV" default:"dev"`
	ServiceName string `envconfig:"SERVICE_NAME" default:"__SERVICE__"`
	Environment string `envconfig:"ENVIRONMENT" default:"dev"`
	Maintenance bool   `envconfig:"MAINTENANCE" default:"false"`
	RestPort    int    `envconfig:"REST_PORT" default:"28100" required:"true"`
	GrpcPort    int    `envconfig:"GRPC_PORT" default:"29000" required:"true"`

	RabbitMQURL string `envconfig:"RABBITMQ_URL" default:"amqp://guest:guest@localhost:5672/" required:"true"`
	JaegerURL   string `envconfig:"JAEGER_URL" default:"localhost:4318" required:"true"`

	DBHost         string `envconfig:"DB_HOST" default:"localhost"`
	DBPort         int    `envconfig:"DB_PORT" default:"5432"`
	DBUserName     string `envconfig:"DB_USERNAME" default:"postgres"`
	DBPassword     string `envconfig:"DB_PASSWORD" default:"dbpassword"`
	DBDatabaseName string `envconfig:"DB_DBNAME" default:"example1"`
	DBSchema       string `envconfig:"DB_SCHEMA" default:"public"`
	DBLogEnable    bool   `envconfig:"DB_LOG_ENABLE" default:"true"`
	DBLogLevel     int    `envconfig:"DB_LOG_LEVEL" default:"3"`
	DBLogThreshold int    `envconfig:"DB_LOG_THRESHOLD" default:"1"`
	DBTimezone     string `envconfig:"DB_TIMEZONE" default:"Asia/Jakarta"`

	JwtSecret     string `envconfig:"JWT_SECRET" default:"secret"`
	JwtAudience   string `envconfig:"JWT_AUDIENCE" default:"localhost"`
	JwtIssuer     string `envconfig:"JWT_ISSUER" default:"localhost"`
	TokenDuration int    `envconfig:"TOKEN_DURATION" default:"1440"`
}

func New() Config {
	_ = godotenv.Overload()
	cfg := Config{}
	envconfig.MustProcess("", &cfg)

	return cfg
}
