package isort

// SortConfig 排序配置
type SortConfig struct {
	SortField  string // sort 字段名，默认: "sort"
	IdField    string // 主键字段名，默认: "id"，用于标识记录（SwapSort、MoveToPosition时需要）
	StartValue int    // sort 起始值，默认: 0
}

// DefaultSortConfig 返回默认的排序配置
func DefaultSortConfig() *SortConfig {
	return &SortConfig{
		SortField:  "sort",
		IdField:    "id",
		StartValue: 0,
	}
}

// WithSortField 设置 sort 字段名
func (c *SortConfig) WithSortField(field string) *SortConfig {
	c.SortField = field
	return c
}

// WithIdField 设置主键字段名
func (c *SortConfig) WithIdField(field string) *SortConfig {
	c.IdField = field
	return c
}

// WithStartValue 设置 sort 起始值
func (c *SortConfig) WithStartValue(value int) *SortConfig {
	c.StartValue = value
	return c
}
