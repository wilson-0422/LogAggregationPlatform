package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/logaggr/database"
	"github.com/logaggr/models"
)

type SearchService struct{}

func NewSearchService() *SearchService {
	return &SearchService{}
}

func (s *SearchService) Search(req *models.SearchRequest, userID int64) (*models.PaginatedResult, error) {
	req.Defaults()

	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if req.Keyword != "" {
		whereClauses = append(whereClauses, "(l.message LIKE ? OR l.metadata LIKE ?)")
		kw := "%" + req.Keyword + "%"
		args = append(args, kw, kw)
	}
	if req.LogLevel != "" {
		whereClauses = append(whereClauses, "l.log_level = ?")
		args = append(args, strings.ToUpper(req.LogLevel))
	}
	if req.SourceID > 0 {
		whereClauses = append(whereClauses, "l.source_id = ?")
		args = append(args, req.SourceID)
	}
	if req.StartAt != "" {
		whereClauses = append(whereClauses, "l.timestamp >= ?")
		args = append(args, req.StartAt)
	}
	if req.EndAt != "" {
		whereClauses = append(whereClauses, "l.timestamp <= ?")
		args = append(args, req.EndAt)
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM log_entries l WHERE %s", whereSQL)
	database.DB.QueryRow(countQuery, args...).Scan(&total)

	offset := (req.Page - 1) * req.PageSize
	dataQuery := fmt.Sprintf(
		`SELECT l.id, l.source_id, COALESCE(s.name,'未知'), l.log_level, l.message,
		        COALESCE(l.metadata,''), l.timestamp, l.ingested_at
		 FROM log_entries l
		 LEFT JOIN log_sources s ON l.source_id = s.id
		 WHERE %s
		 ORDER BY l.timestamp DESC, l.id DESC
		 LIMIT ? OFFSET ?`, whereSQL)

	dataArgs := append(args, req.PageSize, offset)
	rows, err := database.DB.Query(dataQuery, dataArgs...)
	if err != nil {
		return nil, fmt.Errorf("搜索失败: %w", err)
	}
	defer rows.Close()

	var entries []models.LogEntry
	for rows.Next() {
		var e models.LogEntry
		if err := rows.Scan(&e.ID, &e.SourceID, &e.SourceName, &e.LogLevel,
			&e.Message, &e.Metadata, &e.Timestamp, &e.IngestedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	if entries == nil {
		entries = []models.LogEntry{}
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	s.saveSearchQuery(userID, req.Keyword, int(total))

	return &models.PaginatedResult{
		Data:       entries,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *SearchService) saveSearchQuery(userID int64, queryText string, resultsCount int) {
	database.DB.Exec(
		"INSERT INTO search_queries (user_id, query_text, results_count, created_at) VALUES (?, ?, ?, ?)",
		userID, queryText, resultsCount, time.Now(),
	)
}

func (s *SearchService) GetRecentSearches(userID int64, limit int) ([]models.SearchQuery, error) {
	if limit <= 0 {
		limit = 10
	}

	rows, err := database.DB.Query(
		`SELECT id, user_id, query_text, results_count, created_at
		 FROM search_queries WHERE user_id = ?
		 ORDER BY created_at DESC LIMIT ?`, userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var queries []models.SearchQuery
	for rows.Next() {
		var q models.SearchQuery
		rows.Scan(&q.ID, &q.UserID, &q.QueryText, &q.ResultsCount, &q.CreatedAt)
		queries = append(queries, q)
	}

	if queries == nil {
		queries = []models.SearchQuery{}
	}
	return queries, nil
}