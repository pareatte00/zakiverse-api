package config

import (
	"log"

	"github.com/kelseyhightower/envconfig"
)

type ConfigCredential struct {
	AppVersion       string `required:"true" split_words:"true" default:"dev"`
	SystemServiceKey string `required:"true" split_words:"true"`
	JwtSecret        string `required:"true" split_words:"true"`
	DatabaseUsername string `required:"true" split_words:"true"`
	DatabasePassword string `required:"true" split_words:"true"`
	DatabaseHost     string `required:"true" split_words:"true"`
	DatabasePort     int    `required:"true" split_words:"true"`
	DatabaseName     string `required:"true" split_words:"true"`
	DatabaseSslMode  string `required:"true" split_words:"true" default:"disable"`
	// Extra space-separated lib/pq DSN keywords appended verbatim, e.g.
	// "binary_parameters=yes" (required behind a transaction-mode pooler).
	DatabaseOptions     string `split_words:"true"`
	DiscordClientId     string `required:"true" split_words:"true"`
	DiscordClientSecret string `required:"true" split_words:"true"`
}

func initCredential(prefix string) ConfigCredential {
	var c ConfigCredential
	err := envconfig.Process(prefix, &c)
	if err != nil {
		log.Fatalf("Failed to load environment data: %v", err)
	}

	return c
}
