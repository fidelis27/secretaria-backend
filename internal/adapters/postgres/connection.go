package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/fidelis27/secretaria-backend/internal/platform/config"
)

type Connection struct {
	database *sql.DB
}

func Open(appConfig config.Config) (*Connection, error) {
	database, err := sql.Open("pgx", dataSourceName(appConfig))
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}

	database.SetMaxOpenConns(10)
	database.SetMaxIdleConns(5)
	connection := &Connection{database: database}
	if err := connection.Check(context.Background()); err != nil {
		_ = database.Close()
		return nil, err
	}

	return connection, nil
}

func (connection *Connection) Check(ctx context.Context) error {
	if err := connection.database.PingContext(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return nil
}

func (connection *Connection) Close() error {
	return connection.database.Close()
}

func (connection *Connection) SQLDB() *sql.DB {
	return connection.database
}

func dataSourceName(appConfig config.Config) string {
	sslMode := appConfig.DBSSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	connectionURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(appConfig.DBUser, appConfig.DBPass),
		Host:   net.JoinHostPort(appConfig.DBHost, fmt.Sprint(appConfig.DBPort)),
		Path:   appConfig.DBName,
	}
	query := connectionURL.Query()
	query.Set("sslmode", sslMode)
	connectionURL.RawQuery = query.Encode()
	return connectionURL.String()
}
