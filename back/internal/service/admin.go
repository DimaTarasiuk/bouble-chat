package service

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"chat.com/internal/domain"
	"chat.com/internal/repository"
)

var (
	ErrCannotModerate      = errors.New("cannot moderate this user")
	ErrAnnouncementInvalid = errors.New("invalid announcement")
	ErrFeedbackInvalid     = errors.New("invalid feedback")
	ErrAppVersionInvalid   = errors.New("invalid app version")
	ErrStatsDetailInvalid  = errors.New("invalid stats detail kind")
)

const (
	maxAnnouncementLen = 2000
	maxFeedbackLen     = 2000
)

type AdminService struct {
	users repository.UserRepo
	admin repository.AdminRepo

	mu         sync.RWMutex
	appVersion domain.AppVersion
}

func NewAdminService(users repository.UserRepo, admin repository.AdminRepo) *AdminService {
	s := &AdminService{users: users, admin: admin}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if v, err := admin.GetAppVersion(ctx); err == nil {
		s.appVersion = v
	}
	return s
}

func (s *AdminService) AppVersion() domain.AppVersion {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.appVersion
}

func (s *AdminService) AppUpdatePayload() map[string]any {
	v := s.AppVersion()
	if v.Build <= 0 || v.ApkURL == "" {
		return nil
	}
	return map[string]any{
		"build":   v.Build,
		"version": v.Version,
		"apk_url": v.ApkURL,
	}
}

func (s *AdminService) GetAppVersion(ctx context.Context) (domain.AppVersion, error) {
	v, err := s.admin.GetAppVersion(ctx)
	if err != nil {
		return domain.AppVersion{}, err
	}
	s.mu.Lock()
	s.appVersion = v
	s.mu.Unlock()
	return v, nil
}

func (s *AdminService) SetAppVersion(ctx context.Context, build int, version, apkURL string) (domain.AppVersion, error) {
	version = strings.TrimSpace(version)
	apkURL = strings.TrimSpace(apkURL)
	if build <= 0 || version == "" || apkURL == "" {
		return domain.AppVersion{}, ErrAppVersionInvalid
	}
	if u, err := url.ParseRequestURI(apkURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return domain.AppVersion{}, ErrAppVersionInvalid
	}
	v := domain.AppVersion{Build: build, Version: version, ApkURL: apkURL}
	if err := s.admin.SetAppVersion(ctx, v); err != nil {
		return domain.AppVersion{}, err
	}
	s.mu.Lock()
	s.appVersion = v
	s.mu.Unlock()
	return v, nil
}

func (s *AdminService) UserCard(ctx context.Context, username string) (domain.UserCard, error) {
	u, err := s.users.GetByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return domain.UserCard{}, err
	}
	chats, messages, err := s.admin.UserCounts(ctx, u.ID)
	if err != nil {
		return domain.UserCard{}, err
	}
	return domain.UserCard{
		User:          u,
		ChatsCount:    chats,
		MessagesCount: messages,
	}, nil
}

func (s *AdminService) moderationTarget(ctx context.Context, actorID int64, username string) (domain.User, error) {
	target, err := s.users.GetByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return domain.User{}, err
	}
	if target.ID == actorID || target.Role == domain.RoleHead {
		return domain.User{}, ErrCannotModerate
	}
	return target, nil
}

func (s *AdminService) Ban(ctx context.Context, actorID int64, username, reason string) (domain.User, error) {
	target, err := s.moderationTarget(ctx, actorID, username)
	if err != nil {
		return domain.User{}, err
	}
	if err := s.admin.Ban(ctx, target.ID, strings.TrimSpace(reason)); err != nil {
		return domain.User{}, err
	}
	return s.users.GetByID(ctx, target.ID)
}

func (s *AdminService) Unban(ctx context.Context, actorID int64, username string) (domain.User, error) {
	target, err := s.moderationTarget(ctx, actorID, username)
	if err != nil {
		return domain.User{}, err
	}
	if err := s.admin.Unban(ctx, target.ID); err != nil {
		return domain.User{}, err
	}
	return s.users.GetByID(ctx, target.ID)
}

func (s *AdminService) Kick(ctx context.Context, actorID int64, username string) (domain.User, error) {
	target, err := s.moderationTarget(ctx, actorID, username)
	if err != nil {
		return domain.User{}, err
	}
	if err := s.admin.RevokeSessions(ctx, target.ID); err != nil {
		return domain.User{}, err
	}
	return target, nil
}

func (s *AdminService) Stats(ctx context.Context, onlineUserIDs []int64, randomConnected []string) (domain.Stats, error) {
	return s.admin.Stats(ctx, onlineUserIDs, randomConnected)
}

func (s *AdminService) StatsDetail(ctx context.Context, kind, platform string, onlineUserIDs []int64, randomConnected []string) ([]domain.StatsPerson, error) {
	switch kind {
	case "online":
		return s.admin.UsersByIDs(ctx, onlineUserIDs)
	case "registrations_today":
		return s.admin.RegistrationsList(ctx, true, 200)
	case "registrations_total":
		return s.admin.RegistrationsList(ctx, false, 200)
	case "logins_today":
		return s.admin.LoginsTodayList(ctx, platform, 200)
	case "logins_platform", "logins_total":
		return s.admin.LoginsPlatformList(ctx, platform, 200)
	case "opens_today":
		return s.admin.OpensList(ctx, true, 200)
	case "opens_total":
		return s.admin.OpensList(ctx, false, 200)
	case "messages_today":
		return s.admin.TopMessagers(ctx, true, 50)
	case "messages_total":
		return s.admin.TopMessagers(ctx, false, 50)
	case "random_waiting":
		return s.admin.RandomWaitingList(ctx, randomConnected, 200)
	case "random_online", "random_total":
		return s.admin.RandomLiveList(ctx, randomConnected, 200)
	default:
		return nil, ErrStatsDetailInvalid
	}
}

const (
	registrationsDays  = 30
	registrationsLimit = 1000
)

func (s *AdminService) RecentRegistrations(ctx context.Context) ([]domain.Registration, error) {
	return s.admin.RecentRegistrations(ctx, registrationsDays, registrationsLimit)
}

func (s *AdminService) RecordOnline(ctx context.Context, count int) error {
	return s.admin.InsertOnlineSnapshot(ctx, count)
}

func (s *AdminService) CreateAnnouncement(ctx context.Context, actorID int64, text string) (domain.Announcement, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxAnnouncementLen {
		return domain.Announcement{}, ErrAnnouncementInvalid
	}
	return s.admin.CreateAnnouncement(ctx, actorID, text)
}

func (s *AdminService) ListAnnouncements(ctx context.Context) ([]domain.Announcement, error) {
	return s.admin.ListAnnouncements(ctx, 50)
}

func (s *AdminService) PendingAnnouncements(ctx context.Context, userID int64) ([]domain.Announcement, error) {
	return s.admin.PendingAnnouncements(ctx, userID)
}

func (s *AdminService) AckAnnouncement(ctx context.Context, userID, announcementID int64) error {
	return s.admin.AckAnnouncement(ctx, userID, announcementID)
}

func (s *AdminService) CreateFeedback(ctx context.Context, userID int64, text string) (domain.Feedback, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxFeedbackLen {
		return domain.Feedback{}, ErrFeedbackInvalid
	}
	return s.admin.CreateFeedback(ctx, userID, text)
}

func (s *AdminService) ListFeedback(ctx context.Context) ([]domain.Feedback, error) {
	return s.admin.ListFeedback(ctx, 200)
}

func (s *AdminService) UnreadFeedbackCount(ctx context.Context, userID int64) (int, error) {
	return s.admin.UnreadFeedbackCount(ctx, userID)
}

func (s *AdminService) MarkFeedbackRead(ctx context.Context, userID, lastID int64) error {
	return s.admin.MarkFeedbackRead(ctx, userID, lastID)
}

func (s *AdminService) FeedbackReaders(ctx context.Context) ([]int64, error) {
	return s.admin.HeadIDs(ctx)
}

