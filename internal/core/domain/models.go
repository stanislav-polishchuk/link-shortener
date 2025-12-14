package domain

import "time"

// Link represents a shortened URL.
type Link struct {
	ID          int64     `json:"id,string"` // Use string tag for JS compatibility (safe for int64) or number if desired. keeping safe
	OriginalURL string    `json:"original_url"`
	ShortCode   string    `json:"short_code"`
	CreatedAt   time.Time `json:"created_at"`
}

// ClickEvent represents an analytics event for a link click.
type ClickEvent struct {
	ShortCode string    `json:"short_code"`
	Timestamp time.Time `json:"timestamp"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
}

// LinkStats represents aggregated statistics for a link.
type LinkStats struct {
	ShortCode string `json:"short_code"`
	Clicks    int64  `json:"clicks"`
}
