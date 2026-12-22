package config

type AppConfig struct {
	Debug bool `env:"DEBUG" envDefault:"true"`
	Port  int  `env:"PORT" envDefault:"8000"`
}
