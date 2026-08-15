package dto

import "time"

type CreateMessageRequest struct {
	Text string `json:"text"`
}

type UpdateMessageRequest struct {
	Text string `json:"text"`
}

type MessageResponse struct {
	ID        string     `json:"id"`
	ChatID    string     `json:"chatId"`
	SenderID  string     `json:"senderId"`
	Text      string     `json:"text"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	EditedAt  *time.Time `json:"editedAt"`
	DeletedAt *time.Time `json:"deletedAt"`
}
