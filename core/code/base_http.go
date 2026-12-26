package code

const (
	// @Http 400
	// @Locale EN "Bad request"
	// @Locale TH "คำขอไม่ถูกต้อง"
	HttpBadRequest Code = "HTP-400"

	// @Http 401
	// @Locale EN "Unauthorized"
	// @Locale TH "ยังไม่ได้ยืนยันตัวตน"
	HttpUnauthorized Code = "HTP-401"

	// @Http 403
	// @Locale EN "Forbidden"
	// @Locale TH "ไม่มีสิทธิ์เข้าถึง"
	HttpForbidden Code = "HTP-403"

	// @Http 404
	// @Locale EN "Not found"
	// @Locale TH "ไม่พบข้อมูล"
	HttpNotFound Code = "HTP-404"

	// @Http 409
	// @Locale EN "Conflict"
	// @Locale TH "ข้อมูลขัดแย้งกัน"
	HttpConflict Code = "HTP-409"

	// @Http 500
	// @Locale EN "Internal server error"
	// @Locale TH "เซิร์ฟเวอร์ขัดข้อง"
	HttpInternalServerError Code = "HTP-500"
)
