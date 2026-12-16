package domain

import "time"

type Conversation struct {
	ID          int64     `json:"id"`
	PeerID      int64     `json:"peer_id"`
	Peer        string    `json:"peer"`
	PeerName    string    `json:"peer_name"`
	PeerGender  string    `json:"peer_gender"`
	UnreadCount int       `json:"unread_count"`
	CreatedAt   time.Time `json:"created_at"`
	Hidden      bool      `json:"hidden,omitempty"`
	Dismissed   bool      `json:"dismissed,omitempty"`
}
