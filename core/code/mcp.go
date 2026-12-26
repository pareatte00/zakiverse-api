package code

const (
	// @Http 404
	// @Locale EN "This AI connection request was not found or has expired; start again from the AI client"
	// @Locale TH "ไม่พบคำขอเชื่อมต่อ AI นี้หรือหมดอายุแล้ว เริ่มใหม่จากแอป AI"
	McpRequestNotFound Code = "MCP-001"
	// @Http 404
	// @Locale EN "AI connection not found"
	// @Locale TH "ไม่พบการเชื่อมต่อ AI"
	McpConnectionNotFound Code = "MCP-002"
)
