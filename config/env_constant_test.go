package config

import "testing"

func TestInitConstantReadsGameSettings(t *testing.T) {
	t.Setenv("LOGIN_EMAIL_WHITELIST", "zaki@example.com")
	t.Setenv("FIREBASE_CREDENTIAL_PATH", "firebase.json")
	t.Setenv("GAME_PACK_COST", "7")
	t.Setenv("GAME_EVENT_PACK_COST", "9")
	t.Setenv("GAME_OVERFLOW_COINS", "common=3, epic=9")
	t.Setenv("GAME_MAX_LEVEL_COINS", "rare=4")

	c := initConstant()
	if normal, event := c.Game.CostOf(false), c.Game.CostOf(true); normal != 7 || event != 9 {
		t.Fatalf("costs = %d and %d", normal, event)
	}
	if got := c.Game.OverflowCoins; len(got) != 2 || got["common"] != 3 || got["epic"] != 9 {
		t.Fatalf("OverflowCoins = %v", got)
	}
	if got := c.Game.MaxLevelCoins; len(got) != 1 || got["rare"] != 4 {
		t.Fatalf("MaxLevelCoins = %v", got)
	}
}

func TestIsEmailAllowed(t *testing.T) {
	list := ConfigConstantAuth{EmailWhitelist: []string{"Zaki@example.com", "friend@example.com"}}
	for email, want := range map[string]bool{
		"zaki@example.com": true, "FRIEND@example.com": true,
		"other@example.com": false, "zaki@example.com.evil.com": false, "*": false, "": false,
	} {
		if got := list.IsEmailAllowed(email); got != want {
			t.Errorf("%q: %v", email, got)
		}
	}
	if (ConfigConstantAuth{}).IsEmailAllowed("zaki@example.com") {
		t.Error("an empty list lets nobody in")
	}
	if !(ConfigConstantAuth{EmailWhitelist: []string{"*"}}).IsEmailAllowed("other@example.com") {
		t.Error("* lets everybody in")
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
