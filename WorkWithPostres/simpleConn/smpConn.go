package simpleConn

import (
	"context"
	"github.com/jackc/pgx/v5"
	"os"
)

func CreateConnection(ctx context.Context) (*pgx.Conn, error) {
	connString := os.Getenv("conn_string")
	return pgx.Connect(ctx, connString)
}
