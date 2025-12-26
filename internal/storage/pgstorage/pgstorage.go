package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mordred-r1/chat-service/internal/models"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorge(connString string) (*PGstorage, error) {

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	storage := &PGstorage{
		db: db,
	}
	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *PGstorage) initTables() error {
	sql := fmt.Sprintf(`
    CREATE TABLE IF NOT EXISTS %v (
        %v TEXT PRIMARY KEY,
        %v TEXT,
        %v TEXT,
        %v TEXT
    )`, tableName, IDColumnName, ContentColumnName, SenderColumnName, ToRoomColumnName)
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "initition tables")
	}
	return nil
}

// Create inserts a new chat message record.
func (s *PGstorage) Create(ctx context.Context, message *models.ChatMessage) error {
	sql := fmt.Sprintf("INSERT INTO %v (%v, %v, %v, %v) VALUES ($1, $2, $3, $4)", tableName, IDColumnName, ContentColumnName, SenderColumnName, ToRoomColumnName)
	_, err := s.db.Exec(ctx, sql, message.ID, message.Content, message.Sender, message.ToRoom)
	if err != nil {
		return errors.Wrap(err, "create chat message")
	}
	return nil
}

// Get retrieves a message by id.
func (s *PGstorage) Get(ctx context.Context, id string) (*models.ChatMessage, error) {
	sql := fmt.Sprintf("SELECT %v, %v, %v, %v FROM %v WHERE %v = $1", IDColumnName, ContentColumnName, SenderColumnName, ToRoomColumnName, tableName, IDColumnName)
	row := s.db.QueryRow(ctx, sql, id)
	var content, sender, toRoom string
	if err := row.Scan(&id, &content, &sender, &toRoom); err != nil {
		return nil, errors.Wrap(err, "get chat message")
	}
	return &models.ChatMessage{ID: id, Content: content, Sender: sender, ToRoom: toRoom}, nil
}

// Update updates a chat message.
func (s *PGstorage) Update(ctx context.Context, message *models.ChatMessage) error {
	sql := fmt.Sprintf("UPDATE %v SET %v = $1, %v = $2, %v = $3 WHERE %v = $4", tableName, ContentColumnName, SenderColumnName, ToRoomColumnName, IDColumnName)
	_, err := s.db.Exec(ctx, sql, message.Content, message.Sender, message.ToRoom, message.ID)
	if err != nil {
		return errors.Wrap(err, "update chat message")
	}
	return nil
}

// Delete removes a chat message by id.
func (s *PGstorage) Delete(ctx context.Context, id string) error {
	sql := fmt.Sprintf("DELETE FROM %v WHERE %v = $1", tableName, IDColumnName)
	_, err := s.db.Exec(ctx, sql, id)
	if err != nil {
		return errors.Wrap(err, "delete chat message")
	}
	return nil
}
