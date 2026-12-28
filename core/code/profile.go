package code

const (
	// @Http 409
	// @Locale EN "This name is already taken"
	// @Locale TH "ชื่อนี้ถูกใช้แล้ว"
	ProfileNameTaken Code = "PRF-001"

	// @Http 400
	// @Locale EN "Showcase card not owned"
	// @Locale TH "การ์ดที่จัดแสดงไม่ใช่การ์ดของคุณ"
	ShowcaseCardNotOwned Code = "PRF-002"

	// @Http 400
	// @Locale EN "Maximum 3 showcase cards"
	// @Locale TH "จัดแสดงการ์ดได้สูงสุด 3 ใบ"
	ShowcaseTooMany Code = "PRF-003"

	// @Http 400
	// @Locale EN "A name has 3 to 20 letters or numbers"
	// @Locale TH "ชื่อต้องมีตัวอักษรหรือตัวเลข 3 ถึง 20 ตัว"
	ProfileNameInvalid Code = "PRF-004"

	// @Http 400
	// @Locale EN "A bio has up to 60 letters"
	// @Locale TH "ข้อความแนะนำตัวยาวได้ไม่เกิน 60 ตัวอักษร"
	ProfileBioTooLong Code = "PRF-005"

	// @Http 400
	// @Locale EN "You do not have this yet"
	// @Locale TH "คุณยังไม่มีสิ่งนี้"
	ProfileLookNotOwned Code = "PRF-006"
)
