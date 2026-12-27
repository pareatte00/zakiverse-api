package config

import "testing"

func TestInitConstantReadsGameSettings(t *testing.T) {
	t.Setenv("DISCORD_REDIRECT_URI", "https://example.com/callback")
	t.Setenv("FIREBASE_CREDENTIAL_PATH", "firebase.json")
	t.Setenv("GAME_PULL_COST_SINGLE", "7")
	t.Setenv("GAME_OVERFLOW_COINS", "common=3, epic=9")

	c := initConstant()
	if c.Game.PullCostSingle != 7 {
		t.Fatalf("PullCostSingle = %d", c.Game.PullCostSingle)
	}
	if got := c.Game.OverflowCoins; len(got) != 2 || got["common"] != 3 || got["epic"] != 9 {
		t.Fatalf("OverflowCoins = %v", got)
	}
}

func TestAuthEmulatorOnlyInDevelopment(t *testing.T) {
	for mode, want := range map[string]bool{"development": true, "staging": false, "production": false} {
		c := ConfigConstant{}
		c.Application.DeployMode = mode
		c.Outbound.Firebase.AuthEmulatorHost = "localhost:9099"
		if got := emulatorAllowed(c); got != want {
			t.Errorf("%s: allowed=%v, want %v", mode, got, want)
		}
	}
}
