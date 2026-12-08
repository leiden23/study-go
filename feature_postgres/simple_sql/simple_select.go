package simple_sql

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func SelectRows(ctx context.Context, conn *pgx.Conn) error {
	sqlQuery := `
	SELECT id, title, description, completed, created_at, completed_at
	FROM tasks
	WHERE completed = FALSE
	ORDER BY id ASC
	`

	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var title string
		var description string
		var completed bool
		var createdAt time.Time
		var completedAt *time.Time

		rows.Scan(
			&id,
			&title,
			&description,
			&completed,
			&createdAt,
			&completedAt,
		)
		if err != nil {
			return err
		}

		printTask(id, title, description, completed, createdAt, completedAt)
	}
	
	return nil
}

func printTask(
	id int, 
	title string,
	description string, 
	completed bool, 
	createdAt time.Time,
	completedAt *time.Time,
) {
	fmt.Println("-----------------------------")
	fmt.Println("id:", id)
	fmt.Println("title:", title)
	fmt.Println("description:", description)
	fmt.Println("completed:", completed)
	fmt.Println("created at:", createdAt)
	fmt.Println("completed at:", completedAt)
}