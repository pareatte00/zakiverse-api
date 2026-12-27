package account

import "testing"

// Existing players keep their account only while this matches the UIDs the
// 20261227020000_account_firebase_uid migration wrote.
func TestFirebaseUIDFromDiscordIDMatchesMigration(t *testing.T) {
	if got, want := firebaseUIDFromDiscordID("80351110224678912"), "dc_22ced17fc7b3a6f7262d2dbe00"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
