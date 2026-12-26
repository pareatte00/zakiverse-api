package pagination

const (
	DefaultPage     = 1
	DefaultPageSize = 20
)

type Param struct {
	page       int64
	pageSize   int64
	totalPages int64
	totalItems int64
	skipCount  bool
}

type Response struct {
	Page       int64 `json:"page"`
	PageSize   int64 `json:"page_size"`
	TotalPages int64 `json:"total_pages"`
	TotalItems int64 `json:"total_items"`
}

func New() Param {
	return Param{
		page:     DefaultPage,
		pageSize: DefaultPageSize,
	}
}

func (p Param) Page() int64 { return p.page }
func (p Param) SetPage(n int64) Param {
	if n == 0 {
		return p
	}

	p.page = n
	return p
}

func (p Param) PageSize() int64 { return p.pageSize }
func (p Param) SetPageSize(n int64) Param {
	if n == 0 {
		return p
	}

	p.pageSize = n
	return p
}

func (p Param) TotalPages() int64 { return p.totalPages }

func (p Param) TotalItems() int64 { return p.totalItems }
func (p Param) SetTotalItems(n int64) Param {
	p.totalItems = n
	p.totalPages = calTotalPages(p)
	return p
}

func (p Param) SkipCount() bool { return p.skipCount }
func (p Param) SetSkipCount(b bool) Param {
	p.skipCount = b
	return p
}

func (p Param) Offset() int64 { return (p.page - 1) * p.pageSize }

func (p Param) Response() Response {
	p.totalPages = calTotalPages(p)
	return Response{
		Page:       p.page,
		PageSize:   p.pageSize,
		TotalPages: p.totalPages,
		TotalItems: p.totalItems,
	}
}

func calTotalPages(p Param) int64 {
	var totalPages int64
	if p.pageSize > 0 && p.totalItems > 0 {
		totalPages = p.totalItems / int64(p.pageSize)
		if p.totalItems%int64(p.pageSize) != 0 {
			totalPages++
		}
	}

	return totalPages
}
