package code

const (
	// @Http 409
	// @Locale EN "Unique constraint violated"
	// @Locale TH "ข้อมูลซ้ำกับที่มีอยู่แล้ว"
	DbConstraintUnique Code = "DB-001"

	// @Http 409
	// @Locale EN "Foreign key constraint violated"
	// @Locale TH "ข้อมูลอ้างอิงไม่ถูกต้อง"
	DbConstraintForeignKey Code = "DB-002"
)
