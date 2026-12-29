package storage

import (
	"context"
	stdsql "database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/alanjm0532/godock/internal/storage/ent"
	"github.com/alanjm0532/godock/internal/storage/ent/setting"
	_ "modernc.org/sqlite"
)

// DatabaseFileName is the SQLite database file stored in the app data directory.
const DatabaseFileName = "godock.db"

type Store struct {
	client *ent.Client
}

// Open opens or creates the application database at path and runs the Ent schema migration.
func Open(path string, debug bool) (*Store, error) {
	if path == "" {
		return nil, errors.New("settings database path cannot be empty")
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create settings directory: %w", err)
		}
	}

	db, err := stdsql.Open("sqlite", path+"?_fk=1")
	if err != nil {
		return nil, fmt.Errorf("open settings database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	clientOptions := []ent.Option{ent.Driver(entsql.OpenDB(dialect.SQLite, db))}
	if debug {
		clientOptions = append(clientOptions, ent.Debug())
	}
	client := ent.NewClient(clientOptions...)
	if err = client.Schema.Create(context.Background()); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("migrate settings database: %w", err)
	}
	return &Store{client: client}, nil
}

// LoadAll returns every stored JSON value keyed by its storage key.
func (s *Store) LoadAll(ctx context.Context) (map[string]json.RawMessage, error) {
	items, err := s.client.Setting.Query().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("load settings: %w", err)
	}
	values := make(map[string]json.RawMessage, len(items))
	for _, item := range items {
		values[item.Key] = append([]byte(nil), item.Value...)
	}
	return values, nil
}

// Set JSON-encodes value and stores it under key, replacing an existing value.
func (s *Store) Set(ctx context.Context, key string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode setting %q: %w", key, err)
	}
	return s.SetRaw(ctx, key, encoded)
}

// SetRaw stores an already encoded JSON value under key.
func (s *Store) SetRaw(ctx context.Context, key string, value []byte) error {
	err := s.client.Setting.Create().
		SetKey(key).
		SetValue(string(value)).
		OnConflictColumns(setting.FieldKey).
		UpdateNewValues().
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("write setting %q: %w", key, err)
	}
	return nil
}

// Close closes the underlying SQLite database.
func (s *Store) Close() error {
	return s.client.Close()
}
