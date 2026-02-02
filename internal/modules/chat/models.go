package chat

import "time"

type Conversation struct {
	ID        uint   `gorm:"primaryKey"`
	Type      string `gorm:"not null"`
	CreatedAt time.Time
}

type ConversationParticipant struct {
	ID             uint `gorm:"primaryKey"`
	ConversationID uint `gorm:"index"`
	UserID         uint `gorm:"index"`
	JoinedAt       time.Time
}

type Message struct {
	ID             uint   `gorm:"primaryKey"`
	ConversationID uint   `gorm:"index"`
	SenderID       uint   `gorm:"index"`
	Content        string `gorm:"not null"`
	CreatedAt      time.Time
}
