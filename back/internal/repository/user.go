package repository

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"chat.com/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrUsernameTaken = errors.New("username taken")
	ErrConflict      = errors.New("conflict")
)

type UserRepository struct {
	db *pgxpool.Pool
}

type ProfileUpdate struct {
	Username      string
	FirstName     string
	LastName      string
	BirthDate     *time.Time
	Gender        string
	DisplayName   *string
	ProfilePublic *bool
}

type UserRepo interface {
	Create(ctx context.Context, username, passwordHash, gender string) (domain.User, error)
	GetByID(ctx context.Context, id int64) (domain.User, error)
	GetByUsername(ctx context.Context, username string) (domain.User, error)
	Search(ctx context.Context, query string, excludeID int64, limit int) ([]domain.User, error)
	ListAll(ctx context.Context) ([]domain.User, error)
	UpdateRole(ctx context.Context, username, role string) (domain.User, error)
	UpdateProfile(ctx context.Context, userID int64, patch ProfileUpdate) (domain.User, error)
	TouchLastSeen(ctx context.Context, id int64) error
	RecordPlatformDay(ctx context.Context, id int64, platform string) error
	RecordAppOpen(ctx context.Context, id int64, platform string) error
	GetAuthState(ctx context.Context, id int64) (domain.AuthState, error)
	HiddenCode(ctx context.Context, userID int64) (string, string, error)
	SetHiddenCode(ctx context.Context, userID int64, code, hash string) (bool, error)
}

func NewUserRepository() *UserRepository {
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Printf("failed to connect to db with: -> %v", err)
		os.Exit(1)
	}

	return &UserRepository{
		db: pool,
	}
}

func (r *UserRepository) Close() {
	r.db.Close()
}

const userReturning = `id, username, role, first_name, last_name, birth_date, gender, display_name, profile_public, last_seen_at, banned_at, ban_reason, password_hash, created_at`

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	var birth *time.Time
	err := row.Scan(
		&u.ID, &u.Username, &u.Role,
		&u.FirstName, &u.LastName, &birth, &u.Gender, &u.DisplayName, &u.ProfilePublic, &u.LastSeen,
		&u.BannedAt, &u.BanReason,
		&u.PassHash, &u.CreatedAt,
	)
	if err != nil {
		return domain.User{}, err
	}
	if birth != nil {
		s := birth.Format("2006-01-02")
		u.BirthDate = &s
	}
	return u, nil
}

const newUserAnnouncements = 3

func (r *UserRepository) Create(ctx context.Context, username, passwordHash, gender string) (domain.User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		INSERT INTO users (username, password_hash, gender, last_announcement_id)
		VALUES ($1, $2, $3, COALESCE(
			(SELECT id FROM announcements ORDER BY id DESC OFFSET $4 LIMIT 1),
			0
		))
		RETURNING `+userReturning+`
	`, username, passwordHash, gender, newUserAnnouncements))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, ErrUsernameTaken
		}
		log.Printf("Failed to create user with err -> %v", err)
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		SELECT `+userReturning+`
		FROM users
		WHERE id = $1
	`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, ErrNotFound
		}
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (domain.User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		SELECT `+userReturning+`
		FROM users
		WHERE username = $1
	`, username))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, ErrNotFound
		}
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepository) Search(ctx context.Context, query string, excludeID int64, limit int) ([]domain.User, error) {
	users := make([]domain.User, 0)
	rows, err := r.db.Query(ctx, `
		SELECT id, username, role, gender, display_name, created_at
		FROM users
		WHERE id <> $2
		  AND profile_public = TRUE
		  AND username ILIKE $1
		ORDER BY username
		LIMIT $3
	`, query+"%", excludeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.Gender, &u.DisplayName, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepository) ListAll(ctx context.Context) ([]domain.User, error) {
	users := make([]domain.User, 0)
	rows, err := r.db.Query(ctx, `
		SELECT id, username, role, gender, last_seen_at, banned_at, created_at
		FROM users
		ORDER BY username
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.Gender, &u.LastSeen, &u.BannedAt, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepository) UpdateRole(ctx context.Context, username, role string) (domain.User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		UPDATE users
		SET role = $2
		WHERE username = $1
		RETURNING `+userReturning+`
	`, username, role))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, ErrNotFound
		}
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, userID int64, patch ProfileUpdate) (domain.User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, `
		UPDATE users
		SET username = $2,
		    first_name = $3,
		    last_name = $4,
		    birth_date = $5,
		    gender = $6,
		    profile_public = COALESCE($7, profile_public),
		    display_name = COALESCE($8, display_name)
		WHERE id = $1
		RETURNING `+userReturning+`
	`, userID, patch.Username, patch.FirstName, patch.LastName, patch.BirthDate, patch.Gender, patch.ProfilePublic, patch.DisplayName))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, ErrUsernameTaken
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, ErrNotFound
		}
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepository) GetAuthState(ctx context.Context, id int64) (domain.AuthState, error) {
	var s domain.AuthState
	err := r.db.QueryRow(ctx, `
		SELECT username, role, banned_at, sessions_revoked_at
		FROM users
		WHERE id = $1
	`, id).Scan(&s.Username, &s.Role, &s.BannedAt, &s.SessionsRevokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.AuthState{}, ErrNotFound
		}
		return domain.AuthState{}, err
	}
	return s, nil
}

func (r *UserRepository) TouchLastSeen(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET last_seen_at = NOW()
		WHERE id = $1
	`, id)
	return err
}

const kyivTodaySQL = `(CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv')::date`

func (r *UserRepository) RecordPlatformDay(ctx context.Context, id int64, platform string) error {
	platform = domain.NormalizeClientPlatform(platform)
	if platform == "" {
		return nil
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_platform_days (user_id, day, platform)
		VALUES ($1, `+kyivTodaySQL+`, $2)
		ON CONFLICT (user_id, day, platform) DO NOTHING
	`, id, platform)
	return err
}

func (r *UserRepository) RecordAppOpen(ctx context.Context, id int64, platform string) error {
	platform = domain.NormalizeClientPlatform(platform)
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_app_opens (user_id, platform, opened_at)
		VALUES ($1, $2, NOW())
	`, id, platform)
	return err
}

func (r *UserRepository) HiddenCode(ctx context.Context, userID int64) (string, string, error) {
	var code, hash string
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(hidden_code, ''), COALESCE(hidden_code_hash, '')
		FROM users
		WHERE id = $1
	`, userID).Scan(&code, &hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrNotFound
		}
		return "", "", err
	}
	return code, hash, nil
}

func (r *UserRepository) SetHiddenCode(ctx context.Context, userID int64, code, hash string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET hidden_code = $2, hidden_code_hash = $3
		WHERE id = $1 AND hidden_code_hash IS NULL
	`, userID, code, hash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
