package code

const (
	// @Http 400
	// @Locale EN "Cannot claim yet"
	// @Locale TH "ยังไม่ถึงเวลารับรางวัล"
	CheckInTooEarly Code = "CHK-001"

	// @Http 400
	// @Locale EN "Maximum claims reached"
	// @Locale TH "รับรางวัลครบจำนวนแล้ว"
	CheckInMaxReached Code = "CHK-002"

	// @Http 400
	// @Locale EN "Check-in plan is not active"
	// @Locale TH "กิจกรรมเช็กอินนี้ไม่ได้เปิดใช้งาน"
	CheckInPlanInactive Code = "CHK-003"
)
