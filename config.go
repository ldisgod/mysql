package mysql

import "time"

type Config struct {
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
