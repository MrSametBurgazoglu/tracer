package configs

type EnvVars struct {
	Service  *Service  `env:",prefix=SERVICE_"`
	Postgres *Postgres `env:",prefix=POSTGRES_"`
	GRPC     *GRPC     `env:",prefix=GRPC_"`
	HTTP     *HTTP     `env:",prefix=HTTP_"`
	Batch    *Batch    `env:",prefix=BATCH_"`
}

type Service struct {
	Name   string `env:"NAME"`
	LogDir string `env:"LOG_DIR"`
}

type Postgres struct {
	Server   string `env:"SERVER"`
	Port     string `env:"PORT"`
	User     string `env:"USER"`
	Password string `env:"PASSWORD"`
	DB       string `env:"DB"`
}

type GRPC struct {
	Port string `env:"PORT"`
}

type HTTP struct {
	Port string `env:"PORT"`
}

type Batch struct {
	FlushIntervalMs int `env:"FLUSH_INTERVAL_MS"`
	MaxSize         int `env:"MAX_SIZE"`
}
