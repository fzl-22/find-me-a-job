package config

import (
	"find-me-a-job/internal/linkedin"
	"find-me-a-job/pkg/ai"
	"find-me-a-job/pkg/mailer"
	"log"
	"reflect"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

type Config struct {
	App           AppConfig                    `mapstructure:"app"`
	User          UserConfig                   `mapstructure:"user"`
	RapidLinkedin linkedin.RapidLinkedinConfig `mapstructure:"rapid_linkedin"`
	Mailer        mailer.Config                `mapstructure:"mailer"`
	AI            ai.Config                    `mapstructure:"ai"`
}

type AppConfig struct {
	Name            string   `mapstructure:"name"`
	RecipientEmails []string `mapstructure:"recipient_emails"`
	TimeoutSeconds  int      `mapstructure:"timeout_seconds"`
}

type UserConfig struct {
	ResumeContent string `mapstructure:"resume_content"`
}

func New() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	bindEnvs(Config{})

	// _ = viper.BindEnv("app.name")
	// _ = viper.BindEnv("app.recipient_emails")
	// _ = viper.BindEnv("app.timeout_seconds")
	// _ = viper.BindEnv("user.resume_content")
	// _ = viper.BindEnv("rapid_linkedin.api_base_url")
	// _ = viper.BindEnv("rapid_linkedin.api_host")
	// _ = viper.BindEnv("rapid_linkedin.api_key")
	// _ = viper.BindEnv("rapid_linkedin.mock_file_path")
	// _ = viper.BindEnv("mailer.host")
	// _ = viper.BindEnv("mailer.port")
	// _ = viper.BindEnv("mailer.username")
	// _ = viper.BindEnv("mailer.password")
	// _ = viper.BindEnv("mailer.from")
	// _ = viper.BindEnv("ai.provider")
	// _ = viper.BindEnv("ai.model")

	// if err := viper.BindEnv("app.name", "APP_NAME"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("app.recipient_emails_raw", "APP_RECIPIENT_EMAILS"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("app.timeout_seconds", "APP_TIMEOUT_SECONDS"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("user.resume_content", "USER_RESUME_CONTENT"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("rapid_linkedin.api_base_url", "RAPID_LINKEDIN_API_BASE_URL"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("rapid_linkedin.api_host", "RAPID_LINKEDIN_API_HOST"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("rapid_linkedin.api_key", "RAPID_LINKEDIN_API_KEY"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("rapid_linkedin.mock_file_path", "RAPID_LINKEDIN_MOCK_FILE_PATH"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("mailer.host", "MAILER_HOST"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("mailer.port", "MAILER_PORT"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("mailer.username", "MAILER_USERNAME"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("mailer.password", "MAILER_PASSWORD"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("mailer.from", "MAILER_FROM"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("ai.provider", "AI_PROVIDER"); err != nil {
	// 	return nil, err
	// }
	// if err := viper.BindEnv("ai.model", "AI_MODEL"); err != nil {
	// 	return nil, err
	// }

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("Config file not found, using environment variables.")
		} else {
			log.Printf("Error reading config file: %v. Error type: %T\n", err, err)
			return nil, err
		}
	}

	var config Config
	err := viper.Unmarshal(&config, viper.DecodeHook(
		mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			StringToSliceHookFunc(),
		),
	))
	if err != nil {
		log.Fatalf("Unable to decode config: %v", err)
		return nil, err
	}

	return &config, nil
}

func StringToSliceHookFunc() mapstructure.DecodeHookFunc {
	return func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
		if f.Kind() != reflect.String || t.Kind() != reflect.Slice {
			return data, nil
		}

		raw := data.(string)
		if raw != "" {
			return []string{}, nil
		}

		parts := strings.Split(raw, ",")
		result := make([]string, 0, len(parts))

		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				result = append(result, trimmed)
			}
		}

		return result, nil
	}
}

func bindEnvs(iface interface{}, parts ...string) {
	ifv := reflect.ValueOf(iface)
	ift := reflect.TypeOf(iface)

	if ift.Kind() == reflect.Pointer {
		ifv = ifv.Elem()
		ift = ift.Elem()
	}

	for i := 0; i < ift.NumField(); i++ {
		v := ifv.Field(i)
		t := ift.Field(i)
		tv, ok := t.Tag.Lookup("mapstructure")
		if !ok {
			continue
		}

		keyPath := strings.Join(append(parts, tv), ".")

		if v.Kind() == reflect.Struct {
			bindEnvs(v.Interface(), append(parts, tv)...)
		} else {
			viper.BindEnv(keyPath)
		}
	}
}
