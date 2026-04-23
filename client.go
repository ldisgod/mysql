package mysql

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	gomysql "github.com/go-sql-driver/mysql"
	mysqldriver "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Client struct {
	*gorm.DB
}

var (
	defaultClient *Client
	defaultOnce   sync.Once
)

func Init(cfg Config, l Logger) {
	defaultOnce.Do(func() {
		client, err := New(cfg, l)
		if err != nil {
			panic(err)
		}
		defaultClient = client
	})
}

func DB() *gorm.DB {
	if defaultClient == nil {
		panic("mysqlkit: not initialized, call Init() first")
	}
	return defaultClient.DB
}

func New(cfg Config, l Logger) (*Client, error) {
	var dsn string
	if cfg.DSN != "" {
		dsn = cfg.DSN
	} else {
		if cfg.Charset == "" {
			cfg.Charset = "utf8mb4"
		}
		dsnCfg := gomysql.Config{
			User:                 cfg.User,
			Passwd:               cfg.Password,
			Net:                  "tcp",
			Addr:                 fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
			DBName:               cfg.DB,
			ParseTime:            true,
			Loc:                  time.Local,
			CheckConnLiveness:    true,
			Params:               map[string]string{"charset": cfg.Charset},
			AllowNativePasswords: true,
			Timeout:              cfg.Timeout,
			WriteTimeout:         cfg.WriteTimeout,
			ReadTimeout:          cfg.ReadTimeout,
		}
		dsn = dsnCfg.FormatDSN()
	}

	var gormLog logger.Interface
	if l != nil {
		gormLog = &gormLogger{logger: l}
	}

	db, err := gorm.Open(mysqldriver.Open(dsn), &gorm.Config{
		PrepareStmt:              true,
		DisableNestedTransaction: true,
		SkipDefaultTransaction:   true,
		Logger:                   gormLog,
	})
	if err != nil {
		return nil, fmt.Errorf("mysql connect error: %w", err)
	}

	var conn *sql.DB
	if conn, err = db.DB(); err != nil {
		return nil, fmt.Errorf("mysql get conn error: %w", err)
	}

	if cfg.MaxOpenConns > 0 {
		conn.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		conn.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		conn.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}

	return &Client{DB: db}, nil
}
