package database

import (
	"context"
	"errors"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/kevenmiano/rinha2025/model"
	"github.com/tochemey/goakt/v3/extension"
	"github.com/tochemey/gopack/postgres"

	"github.com/caarlos0/env/v11"
)

const StateStoreID = "PostgresStore"

type Config struct {
	DBHost                string        `env:"DB_HOST"`                                   // DBHost represents the database host
	DBPort                int           `env:"DB_PORT"`                                   // DBPort is the database port
	DBName                string        `env:"DB_NAME"`                                   // DBName is the database name
	DBUser                string        `env:"DB_USER"`                                   // DBUser is the database user used to connect
	DBPassword            string        `env:"DB_PASSWORD"`                               // DBPassword is the database password
	DBSchema              string        `env:"DB_SCHEMA"`                                 // DBSchema represents the database schema
	MaxOpenConnections    int           `env:"MAX_OPEN_CONNECTIONS" envDefault:"25"`      // MaxOpenConnections represents the number of open connections in the pool
	MaxIdleConnections    int           `env:"MAX_IDLE_CONNECTIONS" envDefault:"25"`      // MaxIdleConnections represents the number of idle connections in the pool
	ConnectionMaxLifetime time.Duration `env:"CONNECTION_MAX_LIFETIME" envDefault:"5m0s"` // ConnectionMaxLifetime represents the connection max life time
}

// LoadConfig read the Postgres config from environment variables
func LoadConfig() *postgres.Config {
	config := &Config{}
	opts := env.Options{RequiredIfNoDef: true}
	if err := env.ParseWithOptions(config, opts); err != nil {
		// TODO: don't panic in production code
		panic(err)
	}

	return &postgres.Config{
		DBHost:                config.DBHost,
		DBPort:                config.DBPort,
		DBName:                config.DBName,
		DBUser:                config.DBUser,
		DBPassword:            config.DBPassword,
		DBSchema:              config.DBSchema,
		MaxConnections:        config.MaxOpenConnections,
		MinConnections:        0,
		MaxConnectionLifetime: config.ConnectionMaxLifetime,
		MaxConnIdleTime:       30 * time.Minute,
		HealthCheckPeriod:     time.Minute,
	}
}

type Store interface {
	extension.Extension
	Start(ctx context.Context) error
	WriteState(ctx context.Context, state *model.Payment) error
	GetState(ctx context.Context, actorID string) (*model.Payment, error)
	Stop(ctx context.Context) error
}

type PostgresStore struct {
	db postgres.Postgres
	sb sq.StatementBuilderType
}

var _ Store = (*PostgresStore)(nil)

func NewPostgresStore() Store {
	// load the database configuration from environment variables
	config := LoadConfig()
	// create the database connection
	db := postgres.New(config)
	// create the instance and return it
	return &PostgresStore{
		db: db,
		sb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (x *PostgresStore) ID() string {
	return StateStoreID
}

func (x *PostgresStore) Start(ctx context.Context) error {
	return x.db.Connect(ctx)
}

func (x *PostgresStore) WriteState(ctx context.Context, payment *model.Payment) error {
	if payment == nil {
		return errors.New("nil payment")
	}

	txRunner, err := postgres.NewTxRunner(ctx, x.db)
	if err != nil {
		return err
	}

	runner := txRunner.
		AddSQLBuilder(&deleteStmt{payment}).
		AddSQLBuilder(&insertionStateStmt{payment})

	if err = runner.Run(); err != nil {
		return err
	}
	return nil
}

func (x *PostgresStore) GetState(ctx context.Context, correlationID string) (*model.Payment, error) {
	statement := x.sb.
		Select(
			"correlation_id",
			"amount",
			"requested_at").
		From("payments").
		Where(sq.Eq{"correlation_id": correlationID})

	// get the sql statement and the arguments
	query, args, err := statement.ToSql()
	// handle the error
	if err != nil {
		return nil, err
	}

	payment := new(model.Payment)
	if err := x.db.Select(ctx, &payment, query, args...); err != nil {
		return nil, err
	}

	return payment, nil
}

func (x *PostgresStore) Stop(ctx context.Context) error {
	return x.db.Disconnect(ctx)
}

type deleteStmt struct {
	payment *model.Payment
}

func (s deleteStmt) ToSQL() (sqlStatement string, args []any, err error) {
	sqlStatement, args, err = sq.
		StatementBuilder.
		PlaceholderFormat(sq.Dollar).
		Delete("payments").
		Where(sq.Eq{"correlation_id": s.payment.CorrelationID()}).
		ToSql()
	return
}

type insertionStateStmt struct {
	payment *model.Payment
}

func (s insertionStateStmt) ToSQL() (sqlStatement string, args []any, err error) {
	sqlStatement, args, err = sq.
		StatementBuilder.
		PlaceholderFormat(sq.Dollar).
		Insert("payments").
		Columns(
			"correlation_id",
			"amount",
			"requested_at").
		Values(
			s.payment.CorrelationID(),
			s.payment.Amount(),
			s.payment.RequestedAt(),
		).
		ToSql()
	return
}
