package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type ConfigConstant struct {
	CredentialPrefix string                    `mapstructure:"credential_prefix"`
	Application      ConfigConstantApplication `mapstructure:"application" validate:"required"`
	Database         ConfigConstantDatabase    `mapstructure:"database" validate:"required"`
	Outbound         ConfigConstantOutbound    `mapstructure:"outbound" validate:"required"`
	Auth             ConfigConstantAuth        `mapstructure:"auth" validate:"required"`
	Game             ConfigConstantGame        `mapstructure:"game" validate:"required"`
}

type ConfigConstantApplication struct {
	Name       string `mapstructure:"name" validate:"required"`
	DeployPort int    `mapstructure:"deploy_port" validate:"required"`
	DeployMode string `mapstructure:"deploy_mode" validate:"required,oneof=development staging production"`
	// LogMode adds the request's headers (credentials masked) and body to the
	// access log when set to "development", under any DeployMode. Separate from
	// DeployMode so turning payload logging on does not also change the logger's
	// encoder and sampling. Defaults to "production", which logs neither.
	LogMode            string   `mapstructure:"log_mode" validate:"required,oneof=development production"`
	Timezone           string   `mapstructure:"timezone" validate:"required"`
	BaseUrl            string   `mapstructure:"base_url" validate:"required"`
	CorsAllowOrigins   []string `mapstructure:"cors_allow_origins" validate:"required"`
	TrustedProxies     []string `mapstructure:"trusted_proxies"`
	RateLimitPerSecond int      `mapstructure:"rate_limit_per_second" validate:"required"`
	Timeout            int      `mapstructure:"timeout" validate:"required"`
	EnableDocs         bool     `mapstructure:"enable_docs"`
	// BackOfficeUrl is the dashboard origin admins approve AI clients on.
	// Empty turns the admin MCP server (/mcp) off.
	BackOfficeUrl string `mapstructure:"back_office_url" validate:"omitempty,url"`
}

type ConfigConstantDatabase struct {
	MaxOpenConnection     int  `mapstructure:"max_open_connection" validate:"required"`
	MaxIdleConnection     int  `mapstructure:"max_idle_connection" validate:"required"`
	MaxConnectionLifetime int  `mapstructure:"max_connection_lifetime" validate:"required"`
	MaxConnectionIdleTime int  `mapstructure:"max_connection_idle_time" validate:"required"`
	ApplyScript           bool `mapstructure:"apply_script"`
}

type ConfigConstantOutbound struct {
	Discord  ConfigConstantOutboundDiscord  `mapstructure:"discord" validate:"required"`
	Firebase ConfigConstantOutboundFirebase `mapstructure:"firebase" validate:"required"`
	Tenrai   ConfigConstantOutboundTenrai   `mapstructure:"tenrai" validate:"required"`
}

type ConfigConstantOutboundDiscord struct {
	BaseUrl string `mapstructure:"base_url" validate:"required"`
}

type ConfigConstantOutboundFirebase struct {
	// CredentialPath is the Admin SDK service-account JSON.
	CredentialPath string `mapstructure:"credential_path" validate:"required_without=AuthEmulatorHost"`
	// AuthEmulatorHost points at a local Firebase Auth emulator, which accepts
	// unsigned tokens. Refused outside DEPLOY_MODE=development.
	AuthEmulatorHost string `mapstructure:"auth_emulator_host"`
	// ProjectId is read only with the emulator; otherwise the credential names it.
	ProjectId string `mapstructure:"project_id" validate:"required_with=AuthEmulatorHost"`
}

// ConfigConstantOutboundTenrai is the MyAnimeList data API. Any server that
// speaks the Jikan v4 format works.
type ConfigConstantOutboundTenrai struct {
	BaseUrl string `mapstructure:"base_url" validate:"required"`
}

type ConfigConstantAuth struct {
	DiscordRedirectUri string `mapstructure:"discord_redirect_uri" validate:"required"`
}

// ConfigConstantGame holds the gacha economy knobs.
type ConfigConstantGame struct {
	PullCostSingle int `mapstructure:"pull_cost_single" validate:"gte=1"`
	PullCostMulti  int `mapstructure:"pull_cost_multi" validate:"gte=1"`
	// OverflowCoins is what a duplicate of an already max-level card pays out,
	// keyed by rarity. A rarity that is missing pays nothing.
	OverflowCoins map[string]int `mapstructure:"overflow_coins" validate:"required"`
}

func initConstant() ConfigConstant {
	c := ConfigConstant{
		CredentialPrefix: envString("CREDENTIAL_PREFIX", ""),
		Application: ConfigConstantApplication{
			Name:               envString("APPLICATION_NAME", "zakiverse-api"),
			DeployPort:         envIntFallback("DEPLOY_PORT", "PORT", 8080),
			DeployMode:         envString("DEPLOY_MODE", "production"),
			LogMode:            envString("LOG_MODE", cst.LogModeProduction),
			Timezone:           envString("TIMEZONE", "Asia/Bangkok"),
			BaseUrl:            envString("BASE_URL", "http://localhost:8080"),
			CorsAllowOrigins:   envStringSlice("CORS_ALLOW_ORIGINS", []string{"*"}),
			TrustedProxies:     envStringSlice("TRUSTED_PROXIES", nil),
			RateLimitPerSecond: envInt("RATE_LIMIT_PER_SECOND", 100),
			Timeout:            envInt("TIMEOUT", 30),
			EnableDocs:         envBool("ENABLE_DOCS", true),
			BackOfficeUrl:      envString("BACKOFFICE_URL", ""),
		},
		Database: ConfigConstantDatabase{
			MaxOpenConnection:     envInt("DB_MAX_OPEN_CONNECTION", 25),
			MaxIdleConnection:     envInt("DB_MAX_IDLE_CONNECTION", 10),
			MaxConnectionLifetime: envInt("DB_MAX_CONNECTION_LIFETIME", 15),
			MaxConnectionIdleTime: envInt("DB_MAX_CONNECTION_IDLE_TIME", 5),
			ApplyScript:           envBool("DB_APPLY_SCRIPT", true),
		},
		Outbound: ConfigConstantOutbound{
			Discord: ConfigConstantOutboundDiscord{
				BaseUrl: envString("DISCORD_BASE_URL", "https://discord.com/api/v10"),
			},
			Firebase: ConfigConstantOutboundFirebase{
				CredentialPath:   envString("FIREBASE_CREDENTIAL_PATH", ""),
				AuthEmulatorHost: envString("FIREBASE_AUTH_EMULATOR_HOST", ""),
				ProjectId:        envString("FIREBASE_PROJECT_ID", ""),
			},
			Tenrai: ConfigConstantOutboundTenrai{
				BaseUrl: envString("TENRAI_BASE_URL", "https://api.tenrai.org/v1"),
			},
		},
		Auth: ConfigConstantAuth{
			DiscordRedirectUri: envString("DISCORD_REDIRECT_URI", ""),
		},
		Game: ConfigConstantGame{
			PullCostSingle: envInt("GAME_PULL_COST_SINGLE", 10),
			PullCostMulti:  envInt("GAME_PULL_COST_MULTI", 50),
			OverflowCoins: envIntMap("GAME_OVERFLOW_COINS", map[string]int{
				"common": 1, "rare": 2, "epic": 5, "legendary": 10, "prismatic": 25,
			}),
		},
	}

	isValidatePass, errorFieldList, validatorError := validator.Validate(c)
	if validatorError != nil {
		log.Fatalf("Failed to validate configuration: %v", validatorError)
	}
	if !isValidatePass {
		log.Fatalf("Failed to validate configuration: %v", errorFieldList)
	}
	if !emulatorAllowed(c) {
		log.Fatalf("FIREBASE_AUTH_EMULATOR_HOST lets anyone sign in as anyone; it only works with DEPLOY_MODE=development")
	}
	return c
}

func emulatorAllowed(c ConfigConstant) bool {
	return c.Outbound.Firebase.AuthEmulatorHost == "" || c.Application.DeployMode == "development"
}

func envString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("Failed to parse %s as int: %v", key, err)
	}
	return parsed
}

func envIntFallback(key, fallbackKey string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			log.Fatalf("Failed to parse %s as int: %v", key, err)
		}
		return parsed
	}
	return envInt(fallbackKey, fallback)
}

func envBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		log.Fatalf("Failed to parse %s as bool: %v", key, err)
	}
	return parsed
}

func envStringSlice(key string, fallback []string) []string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}

	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// envIntMap reads "key=1,other=2".
func envIntMap(key string, fallback map[string]int) map[string]int {
	pairs := envStringSlice(key, nil)
	if len(pairs) == 0 {
		return fallback
	}

	out := make(map[string]int, len(pairs))
	for _, pair := range pairs {
		name, raw, ok := strings.Cut(pair, "=")
		if !ok {
			log.Fatalf("Failed to parse %s: %q is not name=number", key, pair)
		}
		parsed, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			log.Fatalf("Failed to parse %s: %v", key, err)
		}
		out[strings.TrimSpace(name)] = parsed
	}
	return out
}
