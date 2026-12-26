package modelx

import (
	"encoding/json"
)

type PackConfig struct {
	RarityRates map[string]float64 `json:"rarity_rates"`
	Pity        map[string]int32   `json:"pity,omitempty"`
}

func (c PackConfig) String() string {
	raw, _ := json.Marshal(c)
	return string(raw)
}

// PackConfig decodes the config column. The column is written only from a
// PackConfig, so a value that does not decode reads as the empty config.
func (p Pack) PackConfig() PackConfig {
	var config PackConfig
	_ = json.Unmarshal([]byte(p.Config), &config)
	return config
}
