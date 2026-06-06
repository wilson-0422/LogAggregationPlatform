package models

import "time"

type SearchQuery struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	QueryText    string    `json:"query_text"`
	ResultsCount int       `json:"results_count"`
	CreatedAt    time.Time `json:"created_at"`
}

type SearchRequest struct {
	Keyword  string `form:"keyword" json:"keyword" binding:"required"`
	LogLevel string `form:"log_level" json:"log_level"`
	SourceID int64  `form:"source_id" json:"source_id"`
	StartAt  string `form:"start_at" json:"start_at"`
	EndAt    string `form:"end_at" json:"end_at"`
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"page_size" json:"page_size"`
}

func (f *SearchRequest) Defaults() {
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