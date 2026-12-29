package storage

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/alanjm0532/godock/internal/storage/ent"
	"github.com/alanjm0532/godock/internal/storage/ent/todo"
)

const (
	TodoStatusPending   = "pending"
	TodoStatusCompleted = "completed"
	TodoStatusDeleted   = "deleted"
)

type Todo struct {
	ID            int
	Title         string
	ScheduledDay  string
	ScheduledTime string
	Status        string
}

type TodoInput struct {
	Title         string
	ScheduledDay  string
	ScheduledTime string
	Status        string
}

func (s *Store) ListTodos(ctx context.Context) ([]Todo, error) {
	items, err := s.client.Todo.Query().Where(todo.StatusNEQ(TodoStatusDeleted)).Order(todo.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query todos: %w", err)
	}
	result := make([]Todo, 0, len(items))
	for _, item := range items {
		result = append(result, todoFromEntity(item))
	}
	return result, nil
}

func (s *Store) CreateTodo(ctx context.Context, input TodoInput) (Todo, error) {
	item, err := s.client.Todo.Create().
		SetTitle(input.Title).
		SetScheduledDay(input.ScheduledDay).
		SetScheduledTime(input.ScheduledTime).
		SetStatus(input.Status).
		Save(ctx)
	if err != nil {
		return Todo{}, fmt.Errorf("create todo: %w", err)
	}
	return todoFromEntity(item), nil
}

func (s *Store) UpdateTodoStatus(ctx context.Context, id int, status string) error {
	_, err := s.client.Todo.UpdateOneID(id).SetStatus(status).Save(ctx)
	if err != nil {
		return fmt.Errorf("update todo status: %w", err)
	}
	return nil
}

func (s *Store) UpdateTodoSchedule(ctx context.Context, id int, day string, clock string) error {
	_, err := s.client.Todo.UpdateOneID(id).
		SetScheduledDay(day).
		SetScheduledTime(clock).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("update todo schedule: %w", err)
	}
	return nil
}

func todoFromEntity(item *ent.Todo) Todo {
	return Todo{
		ID:            item.ID,
		Title:         item.Title,
		ScheduledDay:  item.ScheduledDay,
		ScheduledTime: item.ScheduledTime,
		Status:        item.Status,
	}
}
