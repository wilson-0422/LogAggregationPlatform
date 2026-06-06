package models

import "time"

type AlertRule struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	LogLevel      string    `json:"log_level"`
	Keyword       string    `json:"keyword"`
	SourceID      int64     `json:"source_id"`
	Threshold     int       `json:"threshold"`
	WindowMinutes int       `json:"window_minutes"`
	Status        string    `json:"status"`
	NotifyMethod  string    `json:"notify_method"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	SourceName    string    `json:"source_name,omitempty"`
	EventCount    int64     `json:"event_count,omitempty"`
}

type AlertRuleRequest struct {
	Name          string `form:"name" json:"name" binding:"required"`
	Description   string `form:"description" json:"description"`
	LogLevel      string `form:"log_level" json:"log_level"`
	Keyword       string `form:"keyword" json:"keyword"`
	SourceID      int64  `form:"source_id" json:"source_id"`
	Threshold     int    `form:"threshold" json:"threshold"`
	WindowMinutes int    `form:"window_minutes" json:"window_minutes"`
	NotifyMethod  string `form:"notify_method" json:"notify_method"`
	Status        string `form:"status" json:"status"`
}