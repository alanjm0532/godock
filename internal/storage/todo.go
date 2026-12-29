package storage

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/alanjm0532/godock/internal/storage/ent"
	"github.com/alanjm0532/godock/internal/storage/ent/predicate"
	"github.com/alanjm0532/godock/internal/storage/ent/todo"
)

const (
	TodoStatusPending   = "pending"
	TodoStatusCompleted = "completed"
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

type TodoStatusCounts struct {
	Pending   int
	Completed int
}

func (s *Store) ListTodos(ctx context.Context) ([]Todo, error) {
	items, err := s.client.Todo.Query().Order(todo.ByID(sql.OrderDesc())).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query todos: %w", err)
	}
	result := make([]Todo, 0, len(items))
	for _, item := range items {
		result = append(result, todoFromEntity(item))
	}
	return result, nil
}

func (s *Store) ListPendingTodos(ctx context.Context) ([]Todo, error) {
	return s.listTodos(ctx, todo.StatusEQ(TodoStatusPending))
}

func (s *Store) ListCompletedTodos(ctx context.Context) ([]Todo, error) {
	return s.listTodos(ctx, todo.StatusEQ(TodoStatusCompleted))
}

func (s *Store) ListDayTodos(ctx context.Context, day string) ([]Todo, error) {
	return s.listTodos(ctx,
		todo.And(
			todo.StatusEQ(TodoStatusPending),
			todo.Or(todo.ScheduledDayEQ(day), todo.ScheduledDayEQ("")),
		),
	)
}

func (s *Store) ListScheduledDayTodos(ctx context.Context, day string) ([]Todo, error) {
	return s.listTodos(ctx,
		todo.StatusEQ(TodoStatusPending),
		todo.ScheduledDayEQ(day),
	)
}

func (s *Store) SearchTodos(ctx context.Context, title string) ([]Todo, error) {
	return s.listTodos(ctx, todo.TitleContainsFold(title))
}

func (s *Store) CountTodoStatuses(ctx context.Context) (TodoStatusCounts, error) {
	var rows []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	err := s.client.Todo.Query().
		Where(todo.StatusIn(TodoStatusPending, TodoStatusCompleted)).
		GroupBy(todo.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return TodoStatusCounts{}, fmt.Errorf("count todo statuses: %w", err)
	}
	counts := TodoStatusCounts{}
	for _, row := range rows {
		switch row.Status {
		case TodoStatusPending:
			counts.Pending = row.Count
		case TodoStatusCompleted:
			counts.Completed = row.Count
		}
	}
	return counts, nil
}

func (s *Store) CountDayTodos(ctx context.Context, day string) (int, error) {
	count, err := s.client.Todo.Query().Where(
		todo.StatusEQ(TodoStatusPending),
		todo.ScheduledDayEQ(day),
	).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count day todos: %w", err)
	}
	return count, nil
}

func (s *Store) listTodos(ctx context.Context, predicates ...predicate.Todo) ([]Todo, error) {
	query := s.client.Todo.Query().Where(predicates...)
	items, err := query.Order(todo.ByID(sql.OrderDesc())).All(ctx)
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

func (s *Store) DeleteTodo(ctx context.Context, id int) error {
	if err := s.client.Todo.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("delete todo: %w", err)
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
