package code

const (
	// @Http 409
	// @Locale EN "Anime already exists"
	// @Locale TH "มีอนิเมะเรื่องนี้อยู่แล้ว"
	AnimeAlreadyExists Code = "ANI-001"

	// @Http 409
	// @Locale EN "Cannot delete anime that has cards"
	// @Locale TH "ลบอนิเมะที่ยังมีการ์ดอยู่ไม่ได้"
	AnimeDeleteHasCards Code = "ANI-002"
)
