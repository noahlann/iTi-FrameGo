package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysDept struct{}

func NewSysDept() *sSysDept {
	return &sSysDept{}
}

func init() {
	service.RegisterSysDept(NewSysDept())
}

// ListOrPage 获取部门列表或分页
func (s *sSysDept) ListOrPage(ctx context.Context, in *systemdto.DeptQueryInp) (list []*entity.SysDept, totalCount int, err error) {
	mod := dao.SysDept.Ctx(ctx)
	cols := dao.SysDept.Columns()

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereLike(cols.Name, iorm.Like(in.Keyword))
	}

	// 部门名称
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, iorm.Like(in.Name))
	}

	// 父部门ID
	if in.Pid != "" {
		mod = mod.Where(cols.Pid, in.Pid)
	}

	// 负责人ID
	if in.LeaderId != "" {
		mod = mod.Where(cols.LeaderId, in.LeaderId)
	}

	// 状态
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 创建时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	// 排序
	mod = mod.Order(cols.Sort + " ASC," + cols.CreatedAt + " DESC")

	// 分页或列表
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}

	return
}

// Detail 获取部门详情
func (s *sSysDept) Detail(ctx context.Context, id string) (res *systemdto.DeptDetailModel, err error) {
	var dept *entity.SysDept
	err = dao.SysDept.Ctx(ctx).WherePri(id).Scan(&dept)
	if err != nil {
		return nil, gerror.Wrap(err, "查询部门失败")
	}
	if dept == nil {
		return nil, gerror.New("部门不存在")
	}

	res = &systemdto.DeptDetailModel{
		SysDept: dept,
	}

	// 获取父部门名称
	if dept.Pid != "" && dept.Pid != "0" {
		var parent *entity.SysDept
		err = dao.SysDept.Ctx(ctx).Fields(dao.SysDept.Columns().Name).WherePri(dept.Pid).Scan(&parent)
		if err == nil && parent != nil {
			res.ParentName = parent.Name
		}
	}

	// 获取负责人姓名
	if dept.LeaderId != "" {
		var user *entity.SysUser
		err = dao.SysUser.Ctx(ctx).Fields(dao.SysUser.Columns().Realname).WherePri(dept.LeaderId).Scan(&user)
		if err == nil && user != nil {
			res.LeaderName = user.Realname
		}
	}

	// 统计部门人数
	count, _ := dao.SysUserDept.Ctx(ctx).Where(dao.SysUserDept.Columns().DeptId, id).Count()
	res.UserCount = count

	return
}

// Create 创建部门
func (s *sSysDept) Create(ctx context.Context, in *systemdto.DeptCreateInp) error {
	// 标准化父ID
	pid := tree.NormalizePid(in.Pid)

	// 检查父部门是否存在
	if pid != "" {
		exists, err := dao.SysDept.Ctx(ctx).WherePri(pid).Exist()
		if err != nil {
			return gerror.Wrap(err, "检查父部门失败")
		}
		if !exists {
			return gerror.New("父部门不存在")
		}
	}

	// 检查部门名称是否重复（同一父部门下）
	exists, err := dao.SysDept.Ctx(ctx).
		Where(dao.SysDept.Columns().Pid, pid).
		Where(dao.SysDept.Columns().Name, in.Name).
		Exist()
	if err != nil {
		return gerror.Wrap(err, "检查部门名称失败")
	}
	if exists {
		return gerror.New("同一父部门下已存在相同名称的部门")
	}

	// 构建部门数据
	dept := &do.SysDept{
		Id:       guid.S(),
		Pid:      pid,
		Name:     in.Name,
		LeaderId: in.LeaderId,
		Sort:     in.Sort,
		Status:   consts.StatusEnabled,
		Desc:     in.Desc,
	}

	if in.Status != nil {
		dept.Status = in.Status
	}

	// 插入数据
	_, err = dao.SysDept.Ctx(ctx).Data(dept).Insert()
	if err != nil {
		return gerror.Wrap(err, "创建部门失败")
	}

	return nil
}

// Update 更新部门
func (s *sSysDept) Update(ctx context.Context, in *systemdto.DeptUpdateInp) error {
	// 检查部门是否存在
	exists, err := dao.SysDept.Ctx(ctx).WherePri(in.Id).Exist()
	if err != nil {
		return gerror.Wrap(err, "检查部门失败")
	}
	if !exists {
		return gerror.New("部门不存在")
	}

	return dao.SysDept.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 如果修改了父部门
		if in.Pid != nil {
			newPid := tree.NormalizePid(*in.Pid)

			// 检查是否将部门移动到自己或子部门下（循环引用）
			if newPid != "" {
				if newPid == in.Id {
					return gerror.New("不能将部门移动到自己下面")
				}

				// 检查新父部门是否是当前部门的子孙部门
				isDescendant, err := s.isDescendant(ctx, in.Id, newPid)
				if err != nil {
					return err
				}
				if isDescendant {
					return gerror.New("不能将部门移动到其子部门下")
				}

				// 检查新父部门是否存在
				exists, err := dao.SysDept.Ctx(ctx).WherePri(newPid).Exist()
				if err != nil {
					return gerror.Wrap(err, "检查父部门失败")
				}
				if !exists {
					return gerror.New("父部门不存在")
				}
			}
		}

		// 检查部门名称是否重复
		if in.Name != nil {
			var pid string
			if in.Pid != nil {
				pid = tree.NormalizePid(*in.Pid)
			} else {
				// 获取当前部门的父ID
				var dept *entity.SysDept
				err := dao.SysDept.Ctx(ctx).Fields(dao.SysDept.Columns().Pid).WherePri(in.Id).Scan(&dept)
				if err != nil {
					return err
				}
				pid = dept.Pid
			}

			exists, err := dao.SysDept.Ctx(ctx).
				Where(dao.SysDept.Columns().Pid, pid).
				Where(dao.SysDept.Columns().Name, *in.Name).
				WhereNot(dao.SysDept.Columns().Id, in.Id).
				Exist()
			if err != nil {
				return gerror.Wrap(err, "检查部门名称失败")
			}
			if exists {
				return gerror.New("同一父部门下已存在相同名称的部门")
			}
		}

		// 更新部门
		_, err := dao.SysDept.Ctx(ctx).TX(tx).Data(in).WherePri(in.Id).OmitNil().Update()
		return err
	})
}

// Delete 删除部门
func (s *sSysDept) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return gerror.New("请选择要删除的部门")
	}

	return dao.SysDept.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			// 检查是否有子部门
			hasChildren, err := dao.SysDept.Ctx(ctx).
				Where(dao.SysDept.Columns().Pid, id).
				Exist()
			if err != nil {
				return gerror.Wrap(err, "检查子部门失败")
			}
			if hasChildren {
				return gerror.Newf("部门[%s]存在子部门，无法删除", id)
			}

			// 检查是否有用户
			hasUsers, err := dao.SysUserDept.Ctx(ctx).
				Where(dao.SysUserDept.Columns().DeptId, id).
				Exist()
			if err != nil {
				return gerror.Wrap(err, "检查部门用户失败")
			}
			if hasUsers {
				return gerror.Newf("部门[%s]下存在用户，无法删除", id)
			}

			// 删除部门
			_, err = dao.SysDept.Ctx(ctx).TX(tx).WherePri(id).Delete()
			if err != nil {
				return gerror.Wrap(err, "删除部门失败")
			}
		}
		return nil
	})
}

// GetDeptTree 获取部门树
func (s *sSysDept) GetDeptTree(ctx context.Context, pid string) ([]*systemdto.DeptTreeNode, error) {
	mod := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Status, consts.StatusEnabled)

	// 如果指定了父ID，只查询该父部门下的子树
	if pid != "" {
		mod = mod.Where(dao.SysDept.Columns().Pid, pid)
	}

	var depts []*entity.SysDept
	err := mod.Order(dao.SysDept.Columns().Sort + " ASC").Scan(&depts)
	if err != nil {
		return nil, gerror.Wrap(err, "查询部门失败")
	}

	// 构建树节点
	nodes := make([]*tree.Node, 0, len(depts))
	for _, dept := range depts {
		node := &tree.Node{
			Id:       dept.Id,
			ParentId: tree.NormalizePid(dept.Pid),
			Name:     dept.Name,
			Data: &systemdto.DeptTreeNode{
				Node:     &tree.Node{},
				Sort:     dept.Sort,
				Status:   dept.Status,
				LeaderId: dept.LeaderId,
			},
		}
		nodes = append(nodes, node)
	}

	// 构建树形结构
	treeNodes := tree.Build(nodes)

	// 转换为部门树节点
	result := make([]*systemdto.DeptTreeNode, 0, len(treeNodes))
	for _, node := range treeNodes {
		result = append(result, s.convertToDeptTreeNode(node))
	}

	return result, nil
}

// convertToDeptTreeNode 转换为部门树节点
func (s *sSysDept) convertToDeptTreeNode(node *tree.Node) *systemdto.DeptTreeNode {
	deptNode := &systemdto.DeptTreeNode{
		Node:   node,
		Sort:   0,
		Status: consts.StatusEnabled,
	}

	if node.Data != nil {
		if data, ok := node.Data.(*systemdto.DeptTreeNode); ok {
			deptNode.Sort = data.Sort
			deptNode.Status = data.Status
			deptNode.LeaderId = data.LeaderId
			deptNode.LeaderName = data.LeaderName
		}
	}

	// 递归转换子节点
	if len(node.Children) > 0 {
		children := make([]*tree.Node, 0, len(node.Children))
		for _, child := range node.Children {
			childNode := s.convertToDeptTreeNode(child)
			children = append(children, childNode.Node)
		}
		deptNode.Node.Children = children
	}

	return deptNode
}

// Status 更新部门状态
func (s *sSysDept) Status(ctx context.Context, in *systemdto.DeptStatusInp) error {
	_, err := dao.SysDept.Ctx(ctx).
		Data(dao.SysDept.Columns().Status, in.Status).
		WherePri(in.Id).
		Update()
	return err
}

// isDescendant 检查 targetId 是否是 ancestorId 的子孙部门
func (s *sSysDept) isDescendant(ctx context.Context, ancestorId, targetId string) (bool, error) {
	var dept *entity.SysDept
	err := dao.SysDept.Ctx(ctx).WherePri(targetId).Scan(&dept)
	if err != nil {
		return false, err
	}
	if dept == nil {
		return false, nil
	}

	// 递归向上查找
	currentPid := dept.Pid
	for currentPid != "" && currentPid != "0" {
		if currentPid == ancestorId {
			return true, nil
		}

		var parent *entity.SysDept
		err = dao.SysDept.Ctx(ctx).Fields(dao.SysDept.Columns().Pid).WherePri(currentPid).Scan(&parent)
		if err != nil || parent == nil {
			break
		}
		currentPid = parent.Pid
	}

	return false, nil
}
