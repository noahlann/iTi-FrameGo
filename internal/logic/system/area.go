package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/util/gconv"
)

type sSysArea struct{}

func NewSysArea() *sSysArea {
	return &sSysArea{}
}

func init() {
	service.RegisterSysArea(NewSysArea())
}

// List 获取地区列表
func (s *sSysArea) List(ctx context.Context, in *systemdto.AreaQueryInp) (list []*entity.SysArea, err error) {
	mod := dao.SysArea.Ctx(ctx)
	cols := dao.SysArea.Columns()

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereOrLike(cols.Title, iorm.Like(in.Keyword)).
			WhereOrLike(cols.Pinyin, iorm.Like(in.Keyword))
	}

	// 标题
	if in.Title != "" {
		mod = mod.WhereLike(cols.Title, iorm.Like(in.Title))
	}

	// 父ID
	if in.Pid != nil {
		mod = mod.Where(cols.Pid, *in.Pid)
	}

	// 层级
	if in.Level != nil {
		mod = mod.Where(cols.Level, *in.Level)
	}

	// 状态
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 排序
	mod = mod.Order(cols.Sort + " ASC," + cols.Id + " ASC")

	// 查询列表
	err = mod.Limit(consts.DefaultLimit).Scan(&list)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysAreaQueryFailed, err)
	}

	return
}

// Detail 获取地区详情
func (s *sSysArea) Detail(ctx context.Context, id int64) (res *systemdto.AreaDetailModel, err error) {
	var area *entity.SysArea
	err = dao.SysArea.Ctx(ctx).WherePri(id).Scan(&area)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysAreaQueryFailed, err)
	}
	if area == nil {
		return nil, errs.New(ierrs.ErrSysAreaNotFound)
	}

	res = &systemdto.AreaDetailModel{
		SysArea: area,
	}

	// 获取父地区名称
	if area.Pid > 0 {
		var parent *entity.SysArea
		err = dao.SysArea.Ctx(ctx).Fields(dao.SysArea.Columns().Title).WherePri(area.Pid).Scan(&parent)
		if err == nil && parent != nil {
			res.ParentName = parent.Title
		}
	}

	// 统计子地区数量
	count, _ := dao.SysArea.Ctx(ctx).Where(dao.SysArea.Columns().Pid, id).Count()
	res.ChildCount = count

	return
}

// GetAreaTree 获取地区树
func (s *sSysArea) GetAreaTree(ctx context.Context, pid *int64) ([]*systemdto.AreaTreeNode, error) {
	mod := dao.SysArea.Ctx(ctx).Where(dao.SysArea.Columns().Status, consts.StatusEnabled)

	// 如果指定了父ID，只查询该父地区下的子树
	if pid != nil {
		mod = mod.Where(dao.SysArea.Columns().Pid, *pid)
	}

	var areas []*entity.SysArea
	err := mod.Order(dao.SysArea.Columns().Sort + " ASC").Scan(&areas)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysAreaQueryFailed, err)
	}

	// 构建树节点
	nodes := make([]*tree.Node, 0, len(areas))
	for _, area := range areas {
		node := &tree.Node{
			Id:       gconv.String(area.Id),
			ParentId: gconv.String(area.Pid),
			Name:     area.Title,
			Data: &systemdto.AreaTreeNode{
				Node:   &tree.Node{},
				Pinyin: area.Pinyin,
				Lng:    area.Lng,
				Lat:    area.Lat,
				Level:  area.Level,
				Sort:   area.Sort,
				Status: area.Status,
			},
		}
		nodes = append(nodes, node)
	}

	// 构建树形结构
	treeNodes := tree.Build(nodes)

	// 转换为地区树节点
	result := make([]*systemdto.AreaTreeNode, 0, len(treeNodes))
	for _, node := range treeNodes {
		result = append(result, s.convertToAreaTreeNode(node))
	}

	return result, nil
}

// GetAreaByPid 根据父ID获取子地区
func (s *sSysArea) GetAreaByPid(ctx context.Context, pid int64) (list []*entity.SysArea, err error) {
	err = dao.SysArea.Ctx(ctx).
		Where(dao.SysArea.Columns().Pid, pid).
		Where(dao.SysArea.Columns().Status, consts.StatusEnabled).
		Order(dao.SysArea.Columns().Sort + " ASC").
		Scan(&list)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysAreaQueryFailed, err)
	}

	return
}

// GetAreaCascader 获取地区级联选择器数据
func (s *sSysArea) GetAreaCascader(ctx context.Context) ([]*systemdto.AreaCascaderModel, error) {
	// 查询所有启用的地区
	var areas []*entity.SysArea
	err := dao.SysArea.Ctx(ctx).
		Where(dao.SysArea.Columns().Status, consts.StatusEnabled).
		Order(dao.SysArea.Columns().Sort + " ASC").
		Scan(&areas)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysAreaQueryFailed, err)
	}

	// 构建级联数据
	return s.buildCascader(areas, 0), nil
}

// buildCascader 构建级联数据
func (s *sSysArea) buildCascader(areas []*entity.SysArea, pid int64) []*systemdto.AreaCascaderModel {
	result := make([]*systemdto.AreaCascaderModel, 0)

	for _, area := range areas {
		if area.Pid == pid {
			node := &systemdto.AreaCascaderModel{
				Value: area.Id,
				Label: area.Title,
			}

			// 递归构建子节点
			children := s.buildCascader(areas, area.Id)
			if len(children) > 0 {
				node.Children = children
			}

			result = append(result, node)
		}
	}

	return result
}

// convertToAreaTreeNode 转换为地区树节点
func (s *sSysArea) convertToAreaTreeNode(node *tree.Node) *systemdto.AreaTreeNode {
	areaNode := &systemdto.AreaTreeNode{
		Node:   node,
		Level:  1,
		Sort:   0,
		Status: consts.StatusEnabled,
	}

	if node.Data != nil {
		if data, ok := node.Data.(*systemdto.AreaTreeNode); ok {
			areaNode.Pinyin = data.Pinyin
			areaNode.Lng = data.Lng
			areaNode.Lat = data.Lat
			areaNode.Level = data.Level
			areaNode.Sort = data.Sort
			areaNode.Status = data.Status
		}
	}

	// 递归转换子节点
	if len(node.Children) > 0 {
		children := make([]*tree.Node, 0, len(node.Children))
		for _, child := range node.Children {
			childNode := s.convertToAreaTreeNode(child)
			children = append(children, childNode.Node)
		}
		areaNode.Node.Children = children
	}

	return areaNode
}
