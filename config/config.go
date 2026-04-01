package config

import (
	"log"

	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type Config struct {
	App struct {
		Name string
		Port string
	}
	Database struct {
		DSN          string
		MaxIdleConns int
		MaxOpenCons  int
	}
	Redis struct {
		Addr     string
		DB       int
		Password string
	}
}

var AppConfig *Config
var DB *gorm.DB

func LoadConfig(path string) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error Unmarshal yaml:%v", err)
	}
	Config := &Config{}
	if err := viper.Unmarshal(Config); err != nil {
		log.Fatalf("Error Unmarshal yaml:%v", err)
	}
	AppConfig = Config
	initDatabase()
	Modelinit()
}
