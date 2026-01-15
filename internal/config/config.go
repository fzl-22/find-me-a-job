package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	App           AppConfig           `mapstructure:"app"`
	RapidLinkedin RapidLinkedinConfig `mapstructure:"rapid_linkedin"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
}

type RapidLinkedinConfig struct {
	ApiUrl  string `mapstructure:"api_url"`
	ApiHost string `mapstructure:"api_host"`
	ApiKey  string `mapstructure:"api_key"`
}

func New() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	if err := viper.BindEnv("app.name", "APP_NAME"); err != nil {
		return nil, err
	}
	if err := viper.BindEnv("rapid_linkedin.api_url", "RAPID_LINKEDIN_API_URL"); err != nil {
		return nil, err
	}
	if err := viper.BindEnv("rapid_linkedin.api_host", "RAPID_LINKEDIN_API_HOST"); err != nil {
		return nil, err
	}
	if err := viper.BindEnv("rapid_linkedin.api_key", "RAPID_LINKEDIN_API_KEY"); err != nil {
		return nil, err
	}

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("Config file not found, using environment variables.")
		} else {
			log.Printf("Error reading config file: %v. Error type: %T\n", err, err)
			return nil, err
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode config: %v", err)
		return nil, err
	}

	return &config, nil
}
