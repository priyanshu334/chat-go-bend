package chat

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateConversation(user1, user2 uint) (uint, error) {
	conv := Conversation{Type: "direct"}
	if err := r.db.Create(&conv).Error; err != nil {
		return 0, err
	}

	participiants := []ConversationParticipant{
		{ConversationID: conv.ID, UserID: user1},
		{ConversationID: conv.ID, UserID: user2},
	}
	if err := r.db.Create(&participiants).Error; err != nil {
		return 0, err

	}
	return conv.ID, nil
}

func (r *Repository) SaveMessage(msg *Message) error {
	return r.db.Create(msg).Error
}
