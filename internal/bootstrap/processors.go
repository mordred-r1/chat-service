package bootstrap

import (
	chatservice "github.com/mordred-r1/chat-service/internal/services/chatService"
	chatcommandprocessor "github.com/mordred-r1/chat-service/internal/services/processors/chat_command_processor"
)

func InitChatCommandProcessor(chatService *chatservice.ChatService) *chatcommandprocessor.ChatCommandProcessor {
	return chatcommandprocessor.NewChatCommandProcessor(chatService)
}
