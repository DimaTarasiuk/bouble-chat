package domain

import "time"

type Announcement struct {
	ID        int64     `json:"id"`
	Text      string    `json:"text"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type Feedback struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type CountTodayTotal struct {
	Today int `json:"today"`
	Total int `json:"total"`
}

type MessageStats struct {
	Today      int     `json:"today"`
	Total      int     `json:"total"`
	AvgDay     float64 `json:"avg_day"`
	AvgMonth   float64 `json:"avg_month"`
	BytesToday int64   `json:"bytes_today"`
	BytesTotal int64   `json:"bytes_total"`
}

type LoginsToday struct {
	Web         int `json:"web"`
	PWAIOS      int `json:"pwa-ios"`
	PWAAndroid  int `json:"pwa-android"`
	IOS         int `json:"ios"`
	Android     int `json:"android"`
	Windows     int `json:"windows"`
	Mac         int `json:"mac"`
}

type RandomLiveStats struct {
	Waiting   int `json:"waiting"`
	OnlineNow int `json:"online_now"`
	Total     int `json:"total"` // alias of online_now (waiting + active chatting)
}

type Stats struct {
	OnlineNow     int             `json:"online_now"`
	Registrations CountTodayTotal `json:"registrations"`
	Opens         CountTodayTotal `json:"opens"`
	LoginsToday   LoginsToday     `json:"logins_today"`
	LoginsTotal   LoginsToday     `json:"logins_total"`
	Messages      MessageStats    `json:"messages"`
	Random        RandomLiveStats `json:"random"`
}

// StatsPerson is a row in stats drill-down lists.
type StatsPerson struct {
	Username   string     `json:"username,omitempty"`
	Gender     string     `json:"gender"`
	CreatedAt  *time.Time `json:"created_at,omitempty"`
	LastSeen   *time.Time `json:"last_seen,omitempty"`
	Platform   string     `json:"platform,omitempty"`
	Messages   int        `json:"messages,omitempty"`
	Age        string     `json:"age,omitempty"`
	SeekGender string     `json:"seek_gender,omitempty"`
	SeekAge    string     `json:"seek_age,omitempty"`
	Status     string     `json:"status,omitempty"` // waiting | chatting | today
	Today      bool       `json:"today,omitempty"`
}

// ValidClientPlatforms are accepted values for presence ?platform=.
var ValidClientPlatforms = map[string]bool{
	"web":         true,
	"pwa-ios":     true,
	"pwa-android": true,
	"ios":         true,
	"android":     true,
	"windows":     true,
	"mac":         true,
}

func NormalizeClientPlatform(p string) string {
	if ValidClientPlatforms[p] {
		return p
	}
	return ""
}

type Registration struct {
	Username  string    `json:"username"`
	Gender    string    `json:"gender"`
	CreatedAt time.Time `json:"created_at"`
}

type UserCard struct {
	User
	Online        bool `json:"online"`
	ChatsCount    int  `json:"chats_count"`
	MessagesCount int  `json:"messages_count"`
}

// AppVersion is the latest Android APK clients should offer to install.
type AppVersion struct {
	Build   int    `json:"build"`
	Version string `json:"version"`
	ApkURL  string `json:"apk_url"`
}
