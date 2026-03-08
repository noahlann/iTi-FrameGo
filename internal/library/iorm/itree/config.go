package itree

// TreeConfig 树结构配置
type TreeConfig struct {
	IdField       string // 主键字段名，默认: "id"
	PidField      string // 父级ID字段名，默认: "pid"
	PathField     string // 路径枚举字段名，默认: "path"
	DepthField    string // 深度字段名，默认: "depth"
	ChildrenField string // 子节点字段名（仅用于返回），默认: "children"
}

// DefaultTreeConfig 返回默认的树配置
func DefaultTreeConfig() *TreeConfig {
	return &TreeConfig{
		IdField:       "id",
		PidField:      "pid",
		PathField:     "path",
		DepthField:    "depth",
		ChildrenField: "children",
	}
}

// WithIdField 设置主键字段名
func (c *TreeConfig) WithIdField(field string) *TreeConfig {
	c.IdField = field
	return c
}

// WithPidField 设置父级ID字段名
func (c *TreeConfig) WithPidField(field string) *TreeConfig {
	c.PidField = field
	return c
}

// WithPathField 设置路径字段名
func (c *TreeConfig) WithPathField(field string) *TreeConfig {
	c.PathField = field
	return c
}

// WithDepthField 设置深度字段名
func (c *TreeConfig) WithDepthField(field string) *TreeConfig {
	c.DepthField = field
	return c
}

// WithChildrenField 设置子节点字段名
func (c *TreeConfig) WithChildrenField(field string) *TreeConfig {
	c.ChildrenField = field
	return c
}
