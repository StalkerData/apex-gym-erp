package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config contiene la configuración validada de la aplicación.
type Config struct {
	AppEnv             string
	Port               string
	Timezone           string
	DatabaseURL        string
	CORSAllowedOrigins []string
	JWTSecret          string
	SMTPHost           string
	SMTPPort           string
	SMTPUser           string
	SMTPPassword       string
	SMTPFrom           string
	WompiPublicKey     string
	WompiPrivateKey    string
	WompiEventsSecret  string
}

// Load carga variables desde .env (si existe) y valida la configuración requerida.
func Load() (*Config, error) {
	// En desarrollo local fuera de Docker puede existir .env en la raíz o en backend/.
	// En Docker las variables se inyectan directamente en el entorno.
	for _, path := range []string{".env", "../.env"} {
		if err := godotenv.Load(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("error cargando %s: %w", path, err)
		}
	}

	cfg := &Config{
		AppEnv:            getEnvOrDefault("APP_ENV", "development"),
		Port:              getEnvOrDefault("PORT", "8080"),
		Timezone:          getEnvOrDefault("TZ", "America/Bogota"),
		DatabaseURL:       strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:         strings.TrimSpace(os.Getenv("JWT_SECRET")),
		SMTPHost:          getEnvOrDefault("SMTP_HOST", "mailpit"),
		SMTPPort:          getEnvOrDefault("SMTP_PORT", "1025"),
		SMTPUser:          strings.TrimSpace(os.Getenv("SMTP_USER")),
		SMTPPassword:      os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:          getEnvOrDefault("SMTP_FROM", "noreply@apexgym.local"),
		WompiPublicKey:    strings.TrimSpace(os.Getenv("WOMPI_PUBLIC_KEY")),
		WompiPrivateKey:   strings.TrimSpace(os.Getenv("WOMPI_PRIVATE_KEY")),
		WompiEventsSecret: strings.TrimSpace(os.Getenv("WOMPI_EVENTS_SECRET")),
	}

	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = buildDatabaseURL()
	}

	rawOrigins := getEnvOrDefault("CORS_ALLOWED_ORIGINS", "http://localhost:5173")
	for _, origin := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, trimmed)
		}
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	portNum, err := strconv.Atoi(c.Port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return fmt.Errorf("configuración inválida: PORT debe ser un puerto válido (recibido %q)", c.Port)
	}

	if c.DatabaseURL == "" {
		return errors.New("configuración inválida: DATABASE_URL (o DB_HOST/DB_USER/DB_NAME) es obligatorio")
	}

	if c.JWTSecret == "" {
		return errors.New("configuración inválida: JWT_SECRET es obligatorio")
	}

	if len(c.CORSAllowedOrigins) == 0 {
		return errors.New("configuración inválida: CORS_ALLOWED_ORIGINS debe incluir al menos un origen")
	}

	return nil
}

func buildDatabaseURL() string {
	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	port := getEnvOrDefault("DB_PORT", "5432")
	user := strings.TrimSpace(os.Getenv("DB_USER"))
	password := os.Getenv("DB_PASSWORD")
	name := strings.TrimSpace(os.Getenv("DB_NAME"))
	sslMode := getEnvOrDefault("DB_SSLMODE", "disable")

	if host == "" || user == "" || name == "" {
		return ""
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   fmt.Sprintf("%s:%s", host, port),
		Path:   name,
	}
	q := u.Query()
	q.Set("sslmode", sslMode)
	u.RawQuery = q.Encode()

	return u.String()
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
