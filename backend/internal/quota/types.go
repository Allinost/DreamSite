package quota

import "time"

type Request struct {
	BaseURL     string
	Mode        string // key | account | auto
	APIKey      string
	SystemToken string
	UserID      string
}

type Snapshot struct {
	Source       string     `json:"source"` // key | account
	Remaining    float64    `json:"remaining"`
	Used         float64    `json:"used"`
	Granted      float64    `json:"granted"`
	Unlimited    bool       `json:"unlimited"`
	Currency     string     `json:"currency"`
	QuotaPerUnit float64    `json:"quotaPerUnit"`
	RawRemaining int64      `json:"rawRemaining"`
	RawUsed      int64      `json:"rawUsed"`
	RawGranted   int64      `json:"rawGranted"`
	ExpiresAt    *time.Time `json:"expiresAt,omitempty"`
	CheckedAt    time.Time  `json:"checkedAt"`
}
