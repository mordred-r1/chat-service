package pgstorage

type ChatMessage struct {
	ID      string `db:"id"`
	Content string `db:"content"`
	Sender  string `db:"sender"`
	ToRoom  string `db:"to_room"`
}

const (
	tableName = "chat_messages"

	IDColumnName      = "id"
	ContentColumnName = "content"
	SenderColumnName  = "sender"
	ToRoomColumnName  = "to_room"
)
