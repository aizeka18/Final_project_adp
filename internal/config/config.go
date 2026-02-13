package config

import "os"

type Config struct {
	Env          string
	Addr         string
	DatabaseURL  string
	SessionKey   string
	SessionName  string
	CookieSecure bool
}

func Load() Config {
	env := getEnv("APP_ENV", "dev")
	addr := getEnv("APP_ADDR", ":8080")

	dbURL := getEnv("DATABASE_URL", "postgres://petstore:petstore@localhost:5432/petstore?sslmode=disable")
	sessionKey := getEnv("SESSION_KEY", "dev_only_change_me_please_very_long_secret")
	sessionName := getEnv("SESSION_NAME", "ps_session")

	cookieSecure := getEnv("COOKIE_SECURE", "false") == "true"

	return Config{
		Env:          env,
		Addr:         addr,
		DatabaseURL:  dbURL,
		SessionKey:   sessionKey,
		SessionName:  sessionName,
		CookieSecure: cookieSecure,
	}
}

func getEnv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}
