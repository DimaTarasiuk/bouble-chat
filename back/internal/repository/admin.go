package repository

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"chat.com/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository struct {
	db *pgxpool.Pool
}

type AdminRepo interface {
	UserCounts(ctx context.Context, userID int64) (chats int, messages int, err error)
	Ban(ctx context.Context, userID int64, reason string) error
	Unban(ctx context.Context, userID int64) error
	RevokeSessions(ctx context.Context, userID int64) error

	Stats(ctx context.Context, onlineUserIDs []int64, randomConnected []string) (domain.Stats, error)
	UsersByIDs(ctx context.Context, ids []int64) ([]domain.StatsPerson, error)
	RegistrationsList(ctx context.Context, todayOnly bool, limit int) ([]domain.StatsPerson, error)
	LoginsTodayList(ctx context.Context, platform string, limit int) ([]domain.StatsPerson, error)
	LoginsPlatformList(ctx context.Context, platform string, limit int) ([]domain.StatsPerson, error)
	OpensList(ctx context.Context, todayOnly bool, limit int) ([]domain.StatsPerson, error)
	TopMessagers(ctx context.Context, todayOnly bool, limit int) ([]domain.StatsPerson, error)
	RandomWaitingList(ctx context.Context, connected []string, limit int) ([]domain.StatsPerson, error)
	RandomLiveList(ctx context.Context, connected []string, limit int) ([]domain.StatsPerson, error)
	RecentRegistrations(ctx context.Context, days, limit int) ([]domain.Registration, error)
	InsertOnlineSnapshot(ctx context.Context, count int) error

	CreateAnnouncement(ctx context.Context, createdBy int64, text string) (domain.Announcement, error)
	ListAnnouncements(ctx context.Context, limit int) ([]domain.Announcement, error)
	PendingAnnouncements(ctx context.Context, userID int64) ([]domain.Announcement, error)
	AckAnnouncement(ctx context.Context, userID, announcementID int64) error

	CreateFeedback(ctx context.Context, userID int64, text string) (domain.Feedback, error)
	ListFeedback(ctx context.Context, limit int) ([]domain.Feedback, error)
	UnreadFeedbackCount(ctx context.Context, userID int64) (int, error)
	MarkFeedbackRead(ctx context.Context, userID, lastID int64) error
	HeadIDs(ctx context.Context) ([]int64, error)

	GetAppVersion(ctx context.Context) (domain.AppVersion, error)
	SetAppVersion(ctx context.Context, v domain.AppVersion) error
}

func NewAdminRepository() *AdminRepository {
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Printf("failed to connect to db with: -> %v", err)
		os.Exit(1)
	}
	return &AdminRepository{db: pool}
}

func (r *AdminRepository) Close() {
	r.db.Close()
}

func (r *AdminRepository) UserCounts(ctx context.Context, userID int64) (int, int, error) {
	var chats, messages int
	err := r.db.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(*)::int FROM conversations WHERE initiator_id = $1 OR recipient_id = $1),
		  (SELECT COUNT(*)::int FROM messages WHERE user_id = $1)
	`, userID).Scan(&chats, &messages)
	return chats, messages, err
}

func (r *AdminRepository) Ban(ctx context.Context, userID int64, reason string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET banned_at = NOW(), ban_reason = $2, sessions_revoked_at = NOW()
		WHERE id = $1
	`, userID, reason)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *AdminRepository) Unban(ctx context.Context, userID int64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET banned_at = NULL, ban_reason = ''
		WHERE id = $1
	`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *AdminRepository) RevokeSessions(ctx context.Context, userID int64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users SET sessions_revoked_at = NOW() WHERE id = $1
	`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

const todayStartSQL = `(date_trunc('day', NOW() AT TIME ZONE 'Europe/Kyiv') AT TIME ZONE 'Europe/Kyiv')`

func (r *AdminRepository) Stats(ctx context.Context, onlineUserIDs []int64, randomConnected []string) (domain.Stats, error) {
	var s domain.Stats
	s.OnlineNow = len(onlineUserIDs)
	if randomConnected == nil {
		randomConnected = []string{}
	}

	err := r.db.QueryRow(ctx, `
		SELECT
		  COUNT(*)::int,
		  COUNT(*) FILTER (WHERE created_at >= `+todayStartSQL+`)::int
		FROM users
	`).Scan(&s.Registrations.Total, &s.Registrations.Today)
	if err != nil {
		return domain.Stats{}, err
	}

	err = r.db.QueryRow(ctx, `
		SELECT
		  COUNT(*) FILTER (WHERE created_at >= `+todayStartSQL+`)::int,
		  COUNT(*)::int,
		  COALESCE(
		    ROUND(
		      (COUNT(*)::numeric) / GREATEST(
		        1,
		        ((CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv')::date
		          - (MIN(created_at) AT TIME ZONE 'Europe/Kyiv')::date
		          + 1)
		      ),
		      1
		    ),
		    0
		  )::float8,
		  COALESCE(
		    ROUND(
		      (COUNT(*)::numeric) / GREATEST(
		        1,
		        (
		          (EXTRACT(YEAR FROM (CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv'))::int * 12
		            + EXTRACT(MONTH FROM (CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv'))::int)
		          - (EXTRACT(YEAR FROM (MIN(created_at) AT TIME ZONE 'Europe/Kyiv'))::int * 12
		            + EXTRACT(MONTH FROM (MIN(created_at) AT TIME ZONE 'Europe/Kyiv'))::int)
		          + 1
		        )
		      ),
		      1
		    ),
		    0
		  )::float8,
		  COALESCE(SUM(
		    CASE WHEN created_at >= `+todayStartSQL+`
		      THEN octet_length(COALESCE(message_content, ''))
		      ELSE 0
		    END
		  ), 0)::bigint,
		  COALESCE(SUM(octet_length(COALESCE(message_content, ''))), 0)::bigint
		FROM messages
	`).Scan(
		&s.Messages.Today, &s.Messages.Total,
		&s.Messages.AvgDay, &s.Messages.AvgMonth,
		&s.Messages.BytesToday, &s.Messages.BytesTotal,
	)
	if err != nil {
		return domain.Stats{}, err
	}

	if err := r.fillPlatformLogins(ctx, &s.LoginsToday, true); err != nil {
		return domain.Stats{}, err
	}
	if err := r.fillPlatformLogins(ctx, &s.LoginsTotal, false); err != nil {
		return domain.Stats{}, err
	}

	err = r.db.QueryRow(ctx, `
		SELECT
		  COUNT(*) FILTER (WHERE opened_at >= `+todayStartSQL+`)::int,
		  COUNT(*)::int
		FROM user_app_opens
	`).Scan(&s.Opens.Today, &s.Opens.Total)
	if err != nil {
		return domain.Stats{}, err
	}

	var chatting int
	err = r.db.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(*)::int FROM random.queue
		   WHERE guest_id::text = ANY($1::text[])),
		  (SELECT COUNT(*)::int FROM (
		     SELECT guest_a::text AS id FROM random.sessions WHERE status = 'active'
		     UNION
		     SELECT guest_b::text FROM random.sessions WHERE status = 'active'
		   ) chatting
		   WHERE id = ANY($1::text[]))
	`, randomConnected).Scan(&s.Random.Waiting, &chatting)
	if err != nil {
		return domain.Stats{}, err
	}
	s.Random.OnlineNow = s.Random.Waiting + chatting
	s.Random.Total = s.Random.OnlineNow
	return s, nil
}

func (r *AdminRepository) fillPlatformLogins(ctx context.Context, dest *domain.LoginsToday, todayOnly bool) error {
	var rows pgx.Rows
	var err error
	if todayOnly {
		rows, err = r.db.Query(ctx, `
			SELECT platform, COUNT(DISTINCT user_id)::int
			FROM user_platform_days
			WHERE day = (CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv')::date
			GROUP BY platform
		`)
	} else {
		rows, err = r.db.Query(ctx, `
			SELECT platform, COUNT(DISTINCT user_id)::int
			FROM user_platform_days
			GROUP BY platform
		`)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var platform string
		var count int
		if err := rows.Scan(&platform, &count); err != nil {
			return err
		}
		switch platform {
		case "web":
			dest.Web = count
		case "pwa-ios":
			dest.PWAIOS = count
		case "pwa-android":
			dest.PWAAndroid = count
		case "ios":
			dest.IOS = count
		case "android":
			dest.Android = count
		case "windows":
			dest.Windows = count
		case "mac":
			dest.Mac = count
		}
	}
	return rows.Err()
}

func scanRandomGuestRow(rows pgx.Rows, status string) (domain.StatsPerson, error) {
	var p domain.StatsPerson
	var ageMin, ageMax, seekAgeMin, seekAgeMax int
	if err := rows.Scan(
		&p.Gender, &ageMin, &ageMax,
		&p.SeekGender, &seekAgeMin, &seekAgeMax,
	); err != nil {
		return domain.StatsPerson{}, err
	}
	p.Age = domain.FormatAgeBand(ageMin, ageMax)
	p.SeekAge = domain.FormatAgeBand(seekAgeMin, seekAgeMax)
	p.Status = status
	return p, nil
}

func (r *AdminRepository) RandomWaitingList(ctx context.Context, connected []string, limit int) ([]domain.StatsPerson, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	if connected == nil {
		connected = []string{}
	}
	rows, err := r.db.Query(ctx, `
		SELECT g.gender, g.age_min, g.age_max, g.seek_gender, g.seek_age_min, g.seek_age_max
		FROM random.queue q
		JOIN random.guests g ON g.id = q.guest_id
		WHERE q.guest_id::text = ANY($1::text[])
		ORDER BY q.created_at
		LIMIT $2
	`, connected, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0)
	for rows.Next() {
		p, err := scanRandomGuestRow(rows, "waiting")
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *AdminRepository) RandomLiveList(ctx context.Context, connected []string, limit int) ([]domain.StatsPerson, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	if connected == nil {
		connected = []string{}
	}
	rows, err := r.db.Query(ctx, `
		SELECT gender, age_min, age_max, seek_gender, seek_age_min, seek_age_max, status
		FROM (
		  SELECT g.gender, g.age_min, g.age_max, g.seek_gender, g.seek_age_min, g.seek_age_max,
		         'waiting'::text AS status, q.created_at AS sort_at
		  FROM random.queue q
		  JOIN random.guests g ON g.id = q.guest_id
		  WHERE q.guest_id::text = ANY($1::text[])
		  UNION ALL
		  SELECT g.gender, g.age_min, g.age_max, g.seek_gender, g.seek_age_min, g.seek_age_max,
		         'chatting'::text AS status, s.created_at AS sort_at
		  FROM random.sessions s
		  JOIN random.guests g ON g.id IN (s.guest_a, s.guest_b)
		  WHERE s.status = 'active'
		    AND g.id::text = ANY($1::text[])
		) live
		ORDER BY status DESC, sort_at
		LIMIT $2
	`, connected, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0)
	for rows.Next() {
		var p domain.StatsPerson
		var ageMin, ageMax, seekAgeMin, seekAgeMax int
		if err := rows.Scan(
			&p.Gender, &ageMin, &ageMax,
			&p.SeekGender, &seekAgeMin, &seekAgeMax,
			&p.Status,
		); err != nil {
			return nil, err
		}
		p.Age = domain.FormatAgeBand(ageMin, ageMax)
		p.SeekAge = domain.FormatAgeBand(seekAgeMin, seekAgeMax)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *AdminRepository) UsersByIDs(ctx context.Context, ids []int64) ([]domain.StatsPerson, error) {
	if len(ids) == 0 {
		return []domain.StatsPerson{}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT username, gender, last_seen_at
		FROM users
		WHERE id = ANY($1)
		ORDER BY username
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0, len(ids))
	for rows.Next() {
		var p domain.StatsPerson
		if err := rows.Scan(&p.Username, &p.Gender, &p.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *AdminRepository) RegistrationsList(ctx context.Context, todayOnly bool, limit int) ([]domain.StatsPerson, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	q := `
		SELECT username, gender, created_at
		FROM users
	`
	if todayOnly {
		q += ` WHERE created_at >= ` + todayStartSQL
	}
	q += `
		ORDER BY created_at DESC
		LIMIT $1
	`
	rows, err := r.db.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0)
	for rows.Next() {
		var p domain.StatsPerson
		var created time.Time
		if err := rows.Scan(&p.Username, &p.Gender, &created); err != nil {
			return nil, err
		}
		p.CreatedAt = &created
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *AdminRepository) LoginsTodayList(ctx context.Context, platform string, limit int) ([]domain.StatsPerson, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	platform = domain.NormalizeClientPlatform(platform)
	var rows pgx.Rows
	var err error
	if platform != "" {
		rows, err = r.db.Query(ctx, `
			SELECT u.username, u.gender, d.platform
			FROM user_platform_days d
			JOIN users u ON u.id = d.user_id
			WHERE d.day = (CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv')::date
			  AND d.platform = $1
			ORDER BY u.username
			LIMIT $2
		`, platform, limit)
	} else {
		rows, err = r.db.Query(ctx, `
			SELECT u.username, u.gender, d.platform
			FROM user_platform_days d
			JOIN users u ON u.id = d.user_id
			WHERE d.day = (CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv')::date
			ORDER BY d.platform, u.username
			LIMIT $1
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0)
	for rows.Next() {
		var p domain.StatsPerson
		if err := rows.Scan(&p.Username, &p.Gender, &p.Platform); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// LoginsPlatformList returns distinct users who ever used the platform; Today marks Kyiv-today.
func (r *AdminRepository) LoginsPlatformList(ctx context.Context, platform string, limit int) ([]domain.StatsPerson, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	platform = domain.NormalizeClientPlatform(platform)
	if platform == "" {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT u.username, u.gender, $1::text,
		       BOOL_OR(d.day = (CURRENT_TIMESTAMP AT TIME ZONE 'Europe/Kyiv')::date) AS is_today
		FROM user_platform_days d
		JOIN users u ON u.id = d.user_id
		WHERE d.platform = $1
		GROUP BY u.id, u.username, u.gender
		ORDER BY is_today DESC, u.username
		LIMIT $2
	`, platform, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0)
	for rows.Next() {
		var p domain.StatsPerson
		if err := rows.Scan(&p.Username, &p.Gender, &p.Platform, &p.Today); err != nil {
			return nil, err
		}
		if p.Today {
			p.Status = "today"
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *AdminRepository) OpensList(ctx context.Context, todayOnly bool, limit int) ([]domain.StatsPerson, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	q := `
		SELECT u.username, u.gender, o.platform, o.opened_at
		FROM user_app_opens o
		JOIN users u ON u.id = o.user_id
	`
	if todayOnly {
		q += ` WHERE o.opened_at >= ` + todayStartSQL
	}
	q += `
		ORDER BY o.opened_at DESC
		LIMIT $1
	`
	rows, err := r.db.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0)
	for rows.Next() {
		var p domain.StatsPerson
		var opened time.Time
		if err := rows.Scan(&p.Username, &p.Gender, &p.Platform, &opened); err != nil {
			return nil, err
		}
		p.CreatedAt = &opened
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *AdminRepository) TopMessagers(ctx context.Context, todayOnly bool, limit int) ([]domain.StatsPerson, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	q := `
		SELECT u.username, u.gender, COUNT(*)::int
		FROM messages m
		JOIN users u ON u.id = m.user_id
	`
	if todayOnly {
		q += ` WHERE m.created_at >= ` + todayStartSQL
	}
	q += `
		GROUP BY u.id, u.username, u.gender
		ORDER BY 3 DESC, u.username
		LIMIT $1
	`
	rows, err := r.db.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.StatsPerson, 0)
	for rows.Next() {
		var p domain.StatsPerson
		if err := rows.Scan(&p.Username, &p.Gender, &p.Messages); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *AdminRepository) RecentRegistrations(ctx context.Context, days, limit int) ([]domain.Registration, error) {
	rows, err := r.db.Query(ctx, `
		SELECT username, gender, created_at
		FROM users
		WHERE created_at >= NOW() - make_interval(days => $1)
		ORDER BY created_at DESC
		LIMIT $2
	`, days, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Registration, 0)
	for rows.Next() {
		var reg domain.Registration
		if err := rows.Scan(&reg.Username, &reg.Gender, &reg.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, reg)
	}
	return out, rows.Err()
}

func (r *AdminRepository) InsertOnlineSnapshot(ctx context.Context, count int) error {
	if _, err := r.db.Exec(ctx, `
		INSERT INTO online_snapshots (taken_at, online_count)
		VALUES (NOW(), $1)
		ON CONFLICT (taken_at) DO NOTHING
	`, count); err != nil {
		return err
	}
	_, err := r.db.Exec(ctx, `
		DELETE FROM online_snapshots WHERE taken_at < NOW() - INTERVAL '30 days'
	`)
	return err
}

func (r *AdminRepository) CreateAnnouncement(ctx context.Context, createdBy int64, text string) (domain.Announcement, error) {
	var a domain.Announcement
	err := r.db.QueryRow(ctx, `
		WITH inserted AS (
			INSERT INTO announcements (text, created_by)
			VALUES ($2, $1)
			RETURNING id, text, created_by, created_at
		), acked AS (
			UPDATE users
			SET last_announcement_id = GREATEST(last_announcement_id, (SELECT id FROM inserted))
			WHERE id = $1
		)
		SELECT i.id, i.text, COALESCE(u.username, ''), i.created_at
		FROM inserted i
		LEFT JOIN users u ON u.id = i.created_by
	`, createdBy, text).Scan(&a.ID, &a.Text, &a.CreatedBy, &a.CreatedAt)
	return a, err
}

func (r *AdminRepository) ListAnnouncements(ctx context.Context, limit int) ([]domain.Announcement, error) {
	return r.queryAnnouncements(ctx, `
		SELECT a.id, a.text, COALESCE(u.username, ''), a.created_at
		FROM announcements a
		LEFT JOIN users u ON u.id = a.created_by
		ORDER BY a.id DESC
		LIMIT $1
	`, limit)
}

func (r *AdminRepository) PendingAnnouncements(ctx context.Context, userID int64) ([]domain.Announcement, error) {
	return r.queryAnnouncements(ctx, `
		SELECT a.id, a.text, COALESCE(c.username, ''), a.created_at
		FROM announcements a
		JOIN users me ON me.id = $1
		LEFT JOIN users c ON c.id = a.created_by
		WHERE a.id > me.last_announcement_id
		ORDER BY a.id
	`, userID)
}

func (r *AdminRepository) AckAnnouncement(ctx context.Context, userID, announcementID int64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET last_announcement_id = GREATEST(last_announcement_id, $2)
		WHERE id = $1
		  AND EXISTS (SELECT 1 FROM announcements WHERE id = $2)
	`, userID, announcementID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *AdminRepository) queryAnnouncements(ctx context.Context, q string, args ...any) ([]domain.Announcement, error) {
	list := make([]domain.Announcement, 0)
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return list, nil
		}
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var a domain.Announcement
		if err := rows.Scan(&a.ID, &a.Text, &a.CreatedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *AdminRepository) CreateFeedback(ctx context.Context, userID int64, text string) (domain.Feedback, error) {
	var f domain.Feedback
	err := r.db.QueryRow(ctx, `
		WITH inserted AS (
			INSERT INTO feedback (user_id, text)
			VALUES ($1, $2)
			RETURNING id, user_id, text, created_at
		)
		SELECT i.id, COALESCE(u.username, ''), i.text, i.created_at
		FROM inserted i
		LEFT JOIN users u ON u.id = i.user_id
	`, userID, text).Scan(&f.ID, &f.Username, &f.Text, &f.CreatedAt)
	return f, err
}

func (r *AdminRepository) ListFeedback(ctx context.Context, limit int) ([]domain.Feedback, error) {
	list := make([]domain.Feedback, 0)
	rows, err := r.db.Query(ctx, `
		SELECT f.id, COALESCE(u.username, ''), f.text, f.created_at
		FROM feedback f
		LEFT JOIN users u ON u.id = f.user_id
		ORDER BY f.id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var f domain.Feedback
		if err := rows.Scan(&f.ID, &f.Username, &f.Text, &f.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, rows.Err()
}

func (r *AdminRepository) UnreadFeedbackCount(ctx context.Context, userID int64) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM feedback f
		JOIN users me ON me.id = $1
		WHERE f.id > me.last_feedback_id
	`, userID).Scan(&n)
	return n, err
}

func (r *AdminRepository) MarkFeedbackRead(ctx context.Context, userID, lastID int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET last_feedback_id = GREATEST(last_feedback_id, LEAST($2, (SELECT COALESCE(MAX(id), 0) FROM feedback)))
		WHERE id = $1
	`, userID, lastID)
	return err
}

func (r *AdminRepository) HeadIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.db.Query(ctx, `SELECT id FROM users WHERE role = $1`, domain.RoleHead)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *AdminRepository) GetAppVersion(ctx context.Context) (domain.AppVersion, error) {
	var v domain.AppVersion
	err := r.db.QueryRow(ctx, `
		SELECT build, version, apk_url FROM app_version WHERE id = 1
	`).Scan(&v.Build, &v.Version, &v.ApkURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AppVersion{}, nil
	}
	return v, err
}

func (r *AdminRepository) SetAppVersion(ctx context.Context, v domain.AppVersion) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO app_version (id, build, version, apk_url, updated_at)
		VALUES (1, $1, $2, $3, NOW())
		ON CONFLICT (id) DO UPDATE SET
			build = EXCLUDED.build,
			version = EXCLUDED.version,
			apk_url = EXCLUDED.apk_url,
			updated_at = NOW()
	`, v.Build, v.Version, v.ApkURL)
	return err
}
