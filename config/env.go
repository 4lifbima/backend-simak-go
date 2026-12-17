package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port            string
	DBDSN           string
	JWTSecret       string
	JWTExpiresHours int
	CORSOrigin      string
	AutoMigrate     bool
	AutoSeed        bool
}

// LoadEnv reads key=value pairs from a .env file without overriding existing OS env vars.
func LoadEnv(paths ...string) {
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			idx := strings.IndexByte(line, '=')
			if idx <= 0 {
				continue
			}
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+1:])
			val = strings.Trim(val, `"'`)
			if key == "" {
				continue
			}
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, val)
			}
		}
		_ = f.Close()
		return
	}
}

func Load() Config {
	LoadEnv(".env", "backend/.env")

	hours, err := strconv.Atoi(getEnv("JWT_EXPIRES_HOURS", "24"))
	if err != nil || hours <= 0 {
		hours = 24
	}

	return Config{
		Port:            getEnv("PORT", "8080"),
		DBDSN:           getEnv("DB_DSN", "root:@tcp(127.0.0.1:3306)/sim_akademik?parseTime=true&loc=Local"),
		JWTSecret:       getEnv("JWT_SECRET", "sim-akademik-default-secret"),
		JWTExpiresHours: hours,
		CORSOrigin:      getEnv("CORS_ORIGIN", "http://localhost:5173"),
		AutoMigrate:     strings.EqualFold(getEnv("AUTO_MIGRATE", "true"), "true"),
		AutoSeed:        strings.EqualFold(getEnv("AUTO_SEED", "false"), "true"),
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

