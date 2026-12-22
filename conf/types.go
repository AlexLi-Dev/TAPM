// Author: Lutong.li
package config

type config struct {
	DB        DBConfig
	Rsc       RedisConfig
	SMSConfig SMSemailConfig
}

type DBConfig struct {
	DSN  string
	DSN1 string
}

type RedisConfig struct {
	Addr string
}

type SMSemailConfig struct {
	FromEmail string
	AuthCode  string
}
