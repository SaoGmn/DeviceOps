//go:build k8s

package config

var Config = config{
	DB: DBConfig{
		DSN: "root:root@tcp(webook-mysql:3306)/webook",
	},
	Redis: RedisConfig{
		Addr: "webook-redis:10379",
	},
	Log: LogConfig{
		Env:             "prod",
		Level:           "info",
		Path:            "/var/log/webook/webook.log",
		OutputConsole:   false,
		OutputFile:      true,
		EnableJSON:      true,
		StacktraceLevel: "error",
	},
}
