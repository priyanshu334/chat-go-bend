package chat

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}

}

func (s *Service) StartConversation(user1, user2 uint) (uint, error) {
	return s.repo.CreateConversation(user1, user2)
}

func (s *Service) SendMessage(ConvID, SenderID uint, content string) error {
	msg := &Message{
		ConversationID: ConvID,
		SenderID:       SenderID,
		Content:        content,
	}
	return s.repo.SaveMessage(msg)
}
