package mysql

import (
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	DefaultMaxPoolSize  = 1
	DefaultConnAttempts = 10
	DefaultConnTimeout  = time.Hour
)

type MySQL struct {
	maxPoolSize  int
	connAttempts int
	connTimeout  time.Duration

	DB *gorm.DB
}

// New -.
func New(url string, opts ...Option) (*MySQL, error) {
	m := &MySQL{
		maxPoolSize:  DefaultMaxPoolSize,
		connAttempts: DefaultConnAttempts,
		connTimeout:  DefaultConnTimeout,
	}

	// Custom options
	for _, opt := range opts {
		opt(m)
	}

	// GORM 配置 (可选：设置日志级别等)
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 开发环境建议开启 Info，生产环境用 Error
	}

	var err error

	// 重试逻辑
	for m.connAttempts > 0 {
		m.DB, err = gorm.Open(mysql.Open(url), gormConfig)
		if err == nil {
			break
		}

		log.Printf("MySQL is trying to connect, attempts left: %d", m.connAttempts)
		time.Sleep(m.connTimeout)
		m.connAttempts--
	}

	if err != nil {
		return nil, err
	}

	// 设置连接池 (GORM 底层基于 database/sql)
	sqlDB, err := m.DB.DB()
	if err != nil {
		return nil, err
	}

	// 设置最大空闲连接数
	sqlDB.SetMaxIdleConns(m.maxPoolSize)
	// 设置最大打开连接数
	sqlDB.SetMaxOpenConns(m.maxPoolSize)
	// 设置连接最大生命周期
	sqlDB.SetConnMaxLifetime(m.connTimeout)

	return m, nil
}

// Close -.
func (m *MySQL) Close() {
	if m.DB != nil {
		sqlDB, _ := m.DB.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
}
