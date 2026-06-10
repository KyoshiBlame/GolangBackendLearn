package simpleSql

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func SelSql(ctx context.Context, conn *pgx.Conn) error {
	sqlQuery := `
	SELECT id, title, description, completed, created_at 
	FROM tasks
	WHERE completed = TRUE
	`

	rows, err := conn.Query(ctx, sqlQuery) //interface для получение значений
	if err != nil {
		return err
	}
	defer rows.Close() //закрываем, обозначая, что закончили работу.

	for rows.Next() {
		var id int
		var title string
		var description string
		var completed bool
		var createdAt time.Time
		err := rows.Scan(&id, &title, &description, &completed, &createdAt)
		if err != nil {
			return err
		}
		fmt.Println(id, title, description, completed, createdAt)
	}
	return nil
}
