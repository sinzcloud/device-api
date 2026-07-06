package config

type Config struct {
	JWT struct {
		Secret string
	}

	Postgres struct {
		DSN string
	}

	Redis struct {
		Addr string
	}
}

var Cfg = Config{
	JWT: struct{ Secret string }{Secret: "iot-secret"},
	Postgres: struct{ DSN string }{
		DSN: "host=localhost user=postgres password=123456 dbname=iot port=5432 sslmode=disable",
	},
	Redis: struct{ Addr string }{
		Addr: "localhost:6379",
	},
}
