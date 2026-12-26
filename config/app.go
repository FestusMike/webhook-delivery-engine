package config

type AppConfig struct {
	Debug               bool  `env:"DEBUG" envDefault:"true"`
	Port                int   `env:"PORT" envDefault:"8000"`
	MaxRequestBodyBytes int64 `env:"MAX_REQUEST_BODY_BYTES" envDefault:"1048576"`
}
