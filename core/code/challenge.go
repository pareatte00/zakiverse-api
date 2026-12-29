package code

const (
	// @Http 400
	// @Locale EN "There is nothing to claim"
	// @Locale TH "ไม่มีรางวัลให้รับ"
	ChallengeNothingToClaim Code = "CHL-001"

	// @Http 400
	// @Locale EN "This set takes another number of cards"
	// @Locale TH "ชุดนี้ใช้จำนวนการ์ดไม่เท่านี้"
	CombineWrongSize Code = "CHL-002"

	// @Http 400
	// @Locale EN "You can only combine cards that you own"
	// @Locale TH "รวมได้เฉพาะการ์ดที่มีอยู่"
	CombineCardNotOwned Code = "CHL-003"

	// @Http 400
	// @Locale EN "Event cards cannot be combined"
	// @Locale TH "การ์ดอีเวนต์ใช้รวมไม่ได้"
	CombineEventCard Code = "CHL-004"

	// @Http 400
	// @Locale EN "There is no hint left for this set"
	// @Locale TH "ไม่มีคำใบ้เหลือสำหรับชุดนี้แล้ว"
	CombineNoHint Code = "CHL-005"
)
