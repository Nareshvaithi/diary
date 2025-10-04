package configs

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	AppName  string `mapStructure:"appName"`
	Address  string `mapStructure:"address"`
	Port     int    `mapStructure:"port"`
	LogLevel string `mapStructure:"logLevel"`
	LogFile  string `mapStructure:"logFile"`
	Uri      string `mapStructure:"uri"`
	DBName   string `mapStructure:"dbName"`
}

func NewConfig(cfgfile *string) (*Config, error) {
	// Load configuration from file or environment variables
	file, err := os.Stat(*cfgfile)
	if err != nil {
		return nil, fmt.Errorf("config file not found in this path: %s", *cfgfile)
	}
	if file.IsDir() {
		return nil, fmt.Errorf("config file path is a directory: %s", *cfgfile)
	}
	// Load the configuration file and parse it into the Config struct
	viper.SetConfigFile(*cfgfile)

	err = viper.ReadInConfig()
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}
	viper.AutomaticEnv()

	viper.SetDefault("appName", "")
	viper.SetDefault("address", "")
	viper.SetDefault("port", 5050)
	viper.SetDefault("logLevel", "info")
	viper.SetDefault("logFile", "app.log")
	viper.SetDefault("uri", "mongodb://localhost:27017")
	viper.SetDefault("dbName", "github.com/Nareshvaithi/diary")

	var cfg Config

	err = viper.Unmarshal(&cfg)
	if err != nil {
		return nil, fmt.Errorf("unable to decode into struct: %w", err)
	}
	return &cfg, nil
}
