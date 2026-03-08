package basedto

// 排序器，用于指定排序字段和排序方式
type Sorter struct {
	Field string `json:"field" dc:"排序字段"`
	Order any    `json:"order" dc:"排序方式 desc|asc|false"`
}

// 排序器列表，用于指定多个排序器
type Sorters struct {
	Sorters []*Sorter `json:"sorters" dc:"排序器列表"`
}

// 获取排序器列表
func (s *Sorters) GetSorters() []*Sorter {
	return s.Sorters
}
