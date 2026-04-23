package mysql

import "time"

type Config struct {
	DSN             string // 如果设置了 DSN，忽略下面的分字段配置
	User            string
	Password        string
	Host            string
	Port            string
	DB              string
	Charset         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	Timeout         time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
}
