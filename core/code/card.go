package code

const (
	// @Http 409
	// @Locale EN "Card already exists"
	// @Locale TH "มีการ์ดใบนี้อยู่แล้ว"
	CardAlreadyExists Code = "CRD-001"

	// @Http 409
	// @Locale EN "This character already has a card with another rarity"
	// @Locale TH "ตัวละครนี้มีการ์ดที่ความหายากอื่นอยู่แล้ว"
	CardRarityDiffers Code = "CRD-002"
)
