package main

import (
	"WorkWithPostgres/simpleConn"
	"WorkWithPostgres/simpleSql"
	"context"
	"fmt"
)

func main() {
	ctx := context.Background()
	conn, err := simpleConn.CreateConnection(ctx)
	if err != nil {
		panic(err)
	}

	if err := simpleSql.CrtTable(ctx, conn); err != nil {
		panic(err)
	}

	//if err := simpleSql.InsertRow(ctx, conn); err != nil {
	//	panic(err)
	//}

	//if err := simpleSql.UpdSlq(ctx, conn); err != nil {
	//	panic(err)
	//}

	//if err := simpleSql.DelSql(ctx, conn); err != nil {
	//	panic(err)
	//}

	if err := simpleSql.SelSql(ctx, conn); err != nil {
		panic(err)
	}

	fmt.Print("good")
}
