package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

type Fields struct {
	Title    string `json:"title"`
	Assignee string `json:"assignee"`
	Status   string `json:"status"`
}

type Task struct {
	ID int64 `json:"id"`
	Fields
}

type Store struct{ db *sql.DB }

func openStore(dsn, file string) (*Store, error) {
	driver, source := "sqlite3", file
	idColumn := "INTEGER PRIMARY KEY AUTOINCREMENT"
	if dsn != "" {
		driver, source = "postgres", dsn
		idColumn = "BIGSERIAL PRIMARY KEY"
	}
	db, err := sql.Open(driver, source)
	if err != nil {
		return nil, err
	}
	if driver == "sqlite3" {
		db.SetMaxOpenConns(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = db.ExecContext(ctx, fmt.Sprintf(`CREATE TABLE IF NOT EXISTS tasks (
   id %s, title TEXT NOT NULL, assignee TEXT NOT NULL,
   status TEXT NOT NULL CHECK (status IN ('todo','doing','done'))
 )`, idColumn))
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) list(ctx context.Context) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,title,assignee,status FROM tasks ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Assignee, &t.Status); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *Store) create(ctx context.Context, f Fields) (Task, error) {
	t := Task{Fields: f}
	err := s.db.QueryRowContext(ctx, "INSERT INTO tasks(title,assignee,status) VALUES($1,$2,$3) RETURNING id", f.Title, f.Assignee, f.Status).Scan(&t.ID)
	return t, err
}

func (s *Store) update(ctx context.Context, id int64, f Fields) (Task, error) {
	t := Task{Fields: f}
	err := s.db.QueryRowContext(ctx, "UPDATE tasks SET title=$1, assignee=$2, status=$3 WHERE id=$4 RETURNING id", f.Title, f.Assignee, f.Status, id).Scan(&t.ID)
	return t, err
}

func (s *Store) remove(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE id=$1", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (f *Fields) validate() error {
	f.Title = strings.TrimSpace(f.Title)
	f.Assignee = strings.TrimSpace(f.Assignee)
	if f.Title == "" || utf8.RuneCountInString(f.Title) > 120 {
		return errors.New("Название должно содержать от 1 до 120 символов")
	}
	if utf8.RuneCountInString(f.Assignee) > 80 {
		return errors.New("Имя исполнителя должно содержать до 80 символов")
	}
	switch f.Status {
	case "todo", "doing", "done":
		return nil
	}
	return errors.New("Допустимые статусы: todo, doing, done")
}
