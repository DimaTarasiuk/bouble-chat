package domain

import (
	"strings"
	"time"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
	RoleHead  = "head"
)

const (
	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"
)

type User struct {
	ID            int64      `json:"id"`
	Username      string     `json:"username"`
	Role          string     `json:"role"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	BirthDate     *string    `json:"birth_date"`
	Gender        string     `json:"gender"`
	DisplayName   string     `json:"display_name"`
	ProfilePublic bool       `json:"profile_public"`
	LastSeen      *time.Time `json:"last_seen"`
	BannedAt      *time.Time `json:"banned_at"`
	BanReason     string     `json:"ban_reason"`
	PassHash      string     `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
}

type AuthState struct {
	Username          string
	Role              string
	BannedAt          *time.Time
	SessionsRevokedAt *time.Time
}

func IsStaff(role string) bool {
	return role == RoleAdmin || role == RoleHead
}

func (u User) PublicName() string {
	name := strings.TrimSpace(u.DisplayName)
	if name == "" {
		return u.Username
	}
	return name
}

func ValidGender(g string) bool {
	switch g {
	case "", GenderMale, GenderFemale, GenderOther:
		return true
	default:
		return false
	}
}
