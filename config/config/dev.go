//go:build !k8s

package config

var Config = config{
	DB: DBConfig{
		DSN: "root:root@tcp(172.21.32.1:30000)/deviceOps?parseTime=true&loc=Local",
	},
	Redis: RedisConfig{
		Addr: "172.21.32.1:30001",
	},
	Log: LogConfig{
		Env:             "dev",
		Level:           "debug",
		Path:            "/tmp/deviceOps.log",
		OutputConsole:   true,
		OutputFile:      true,
		EnableJSON:      false,
		StacktraceLevel: "error",
	},
}
