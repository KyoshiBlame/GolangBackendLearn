package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID        int
	Name      string
	Email     string
	Age       int
	CreatedAt time.Time
}

func main() {
	ctx := context.Background()
	connStr := os.Getenv("conn_string")
	if connStr == "" {
		log.Fatal("set conn_string environment variable before running the example")
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("Ошибка подключения: %v", err)
	}
	defer pool.Close()

	err = pool.Ping(ctx)
	if err != nil {
		log.Fatalf("База не отвечает: %v", err)
	}

	fmt.Println("Подключние успешно!")

	// 1. Создание таблицы
	err = createTable(ctx, pool)
	if err != nil {
		log.Fatalf("Ошибка создания таблицы: %v", err)
	}

	// 2. Вставка данных
	id, err := insertUser(ctx, pool, "Иван", "ivan@example.com", 25)
	if err != nil {
		log.Fatalf("Ошибка вставки: %v", err)
	}
	fmt.Println("Добавлен пользователь с ID:", id)

	// 3. Получить одного пользователя
	user, err := getUserByID(ctx, pool, id)
	if err != nil {
		log.Fatalf("Ошибка получения пользователя: %v", err)
	}
	fmt.Printf("Пользователь: %+v\n", user)

	// 4. Получить всех пользователей
	users, err := getAllUsers(ctx, pool)
	if err != nil {
		log.Fatalf("Ошибка чтения списка: %v", err)
	}
	fmt.Println("Все пользователи:")
	for _, u := range users {
		fmt.Printf("%+v\n", u)
	}

	// 5. Обновить
	err = updateUserAge(ctx, pool, id, 26)
	if err != nil {
		log.Fatalf("Ошибка обновления: %v", err)
	}
	fmt.Println("Возраст обновлён")

	// 6. Удалить
	//err = deleteUser(ctx, pool, id)
	//if err != nil {
	//	log.Fatalf("Ошибка удаления: %v", err)
	//}
	//fmt.Println("Пользователь удалён")
}

func createTable(ctx context.Context, pool *pgxpool.Pool) error {
	var query = `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		age INT NOT NULL,
		created_at TIMESTAMP DEFAULT NOW()
	)`
	_, err := pool.Exec(ctx, query) //EXEC - когда не нужно ничего возвращать
	return err
}

func insertUser(ctx context.Context, pool *pgxpool.Pool, name, email string, age int) (int, error) {
	var id int
	query := `
		INSERT INTO users (name, email, age)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	err := pool.QueryRow(ctx, query, name, email, age).Scan(&id) //QueryRow нужно=ы когда нужно вернуть только одну строку
	return id, err
}

func getUserByID(ctx context.Context, pool *pgxpool.Pool, id int) (User, error) {
	var u User
	query := `
		SELECT id, name, email, age, created_at
		FROM users
		WHERE id = $1
	`
	err := pool.QueryRow(ctx, query, id).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Age,
		&u.CreatedAt,
	)
	return u, err
}

func getAllUsers(ctx context.Context, pool *pgxpool.Pool) ([]User, error) {
	query := `
		SELECT id, name, email, age, created_at
		FROM users
		ORDER BY id
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User
		err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.Age,
			&u.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func updateUserAge(ctx context.Context, pool *pgxpool.Pool, id int, newAge int) error {
	query := `
		UPDATE users
		SET age = $1
		WHERE id = $2
	`
	cmdTag, err := pool.Exec(ctx, query, newAge, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("пользователь не найден")
	}

	return nil
}

func deleteUser(ctx context.Context, pool *pgxpool.Pool, id int) error {
	query := `DELETE FROM users WHERE id = $1`
	cmdTag, err := pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("пользователь не найден")
	}

	return nil
}
