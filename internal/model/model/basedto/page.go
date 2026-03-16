package basedto

import "iTi-FrameGo/internal/consts"

// 分页接口，用于指定分页信息
type IPage interface {
	// 获取当前页码
	GetPage() int
	// 获取每页条数
	GetPageSize() int
	// 是否分页
	Pagination() bool
}

// PageReq 分页请求
type PageReq struct {
	Page     *int `json:"page" example:"1" d:"1" v:"page@min:1#validation.page.min"  dc:"当前页码"`
	PageSize *int `json:"pageSize" example:"10" d:"10" v:"pageSize@min:1|max:2000#validation.page_size.range" dc:"每页条数"`
}

func (p *PageReq) GetPage() int {
	if p.Page == nil {
		return 0
	}
	return *p.Page
}
func (p *PageReq) GetPageSize() int {
	if p.PageSize == nil {
		return 10
	}
	return *p.PageSize
}

func (p *PageReq) Pagination() bool {
	return p != nil && p.Page != nil && p.PageSize != nil
}

// PageRes 分页响应（注：缺少实际数据的定义，需要在具体业务中定义 统一List）
type PageRes struct {
	Page      int `json:"page" example:"1" d:"1"  dc:"当前页码"`
	PageSize  int `json:"pageSize" example:"10" d:"10" dc:"每页条数"`
	TotalPage int `json:"totalPage" dc:"总页数"`
	Total     int `json:"total" dc:"数据总数"`
}

// Pack 打包分页响应
func (p *PageRes) Pack(req IPage, totalCount int) {
	p.Total = totalCount
	p.TotalPage = CalPageCount(totalCount, req.GetPageSize())
	p.Page = req.GetPage()
	p.PageSize = req.GetPageSize()
}

func CalPageCount(totalCount int, pageSize int) int {
	return (totalCount + pageSize - 1) / pageSize
}

// CalPage 计算分页偏移量
func CalPage(page, perPage int) (newPage, newPerPage int, offset int) {
	if page <= 0 {
		newPage = consts.DefaultPage
	} else {
		newPage = page
	}
	if perPage <= 0 {
		newPerPage = consts.DefaultPageSize
	} else {
		newPerPage = perPage
	}

	offset = (newPage - 1) * newPerPage
	return
}
