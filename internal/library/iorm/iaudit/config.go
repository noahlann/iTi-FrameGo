package iaudit

type TimeConfig struct {
	CreatedAtField string
	UpdatedAtField string
}

// DefaultTimeConfig 返回默认的排序配置
func DefaultTimeConfig() *TimeConfig {
	return &TimeConfig{
		CreatedAtField: "created_at",
		UpdatedAtField: "updated_at",
	}
}

// WithCreatedAtField 设置 sort 字段名
func (c *TimeConfig) WithCreatedAtField(field string) *TimeConfig {
	c.CreatedAtField = field
	return c
}

// WithUpdatedAtField 设置主键字段名
func (c *TimeConfig) WithUpdatedAtField(field string) *TimeConfig {
	c.UpdatedAtField = field
	return c
}

type IdentityConfig struct {
	CreatedByField string
	UpdatedByField string
	WithSelect     bool // 查询时是否查询信息
	IdentityNameEx func()
}

// DefaultIdentityConfig 返回默认的排序配置
func DefaultIdentityConfig() *IdentityConfig {
	return &IdentityConfig{
		CreatedByField: "created_by",
		UpdatedByField: "updated_by",
	}
}

// WithCreatedByField 设置 sort 字段名
func (c *IdentityConfig) WithCreatedByField(field string) *IdentityConfig {
	c.CreatedByField = field
	return c
}

// WithUpdatedByField 设置主键字段名
func (c *IdentityConfig) WithUpdatedByField(field string) *IdentityConfig {
	c.UpdatedByField = field
	return c
}
