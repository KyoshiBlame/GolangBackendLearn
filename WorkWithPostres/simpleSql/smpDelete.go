package simpleSql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func DelSql(ctx context.Context, conn *pgx.Conn, tasksIDs []int) error {
	sqlQuery := `
	DELETE FROM tasks WHERE id = ANY($1);//ANY что дадут то и исполнит
	`

	_, err := conn.Exec(ctx, sqlQuery, tasksIDs)
	return err
}
