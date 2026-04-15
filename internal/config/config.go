package config

import "os"

type HTTPServer struct {
	Addr string
}

type Config struct {
	Env         string `yaml:"env" env:"ENV" envDefault:"dev" env-required:"true"`
	storagePath string `yaml:"storage_path"  env:"STORAGE_PATH" envDefault:"./storage" env-required:"true"`
	HTTPServer  `yaml:"http_server"`
}

func MustLoad() *Config {

	var configPath string

	configPath = os.Getenv()


	configPath = "" {
       flags := flag.String("config", "", "Path to the config file")

	   flag.Parse()

	   configPath = *flags

	   if configPath == "" {
		   panic("config path is required")

	}


	if _,err := os.Stat(configPath); os.IsNotExist(err) {
		panic("config file does not exist")
	}


	var cfg  Config

	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		panic(err)
	}

	return &cfg
}