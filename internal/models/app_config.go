package models

type AppConfig struct {
	Kafka struct {
		BootStrapServers string
		GroupId          string
		AutoOffsetReset  string
	}
	Redis struct {
		Addr string
		DB   int
		Pwd  string
	}
	MySQL struct {
		DSN string
	}
	ProcessingMode string // "direct" or "kafka"
	AuthToken      string
}
