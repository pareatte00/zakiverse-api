package code

const (
	// @Http 400
	// @Locale EN "There is nothing to claim"
	// @Locale TH "ไม่มีของขวัญให้รับ"
	InboxNothingToClaim Code = "INB-001"

	// @Http 400
	// @Locale EN "There is no player with this name"
	// @Locale TH "ไม่พบผู้เล่นชื่อนี้"
	InboxUnknownPlayer Code = "INB-002"
)
