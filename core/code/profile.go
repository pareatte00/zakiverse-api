package code

const (
	// @Http 409
	// @Locale EN "Display name is already taken"
	// @Locale TH "ชื่อที่แสดงนี้ถูกใช้แล้ว"
	DisplayNameTaken Code = "PRF-001"

	// @Http 400
	// @Locale EN "Showcase card not owned"
	// @Locale TH "การ์ดที่จัดแสดงไม่ใช่การ์ดของคุณ"
	ShowcaseCardNotOwned Code = "PRF-002"

	// @Http 400
	// @Locale EN "Maximum 6 showcase cards"
	// @Locale TH "จัดแสดงการ์ดได้สูงสุด 6 ใบ"
	ShowcaseTooMany Code = "PRF-003"
)
