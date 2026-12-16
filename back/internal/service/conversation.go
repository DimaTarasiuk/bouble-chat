package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"chat.com/internal/domain"
	"chat.com/internal/repository"
)

var (
	ErrCannotChatSelf = errors.New("cannot chat with yourself")
	ErrForbidden      = errors.New("forbidden")
	ErrEmptyText      = errors.New("text required")
	ErrTextTooLong    = errors.New("text too long")
	ErrEditExpired    = errors.New("edit window expired")
)

const (
	messageEditWindow = 10 * time.Minute
	maxMessageLen     = 1000
	defaultPageSize   = 50
	maxPageSize       = 200
)

func validateText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", ErrEmptyText
	}
	if utf8.RuneCountInString(text) > maxMessageLen {
		return "", ErrTextTooLong
	}
	return text, nil
}

func isAuthor(m domain.Message, userID int64) bool {
	return m.UserID != nil && *m.UserID == userID
}

type ConversationService struct {
	users repository.UserRepo
	convs repository.ConversationRepo
	msgs  repository.MessageRepo
}

func NewConversationService(users repository.UserRepo, convs repository.ConversationRepo, msgs repository.MessageRepo) *ConversationService {
	return &ConversationService{users: users, convs: convs, msgs: msgs}
}

func (s *ConversationService) SearchUsers(ctx context.Context, query string, excludeID int64) ([]domain.User, error) {
	query = strings.TrimSpace(query)
	browsePublic := query == "@"
	if strings.HasPrefix(query, "@") {
		query = strings.TrimSpace(strings.TrimPrefix(query, "@"))
	}
	query = strings.ReplaceAll(query, "%", "")
	query = strings.ReplaceAll(query, "_", "")
	if query == "" && !browsePublic {
		return []domain.User{}, nil
	}
	limit := 20
	if browsePublic {
		limit = 200
	}
	return s.users.Search(ctx, query, excludeID, limit)
}

func (s *ConversationService) List(ctx context.Context, userID int64) ([]domain.Conversation, error) {
	return s.convs.ListForUser(ctx, userID)
}

func (s *ConversationService) FindOrCreate(ctx context.Context, userID int64, peerUsername string) (domain.Conversation, error) {
	peerUsername = strings.TrimSpace(peerUsername)
	if peerUsername == "" {
		return domain.Conversation{}, repository.ErrNotFound
	}

	peer, err := s.users.GetByUsername(ctx, peerUsername)
	if err != nil {
		return domain.Conversation{}, err
	}
	if peer.ID == userID {
		return domain.Conversation{}, ErrCannotChatSelf
	}

	existing, err := s.convs.FindPair(ctx, userID, peer.ID)
	if err == nil {
		return s.stampInbox(ctx, userID, existing)
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return domain.Conversation{}, err
	}

	created, err := s.convs.Create(ctx, userID, peer.ID, peer.Username, peer.Gender)
	if err != nil {
		existing, findErr := s.convs.FindPair(ctx, userID, peer.ID)
		if findErr == nil {
			return s.stampInbox(ctx, userID, existing)
		}
		return domain.Conversation{}, err
	}
	created.PeerName = peer.PublicName()
	return s.stampInbox(ctx, userID, created)
}

func (s *ConversationService) stampInbox(ctx context.Context, userID int64, c domain.Conversation) (domain.Conversation, error) {
	hidden, dismissed, err := s.convs.InboxState(ctx, c.ID, userID)
	if err != nil {
		return domain.Conversation{}, err
	}
	c.Hidden = hidden
	c.Dismissed = dismissed
	return c, nil
}

func (s *ConversationService) Get(ctx context.Context, userID, convID int64) (domain.Conversation, error) {
	c, err := s.convs.GetByID(ctx, convID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Conversation{}, ErrForbidden
		}
		return domain.Conversation{}, err
	}
	return c, nil
}

func (s *ConversationService) Messages(ctx context.Context, userID, convID int64, beforeID *int64, limit int) ([]domain.Message, error) {
	if _, err := s.Get(ctx, userID, convID); err != nil {
		return nil, err
	}
	_, dismissed, err := s.convs.InboxState(ctx, convID, userID)
	if err != nil {
		return nil, err
	}
	if dismissed {
		return []domain.Message{}, nil
	}
	floor, err := s.convs.HistoryFloor(ctx, convID, userID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = defaultPageSize
	}
	limit = min(limit, maxPageSize)
	messages, err := s.msgs.ListPage(ctx, convID, beforeID, floor, limit)
	if err != nil {
		return nil, err
	}
	for i := range messages {
		if messages[i].ReplyTo != nil && messages[i].ReplyTo.ID <= floor {
			messages[i].ReplyTo = nil
		}
	}
	if beforeID == nil {
		_ = s.convs.MarkRead(ctx, convID, userID)
	}
	return messages, nil
}

func (s *ConversationService) MarkRead(ctx context.Context, userID, convID int64) error {
	if _, err := s.Get(ctx, userID, convID); err != nil {
		return err
	}
	return s.convs.MarkRead(ctx, convID, userID)
}

func (s *ConversationService) Send(ctx context.Context, userID int64, username string, convID int64, text string, replyToID *int64) (domain.Message, domain.Conversation, error) {
	text, err := validateText(text)
	if err != nil {
		return domain.Message{}, domain.Conversation{}, err
	}
	conv, err := s.Get(ctx, userID, convID)
	if err != nil {
		return domain.Message{}, domain.Conversation{}, err
	}
	if replyToID != nil {
		reply, replyConvID, err := s.msgs.GetByID(ctx, *replyToID)
		if err != nil {
			return domain.Message{}, domain.Conversation{}, err
		}
		if replyConvID != convID {
			return domain.Message{}, domain.Conversation{}, ErrForbidden
		}
		// Reply only to the other person's messages
		if isAuthor(reply, userID) {
			return domain.Message{}, domain.Conversation{}, ErrForbidden
		}
	}
	_, dismissed, err := s.convs.InboxState(ctx, convID, userID)
	if err != nil {
		return domain.Message{}, domain.Conversation{}, err
	}
	if dismissed {
		if err := s.convs.BumpHistoryFloor(ctx, convID, userID); err != nil {
			return domain.Message{}, domain.Conversation{}, err
		}
	}
	msg, err := s.msgs.Create(ctx, convID, userID, username, text, replyToID)
	if err != nil {
		return domain.Message{}, domain.Conversation{}, err
	}
	if dismissed {
		if err := s.convs.ClearDismissed(ctx, convID, userID); err != nil {
			return domain.Message{}, domain.Conversation{}, err
		}
	}
	_ = s.convs.MarkRead(ctx, convID, userID)
	return msg, conv, nil
}

func (s *ConversationService) EditMessage(ctx context.Context, userID, convID, msgID int64, text string) (domain.Message, error) {
	text, err := validateText(text)
	if err != nil {
		return domain.Message{}, err
	}
	if _, err := s.Get(ctx, userID, convID); err != nil {
		return domain.Message{}, err
	}

	msg, msgConvID, err := s.msgs.GetByID(ctx, msgID)
	if err != nil {
		return domain.Message{}, err
	}
	if msgConvID != convID {
		return domain.Message{}, ErrForbidden
	}
	if !isAuthor(msg, userID) {
		return domain.Message{}, ErrForbidden
	}
	if time.Since(msg.CreatedAt) > messageEditWindow {
		return domain.Message{}, ErrEditExpired
	}

	return s.msgs.UpdateText(ctx, msgID, text)
}
