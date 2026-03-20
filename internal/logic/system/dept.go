package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/database/gdb"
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
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysDeptQueryFailed, err)
	}

	return
}

// Detail 获取部门详情
func (s *sSysDept) Detail(ctx context.Context, id string) (res *systemdto.DeptDetailModel, err error) {
	var dept *entity.SysDept
	err = dao.SysDept.Ctx(ctx).WherePri(id).Scan(&dept)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysDeptQueryFailed, err)
	}
	if dept == nil {
		return nil, errs.New(ierrs.ErrSysDeptNotFound)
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
			return errs.Wrap(ierrs.ErrSysDeptParentCheckFailed, err)
		}
		if !exists {
			return errs.New(ierrs.ErrSysDeptParentNotFound)
		}
	}

	// 检查部门名称是否重复（同一父部门下）
	exists, err := dao.SysDept.Ctx(ctx).
		Where(dao.SysDept.Columns().Pid, pid).
		Where(dao.SysDept.Columns().Name, in.Name).
		Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysDeptNameCheckFailed, err)
	}
	if exists {
		return errs.New(ierrs.ErrSysDeptNameExists)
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
		return errs.Wrap(ierrs.ErrSysDeptCreateFailed, err)
	}

	return nil
}

// Update 更新部门
func (s *sSysDept) Update(ctx context.Context, in *systemdto.DeptUpdateInp) error {
	// 检查部门是否存在
	exists, err := dao.SysDept.Ctx(ctx).WherePri(in.Id).Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysDeptCheckFailed, err)
	}
	if !exists {
		return errs.New(ierrs.ErrSysDeptNotFound)
	}

	return dao.SysDept.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 如果修改了父部门
		if in.Pid != nil {
			newPid := tree.NormalizePid(*in.Pid)

			// 检查是否将部门移动到自己或子部门下（循环引用）
			if newPid != "" {
				if newPid == in.Id {
					return errs.New(ierrs.ErrSysDeptMoveSelf)
				}

				// 检查新父部门是否是当前部门的子孙部门
				isDescendant, err := s.isDescendant(ctx, in.Id, newPid)
				if err != nil {
					return errs.Wrap(ierrs.ErrSysDeptCheckFailed, err)
				}
				if isDescendant {
					return errs.New(ierrs.ErrSysDeptMoveDescendant)
				}

				// 检查新父部门是否存在
				exists, err := dao.SysDept.Ctx(ctx).WherePri(newPid).Exist()
				if err != nil {
					return errs.Wrap(ierrs.ErrSysDeptParentCheckFailed, err)
				}
				if !exists {
					return errs.New(ierrs.ErrSysDeptParentNotFound)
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
					return errs.Wrap(ierrs.ErrSysDeptCheckFailed, err)
				}
				pid = dept.Pid
			}

			exists, err := dao.SysDept.Ctx(ctx).
				Where(dao.SysDept.Columns().Pid, pid).
				Where(dao.SysDept.Columns().Name, *in.Name).
				WhereNot(dao.SysDept.Columns().Id, in.Id).
				Exist()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysDeptNameCheckFailed, err)
			}
			if exists {
				return errs.New(ierrs.ErrSysDeptNameExists)
			}
		}

		// 更新部门
		_, err := dao.SysDept.Ctx(ctx).TX(tx).Data(in).WherePri(in.Id).OmitNil().Update()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysDeptUpdateFailed, err)
		}
		return nil
	})
}

// Delete 删除部门
func (s *sSysDept) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return errs.New(ierrs.ErrSysDeptDeleteSelectionReq)
	}

	return dao.SysDept.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			// 检查是否有子部门
			hasChildren, err := dao.SysDept.Ctx(ctx).
				Where(dao.SysDept.Columns().Pid, id).
				Exist()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysDeptChildrenCheckFailed, err)
			}
			if hasChildren {
				return errs.New(ierrs.ErrSysDeptChildrenExists)
			}

			// 检查是否有用户
			hasUsers, err := dao.SysUserDept.Ctx(ctx).
				Where(dao.SysUserDept.Columns().DeptId, id).
				Exist()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysDeptUsersCheckFailed, err)
			}
			if hasUsers {
				return errs.New(ierrs.ErrSysDeptUsersExists)
			}

			// 删除部门
			_, err = dao.SysDept.Ctx(ctx).TX(tx).WherePri(id).Delete()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysDeptDeleteFailed, err)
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
		return nil, errs.Wrap(ierrs.ErrSysDeptQueryFailed, err)
	}

	leaderNameMap := make(map[string]string)
	leaderIdSet := make(map[string]struct{})
	leaderIds := make([]string, 0)
	for _, dept := range depts {
		if dept == nil || dept.LeaderId == "" {
			continue
		}
		if _, ok := leaderIdSet[dept.LeaderId]; ok {
			continue
		}
		leaderIdSet[dept.LeaderId] = struct{}{}
		leaderIds = append(leaderIds, dept.LeaderId)
	}
	if len(leaderIds) > 0 {
		var leaders []*entity.SysUser
		if err = dao.SysUser.Ctx(ctx).
			Fields(dao.SysUser.Columns().Id, dao.SysUser.Columns().Realname).
			WhereIn(dao.SysUser.Columns().Id, leaderIds).
			Scan(&leaders); err != nil {
			return nil, errs.Wrap(ierrs.ErrSysDeptQueryFailed, err)
		}
		for _, leader := range leaders {
			if leader == nil {
				continue
			}
			leaderNameMap[leader.Id] = leader.Realname
		}
	}

	// 构建树节点
	nodes := make([]*tree.Node, 0, len(depts))
	for _, dept := range depts {
		node := &tree.Node{
			Id:       dept.Id,
			ParentId: tree.NormalizePid(dept.Pid),
			Name:     dept.Name,
			Data: &systemdto.DeptTreeNode{
				Node:       &tree.Node{},
				Sort:       dept.Sort,
				Status:     dept.Status,
				LeaderId:   dept.LeaderId,
				LeaderName: leaderNameMap[dept.LeaderId],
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
	if err != nil {
		return errs.Wrap(ierrs.ErrSysDeptStatusUpdateFailed, err)
	}
	return nil
}

// isDescendant 检查 targetId 是否是 ancestorId 的子孙部门
func (s *sSysDept) isDescendant(ctx context.Context, ancestorId, targetId string) (bool, error) {
	var dept *entity.SysDept
	err := dao.SysDept.Ctx(ctx).WherePri(targetId).Scan(&dept)
	if err != nil {
		return false, errs.Wrap(ierrs.ErrSysDeptDescendantCheckFailed, err)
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
		if err != nil {
			return false, errs.Wrap(ierrs.ErrSysDeptDescendantCheckFailed, err)
		}
		if parent == nil {
			break
		}
		currentPid = parent.Pid
	}

	return false, nil
}
