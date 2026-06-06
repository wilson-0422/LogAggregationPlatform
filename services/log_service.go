package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/logaggr/database"
	"github.com/logaggr/models"
)

type LogService struct{}

func NewLogService() *LogService {
	return &LogService{}
}

func (s *LogService) Ingest(req *models.LogIngestRequest) (*models.LogEntry, error) {
	logLevel := strings.ToUpper(req.LogLevel)
	if logLevel == "" {
		logLevel = "INFO"
	}

	var ts time.Time
	if req.Timestamp != "" {
		var err error
		ts, err = time.Parse("2006-01-02T15:04:05", req.Timestamp)
		if err != nil {
			ts, err = time.Parse("2006-01-02 15:04:05", req.Timestamp)
			if err != nil {
				ts = time.Now()
			}
		}
	} else {
		ts = time.Now()
	}

	result, err := database.DB.Exec(
		`INSERT INTO log_entries (source_id, log_level, message, metadata, timestamp, ingested_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		req.SourceID, logLevel, req.Message, req.Metadata, ts, time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("插入日志失败: %w", err)
	}

	id, _ := result.LastInsertId()

	return &models.LogEntry{
		ID:         id,
		SourceID:   req.SourceID,
		LogLevel:   logLevel,
		Message:    req.Message,
		Metadata:   req.Metadata,
		Timestamp:  ts,
		IngestedAt: time.Now(),
	}, nil
}

func (s *LogService) BatchIngest(sourceID int64, entries []models.LogIngestRequest) (int, error) {
	count := 0
	for _, entry := range entries {
		entry.SourceID = sourceID
		if _, err := s.Ingest(&entry); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (s *LogService) GetByID(id int64) (*models.LogEntry, error) {
	var entry models.LogEntry
	err := database.DB.QueryRow(
		`SELECT l.id, l.source_id, COALESCE(s.name, '未知'), l.log_level, l.message,
		        COALESCE(l.metadata,''), l.timestamp, l.ingested_at
		 FROM log_entries l
		 LEFT JOIN log_sources s ON l.source_id = s.id
		 WHERE l.id = ?`, id,
	).Scan(&entry.ID, &entry.SourceID, &entry.SourceName, &entry.LogLevel,
		&entry.Message, &entry.Metadata, &entry.Timestamp, &entry.IngestedAt)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (s *LogService) List(filter *models.LogFilter) (*models.PaginatedResult, error) {
	filter.Defaults()

	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if filter.SourceID > 0 {
		whereClauses = append(whereClauses, "l.source_id = ?")
		args = append(args, filter.SourceID)
	}
	if filter.LogLevel != "" {
		whereClauses = append(whereClauses, "l.log_level = ?")
		args = append(args, strings.ToUpper(filter.LogLevel))
	}
	if filter.Keyword != "" {
		whereClauses = append(whereClauses, "l.message LIKE ?")
		args = append(args, "%"+filter.Keyword+"%")
	}
	if filter.StartAt != "" {
		whereClauses = append(whereClauses, "l.timestamp >= ?")
		args = append(args, filter.StartAt)
	}
	if filter.EndAt != "" {
		whereClauses = append(whereClauses, "l.timestamp <= ?")
		args = append(args, filter.EndAt)
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM log_entries l WHERE %s", whereSQL)
	database.DB.QueryRow(countQuery, args...).Scan(&total)

	offset := (filter.Page - 1) * filter.PageSize
	dataQuery := fmt.Sprintf(
		`SELECT l.id, l.source_id, COALESCE(s.name, '未知'), l.log_level, l.message,
		        COALESCE(l.metadata,''), l.timestamp, l.ingested_at
		 FROM log_entries l
		 LEFT JOIN log_sources s ON l.source_id = s.id
		 WHERE %s
		 ORDER BY l.timestamp DESC, l.id DESC
		 LIMIT ? OFFSET ?`, whereSQL)

	dataArgs := append(args, filter.PageSize, offset)
	rows, err := database.DB.Query(dataQuery, dataArgs...)
	if err != nil {
		return nil, fmt.Errorf("查询日志失败: %w", err)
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

	totalPages := int(total) / filter.PageSize
	if int(total)%filter.PageSize > 0 {
		totalPages++
	}

	return &models.PaginatedResult{
		Data:       entries,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *LogService) Stats() (map[string]interface{}, error) {
	var totalLogs int64
	database.DB.QueryRow("SELECT COUNT(*) FROM log_entries").Scan(&totalLogs)

	var todayLogs int64
	database.DB.QueryRow(
		"SELECT COUNT(*) FROM log_entries WHERE date(timestamp) = date('now')",
	).Scan(&todayLogs)

	rows, err := database.DB.Query(
		"SELECT log_level, COUNT(*) as cnt FROM log_entries GROUP BY log_level",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	levelStats := make(map[string]int64)
	for rows.Next() {
		var level string
		var cnt int64
		rows.Scan(&level, &cnt)
		levelStats[level] = cnt
	}

	return map[string]interface{}{
		"total_logs": totalLogs,
		"today_logs": todayLogs,
		"level_stats": levelStats,
	}, nil
}

func (s *LogService) GetLevelDistribution() ([]map[string]interface{}, error) {
	rows, err := database.DB.Query(
		"SELECT log_level, COUNT(*) as cnt FROM log_entries GROUP BY log_level ORDER BY cnt DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var level string
		var cnt int64
		rows.Scan(&level, &cnt)
		result = append(result, map[string]interface{}{
			"level": level,
			"count": cnt,
		})
	}
	return result, nil
}

func (s *LogService) GetHourlyTrend(hours int) ([]map[string]interface{}, error) {
	if hours <= 0 {
		hours = 24
	}

	rows, err := database.DB.Query(
		`SELECT strftime('%Y-%m-%d %H:00', timestamp) as hour, COUNT(*) as cnt
		 FROM log_entries
		 WHERE timestamp >= datetime('now', ?)
		 GROUP BY hour ORDER BY hour`, fmt.Sprintf("-%d hours", hours),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var hour string
		var cnt int64
		rows.Scan(&hour, &cnt)
		result = append(result, map[string]interface{}{
			"hour":  hour,
			"count": cnt,
		})
	}
	return result, nil
}

func (s *LogService) GetSourceDistribution() ([]map[string]interface{}, error) {
	rows, err := database.DB.Query(
		`SELECT COALESCE(s.name, '未知') as name, COUNT(*) as cnt
		 FROM log_entries l
		 LEFT JOIN log_sources s ON l.source_id = s.id
		 GROUP BY l.source_id ORDER BY cnt DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var name string
		var cnt int64
		rows.Scan(&name, &cnt)
		result = append(result, map[string]interface{}{
			"source": name,
			"count":  cnt,
		})
	}
	return result, nil
}