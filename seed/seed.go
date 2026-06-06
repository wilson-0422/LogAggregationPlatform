package seed

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/logaggr/config"
	"github.com/logaggr/database"
	"golang.org/x/crypto/bcrypt"
)

func Run(cfg *config.Config) {
	seedAdmin(cfg)
	seedSources()
	seedLogEntries()
	seedAlertRules()
	seedRetentionPolicies()
	log.Println("seed data initialized successfully")
}

func seedAdmin(cfg *config.Config) {
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", cfg.AdminUser).Scan(&count)
	if count > 0 {
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPass), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("failed to hash admin password: %v", err)
		return
	}

	database.DB.Exec(
		"INSERT INTO users (username, password, role, created_at) VALUES (?, ?, ?, ?)",
		cfg.AdminUser, string(hashedPassword), "admin", time.Now(),
	)

	userPassword, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	database.DB.Exec(
		"INSERT INTO users (username, password, role, created_at) VALUES (?, ?, ?, ?)",
		"user", string(userPassword), "user", time.Now(),
	)
}

func seedSources() {
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM log_sources").Scan(&count)
	if count > 0 {
		return
	}

	sources := []struct {
		Name        string
		SourceType  string
		Endpoint    string
		Description string
	}{
		{"Web应用服务器", "application", "http://web-app:8080/logs", "Web应用服务器日志"},
		{"API网关", "gateway", "http://api-gateway:8081/logs", "API网关访问日志"},
		{"数据库服务", "database", "http://db-service:5432/logs", "数据库慢查询和错误日志"},
		{"消息队列", "middleware", "http://mq-service:5672/logs", "消息队列消费日志"},
		{"认证服务", "security", "http://auth-service:8083/logs", "认证和授权日志"},
		{"定时任务", "scheduler", "http://scheduler:8084/logs", "定时任务执行日志"},
		{"监控系统", "monitoring", "http://monitor:9090/logs", "系统监控采集日志"},
	}

	for _, s := range sources {
		database.DB.Exec(
			`INSERT INTO log_sources (name, source_type, endpoint, description, status, created_at, updated_at)
			 VALUES (?, ?, ?, ?, 'active', ?, ?)`,
			s.Name, s.SourceType, s.Endpoint, s.Description, time.Now(), time.Now(),
		)
	}
}

func seedLogEntries() {
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM log_entries").Scan(&count)
	if count > 100 {
		return
	}

	levels := []string{"DEBUG", "INFO", "WARN", "ERROR", "FATAL"}
	messages := map[string][]string{
		"DEBUG": {
			"变量赋值完成: userId=%d",
			"SQL查询耗时: %dms",
			"缓存命中: key=%s",
			"请求参数解析完成",
			"线程池状态: active=%d, idle=%d",
		},
		"INFO": {
			"用户登录成功: username=%s",
			"订单创建成功: orderId=%s",
			"支付完成: amount=%.2f",
			"文件上传成功: size=%dKB",
			"定时任务执行完成: taskName=%s",
			"服务健康检查通过",
			"配置刷新成功",
		},
		"WARN": {
			"连接池使用率超过80%%: current=%d, max=%d",
			"响应时间超过阈值: %dms",
			"磁盘使用率超过70%%: usage=%.1f%%",
			"重试次数达到上限: retryCount=%d",
			"API调用频率接近限制: rate=%.2f",
		},
		"ERROR": {
			"数据库连接失败: %s",
			"远程服务调用异常: service=%s, code=%d",
			"数据校验失败: field=%s, value=%v",
			"文件写入失败: path=%s, err=%v",
			"认证失败: token过期",
			"内存溢出风险: heapUsage=%dMB",
		},
		"FATAL": {
			"系统启动失败: %s",
			"关键配置缺失: configKey=%s",
			"数据损坏恢复失败: table=%s",
		},
	}

	usernames := []string{"张三", "李四", "王五", "赵六", "admin"}
	services := []string{"user-service", "order-service", "payment-service", "notification-service"}
	fields := []string{"username", "email", "phone", "address"}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < 200; i++ {
		level := levels[rng.Intn(len(levels))]
		msgs := messages[level]
		msg := msgs[rng.Intn(len(msgs))]

		msg = fmt.Sprintf(msg,
			usernames[rng.Intn(len(usernames))],
			rng.Intn(1000),
			rng.Float64()*100,
			rng.Intn(1024),
			services[rng.Intn(len(services))],
			fields[rng.Intn(len(fields))],
			rng.Intn(500),
		)

		sourceID := int64(rng.Intn(7) + 1)
		ts := time.Now().Add(-time.Duration(rng.Intn(72)) * time.Hour)
		metadata := fmt.Sprintf(`{"ip":"192.168.%d.%d","userAgent":"Mozilla/5.0","traceId":"%s"}`,
			rng.Intn(255), rng.Intn(255), fmt.Sprintf("trace-%d", rng.Intn(10000)))

		database.DB.Exec(
			`INSERT INTO log_entries (source_id, log_level, message, metadata, timestamp, ingested_at)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			sourceID, level, msg, metadata, ts, time.Now(),
		)
	}
}

func seedAlertRules() {
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM alert_rules").Scan(&count)
	if count > 0 {
		return
	}

	rules := []struct {
		Name          string
		Description   string
		LogLevel      string
		Keyword       string
		SourceID      int64
		Threshold     int
		WindowMinutes int
		NotifyMethod  string
	}{
		{"错误日志告警", "当ERROR级别日志超过阈值时触发告警", "ERROR", "", 0, 5, 10, "web"},
		{"数据库连接失败", "数据库连接失败告警", "ERROR", "数据库连接失败", 3, 2, 5, "web"},
		{"内存溢出风险", "内存使用告警", "ERROR", "内存溢出", 0, 1, 5, "web"},
		{"API响应超时", "API响应时间超过阈值", "WARN", "响应时间超过阈值", 2, 10, 15, "web"},
		{"磁盘使用率告警", "磁盘使用率过高告警", "WARN", "磁盘使用率", 0, 3, 30, "web"},
	}

	for _, r := range rules {
		database.DB.Exec(
			`INSERT INTO alert_rules (name, description, log_level, keyword, source_id,
			 threshold, window_minutes, status, notify_method, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, 'active', ?, ?, ?)`,
			r.Name, r.Description, r.LogLevel, r.Keyword, r.SourceID,
			r.Threshold, r.WindowMinutes, r.NotifyMethod, time.Now(), time.Now(),
		)
	}
}

func seedRetentionPolicies() {
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM retention_policies").Scan(&count)
	if count > 0 {
		return
	}

	policies := []struct {
		Name          string
		LogLevel      string
		RetentionDays int
	}{
		{"7天清理策略", "ALL", 7},
		{"ERROR日志30天保留", "ERROR", 30},
		{"DEBUG日志3天清理", "DEBUG", 3},
		{"INFO日志14天保留", "INFO", 14},
	}

	for _, p := range policies {
		database.DB.Exec(
			`INSERT INTO retention_policies (name, log_level, retention_days, status, created_at, updated_at)
			 VALUES (?, ?, ?, 'active', ?, ?)`,
			p.Name, p.LogLevel, p.RetentionDays, time.Now(), time.Now(),
		)
	}
}