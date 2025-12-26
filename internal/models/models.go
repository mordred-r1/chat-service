package models

type ChatMessage struct {
	ID      string
	Content string
	Sender  string
	ToRoom  string
}

type SendMessageCommand struct {
	Content string
	Sender  string
	ToRoom  string
}

type ChatMessageEvent struct {
	ID      string
	Content string
	Sender  string
	ToRoom  string
}
