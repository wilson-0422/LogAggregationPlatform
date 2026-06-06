package models

import "time"

type LogEntry struct {
	ID         int64     `json:"id"`
	SourceID   int64     `json:"source_id"`
	LogLevel   string    `json:"log_level"`
	Message    string    `json:"message"`
	Metadata   string    `json:"metadata"`
	Timestamp  time.Time `json:"timestamp"`
	IngestedAt time.Time `json:"ingested_at"`
	SourceName string    `json:"source_name,omitempty"`
}

type LogIngestRequest struct {
	SourceID  int64  `json:"source_id" form:"source_id" binding:"required"`
	LogLevel  string `json:"log_level" form:"log_level"`
	Message   string `json:"message" form:"message" binding:"required"`
	Metadata  string `json:"metadata" form:"metadata"`
	Timestamp string `json:"timestamp" form:"timestamp"`
}

type LogBatchIngestRequest struct {
	SourceID int64              `json:"source_id" binding:"required"`
	Entries  []LogIngestRequest `json:"entries" binding:"required"`
}

type LogFilter struct {
	SourceID int64  `form:"source_id"`
	LogLevel string `form:"log_level"`
	Keyword  string `form:"keyword"`
	StartAt  string `form:"start_at"`
	EndAt    string `form:"end_at"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

func (f *LogFilter) Defaults() {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
}

type PaginatedResult struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}