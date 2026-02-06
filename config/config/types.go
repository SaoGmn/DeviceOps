package config

type config struct {
	DB    DBConfig
	Redis RedisConfig
	Log   LogConfig
}

type DBConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr string
}

type LogConfig struct {
	Env             string // dev/prod
	Level           string // debug/info/warn/error
	Path            string // 日志文件路径
	OutputConsole   bool   // 是否输出到控制台
	OutputFile      bool   // 是否输出到文件
	EnableJSON      bool   // 是否使用 JSON 格式
	StacktraceLevel string // 堆栈跟踪级别
}
