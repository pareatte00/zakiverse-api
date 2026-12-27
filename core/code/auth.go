package code

const (
	// @Http 401
	// @Locale EN "Invalid token"
	// @Locale TH "โทเคนไม่ถูกต้อง"
	AuthInvalidToken Code = "AUTH-001"

	// @Http 409
	// @Locale EN "This email already has an account. Sign in the way you did the first time."
	// @Locale TH "อีเมลนี้มีบัญชีอยู่แล้ว กรุณาเข้าสู่ระบบด้วยวิธีเดิมที่เคยใช้"
	AuthEmailTaken Code = "AUTH-002"
)
