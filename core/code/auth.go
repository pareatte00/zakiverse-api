package code

const (
	// @Http 401
	// @Locale EN "Invalid token"
	// @Locale TH "โทเคนไม่ถูกต้อง"
	AuthInvalidToken Code = "AUTH-001"

	// @Http 409
	// @Locale EN "This email already has an account"
	// @Locale TH "อีเมลนี้มีบัญชีอยู่แล้ว"
	AuthEmailTaken Code = "AUTH-002"

	// @Http 403
	// @Locale EN "This Google account is not on the guest list"
	// @Locale TH "บัญชี Google นี้ไม่อยู่ในรายชื่อที่ได้รับอนุญาต"
	AuthEmailNotAllowed Code = "AUTH-003"
)
