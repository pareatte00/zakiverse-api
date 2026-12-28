package code

const (
	// @Http 400
	// @Locale EN "This Echo Pick has ended"
	// @Locale TH "Echo Pick นี้หมดเวลาแล้ว"
	EchoExpired Code = "ECH-001"

	// @Http 400
	// @Locale EN "You have no Echo ticket left"
	// @Locale TH "ไม่มีตั๋ว Echo เหลือแล้ว"
	EchoNoTicket Code = "ECH-002"

	// @Http 400
	// @Locale EN "You cannot pick from your own pack"
	// @Locale TH "เลือกการ์ดจากซองของตัวเองไม่ได้"
	EchoOwnPack Code = "ECH-003"

	// @Http 400
	// @Locale EN "You already picked from this pack"
	// @Locale TH "เลือกการ์ดจากซองนี้ไปแล้ว"
	EchoAlreadyPicked Code = "ECH-004"
)
