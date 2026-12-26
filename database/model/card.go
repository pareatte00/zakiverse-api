package modelx

import (
	"encoding/json"
)

type CardConfig struct {
	BackgroundImage *string `json:"background_image,omitempty"`
}

func (c CardConfig) String() string {
	raw, _ := json.Marshal(c)
	return string(raw)
}

// CardConfig decodes the config column. The column is written only from a
// CardConfig, so a value that does not decode reads as the empty config.
func (c Card) CardConfig() CardConfig {
	var config CardConfig
	_ = json.Unmarshal([]byte(c.Config), &config)
	return config
}
