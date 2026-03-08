package iplocation

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/iorm/itree"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/tree"
	"strings"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
)

func GetModel(ctx context.Context) *gdb.Model {
	return dao.SysArea.Ctx(ctx)
}

// getTreeDao 获取配置好的 TreeDao 实例
// sys_area 表使用 Tree 字段作为 path，Level 字段作为 depth
func getTreeDao() *itree.TreeDao {
	cols := dao.SysArea.Columns()
	config := itree.DefaultTreeConfig().
		WithPathField(cols.Tree).
		WithDepthField(cols.Level)
	return itree.NewTreeDaoWithConfig(config).For(&dao.SysArea)
}

// getIdsFromTree 从Tree字段中解析出ID列表
func getIdsFromTree(treeStr string) []int64 {
	if treeStr == "" {
		return []int64{}
	}

	// 优先使用 utility/tree 包解析标准格式
	var parts []string
	if strings.Contains(treeStr, "/") {
		// 使用 itree 标准格式解析
		parts = tree.GetPathArray(treeStr)
	} else {
		// 单个ID
		if id := gconv.Int64(treeStr); id > 0 {
			return []int64{id}
		}
		return []int64{}
	}

	// 转换为 int64 数组
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if id := gconv.Int64(part); id > 0 {
			ids = append(ids, id)
		}
	}

	return ids
}

// ParseSimpleRegion 通过地区ID解析地区名称，自动加入上级地区
// 使用 itree 的 GetPath 方法获取完整的路径节点
func ParseSimpleRegion(ctx context.Context, id int64, spilt ...string) (string, error) {
	if id == 0 {
		return "", nil
	}

	var (
		columns = dao.SysArea.Columns()
		models  *entity.SysArea
		err     error
	)

	// 查询当前节点信息
	if err = GetModel(ctx).Fields(columns.Title, columns.Level, columns.Tree).Where(columns.Id, id).Scan(&models); err != nil {
		return "", gerror.Wrapf(err, "查询地区信息失败，ID: %d", id)
	}

	if models == nil {
		return "", gerror.Newf("地区编码不存在: %d", id)
	}

	// 一级节点（省级）直接返回
	if models.Level == 1 {
		return models.Title, nil
	}

	// 尝试使用 itree 获取路径节点（从根到当前节点）
	// 如果 itree 方法失败，会自动回退到原有的 Tree 字段解析方式
	treeDao := getTreeDao()
	pathNodes, err := treeDao.GetPath(ctx, id)
	if err != nil || len(pathNodes) == 0 {
		// itree 方法失败或返回空，回退到原有方法
		return parseSimpleRegionFallback(ctx, models, spilt...)
	}

	// 根据层级解析
	switch models.Level {
	case 2:
		// 二级节点（市级）：需要省级和市级
		if len(pathNodes) < 2 {
			return "", gerror.Newf("地区层级配置错误，期望至少2级，实际: %d, ID: %d", len(pathNodes), id)
		}
		provinceId := gconv.Int64(pathNodes[0]["id"])
		return ParseRegion(ctx, provinceId, id, 0, spilt...)

	case 3:
		// 三级节点（县级）：需要省级、市级和县级
		if len(pathNodes) < 3 {
			return "", gerror.Newf("地区层级配置错误，期望至少3级，实际: %d, ID: %d", len(pathNodes), id)
		}
		provinceId := gconv.Int64(pathNodes[0]["id"])
		cityId := gconv.Int64(pathNodes[1]["id"])
		return ParseRegion(ctx, provinceId, cityId, id, spilt...)

	default:
		return "", gerror.Newf("不支持的地区层级: %d，当前仅支持1-3级", models.Level)
	}
}

// parseSimpleRegionFallback 回退方法：使用原有的 Tree 字段解析方式
func parseSimpleRegionFallback(ctx context.Context, models *entity.SysArea, spilt ...string) (string, error) {
	// 获取上级至祖先ID列表
	ids := getIdsFromTree(models.Tree)

	if models.Level == 2 {
		if len(ids) != 1 {
			return "", gerror.Newf("地区层级配置错误，期望1个上级节点，实际: %d, models:%+v", len(ids), models)
		}
		return ParseRegion(ctx, ids[0], models.Id, 0, spilt...)
	}

	if models.Level == 3 {
		if len(ids) != 2 {
			return "", gerror.Newf("地区层级配置错误，期望2个上级节点，实际: %d, models:%+v", len(ids), models)
		}
		return ParseRegion(ctx, ids[0], ids[1], models.Id, spilt...)
	}

	return "", gerror.New("当前仅支持地区层级1-3级")
}

// ParseRegion 解析省市编码对应的地区名称
// 优化：批量查询减少数据库访问次数
func ParseRegion(ctx context.Context, province int64, city int64, county int64, spilt ...string) (string, error) {
	// 分隔符
	sp := consts.RegionSpilt
	if len(spilt) > 0 {
		sp = spilt[0]
	}

	// 保留地址处理
	if province <= 0 || province >= 999999 {
		return "保留地址", nil
	}

	var (
		columns      = dao.SysArea.Columns()
		provinceName *gvar.Var
		cityName     *gvar.Var
		countyName   *gvar.Var
		err          error
	)

	// 批量查询所有需要的地区名称
	ids := make([]int64, 0, 3)
	if province > 0 {
		ids = append(ids, province)
	}
	if city > 0 {
		ids = append(ids, city)
	}
	if county > 0 {
		ids = append(ids, county)
	}

	// 批量查询
	var areas []*entity.SysArea
	if err = GetModel(ctx).Fields(columns.Id, columns.Title).WhereIn(columns.Id, ids).Scan(&areas); err != nil {
		return "", gerror.Wrapf(err, "批量查询地区信息失败")
	}

	// 构建ID到名称的映射
	areaMap := make(map[int64]string, len(areas))
	for _, area := range areas {
		areaMap[area.Id] = area.Title
	}

	// 获取各个级别的名称
	if province > 0 {
		if name, ok := areaMap[province]; ok {
			provinceName = gvar.New(name)
		} else {
			return "", gerror.Newf("省级地区不存在，ID: %d", province)
		}
	}

	if city > 0 {
		if name, ok := areaMap[city]; ok {
			cityName = gvar.New(name)
		} else {
			return "", gerror.Newf("市级地区不存在，ID: %d", city)
		}
	}

	if county > 0 {
		if name, ok := areaMap[county]; ok {
			countyName = gvar.New(name)
		} else {
			return "", gerror.Newf("县级地区不存在，ID: %d", county)
		}
	}

	// 拼接地区名称
	var result strings.Builder
	if provinceName != nil && !provinceName.IsEmpty() {
		result.WriteString(provinceName.String())
		if cityName != nil && !cityName.IsEmpty() {
			result.WriteString(sp)
			result.WriteString(cityName.String())
			if countyName != nil && !countyName.IsEmpty() {
				result.WriteString(sp)
				result.WriteString(countyName.String())
			}
		}
	}

	return result.String(), nil
}
