package itree

import (
	"context"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/utility/tree"
	"iTi-FrameGo/utility/validate"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// TreeDao 树结构数据访问层
type TreeDao struct {
	config *TreeConfig
	dao    iorm.DaoInstance // 绑定的 DAO 实例（可选，通过 For() 方法设置）
}

// NewTreeDao 创建新的树DAO实例，使用默认配置
func NewTreeDao() *TreeDao {
	return &TreeDao{
		config: DefaultTreeConfig(),
	}
}

// NewTreeDaoWithConfig 使用自定义配置创建树DAO实例
func NewTreeDaoWithConfig(config *TreeConfig) *TreeDao {
	if config == nil {
		config = DefaultTreeConfig()
	}
	return &TreeDao{
		config: config,
	}
}

// For 绑定 DAO 实例
// 绑定后，后续调用可以省略 dao 参数
func (t *TreeDao) For(dao iorm.DaoInstance) *TreeDao {
	t.dao = dao
	return t
}

func (t *TreeDao) GetConfig() *TreeConfig {
	return t.config
}

// ensureDao 确保 dao 已绑定
func (t *TreeDao) ensureDao() (iorm.DaoInstance, error) {
	if t.dao == nil {
		return nil, gerror.New("请先使用 For() 方法绑定 DAO")
	}
	return t.dao, nil
}

// validateTreeFields 验证表字段是否存在
func (t *TreeDao) validateTreeFields(ctx context.Context, dao iorm.DaoInstance) error {
	fields, err := iorm.GetFieldsToSlice(ctx, dao)
	if err != nil {
		return gerror.Wrap(err, "获取表字段失败")
	}

	requiredFields := []string{t.config.IdField, t.config.PidField, t.config.PathField, t.config.DepthField}
	for _, field := range requiredFields {
		if !validate.InSlice(fields, field) {
			return gerror.Newf("树表必须包含`%s`字段", field)
		}
	}
	return nil
}

// getNodeById 根据ID获取节点
func (t *TreeDao) getNodeById(ctx context.Context, dao iorm.DaoInstance, id any) (g.Map, error) {
	var result g.Map
	err := dao.Ctx(ctx).Where(t.config.IdField, id).Scan(&result)
	if err != nil {
		return nil, gerror.Wrapf(err, "查询节点失败，ID: %v", id)
	}
	if len(result) == 0 {
		return nil, gerror.Newf("节点不存在，ID: %v", id)
	}
	return result, nil
}

// normalizePid 标准化 pid 值（nil, "", "0" 都视为根节点）
func (t *TreeDao) normalizePid(pid any) string {
	return tree.NormalizePid(pid)
}

// calculatePath 计算新节点的路径和深度
func (t *TreeDao) calculatePath(ctx context.Context, dao iorm.DaoInstance, pid any) (path string, depth int, err error) {
	pidStr := t.normalizePid(pid)
	if pidStr == "" {
		return "/", 0, nil
	}

	parent, err := t.getNodeById(ctx, dao, pidStr)
	if err != nil {
		return "", 0, gerror.Wrapf(err, "获取父节点失败，PID: %v", pidStr)
	}

	parentPath := gconv.String(parent[t.config.PathField])
	parentDepth := gconv.Int(parent[t.config.DepthField])
	path = tree.BuildPath(parentPath, pidStr)
	depth = tree.CalculateDepth(parentDepth)

	return path, depth, nil
}

// getPathArray 解析路径为ID数组
func (t *TreeDao) getPathArray(path string) []string {
	return tree.GetPathArray(path)
}

// normalizeRootPid 标准化根节点PID
func (t *TreeDao) normalizeRootPid(rootPid any) string {
	return tree.NormalizeRootPid(rootPid)
}

// isRootNode 判断是否为根节点
func (t *TreeDao) isRootNode(pidStr, rootPidStr string) bool {
	return tree.IsRootNode(pidStr, rootPidStr)
}

// Create 创建节点，自动计算 path 和 depth（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) Create(ctx context.Context, data any, pid any) (any, error) {
	return t.CreateAutoSort(ctx, data, pid, nil)
}

// CreateAutoSort 创建节点，自动计算 path 和 depth，并支持自动设置 sort 字段值（需要先调用 For() 方法绑定 DAO）
// sortHook: sort hook，用于自动设置 sort 字段值（零值 gdb.HookHandler{} 表示不使用）
func (t *TreeDao) CreateAutoSort(ctx context.Context, data any, pid any, sortHook *gdb.HookHandler) (any, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	path, depth, err := t.calculatePath(ctx, dao, pid)
	if err != nil {
		return nil, err
	}

	dataMap := gconv.Map(data)
	if dataMap == nil {
		dataMap = make(g.Map)
	}

	normalizedPid := t.normalizePid(pid)
	dataMap[t.config.PidField] = normalizedPid
	dataMap[t.config.PathField] = path
	dataMap[t.config.DepthField] = depth

	// 构建插入模型
	insertModel := dao.Ctx(ctx).Data(dataMap)

	// 如果传入了 sort hook，则应用它
	if sortHook != nil {
		insertModel = insertModel.Hook(*sortHook)
	}

	result, err := insertModel.Insert()
	if err != nil {
		return nil, gerror.Wrap(err, "创建节点失败")
	}

	id, err := result.LastInsertId()
	if err != nil {
		if idVal, ok := dataMap[t.config.IdField]; ok {
			return idVal, nil
		}
		return nil, gerror.Wrap(err, "获取插入ID失败")
	}

	return id, nil
}

// Update 更新节点，pid 改变时自动更新子树（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) Update(ctx context.Context, id any, data any, newPid any) error {
	dao, err := t.ensureDao()
	if err != nil {
		return err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return err
	}

	current, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return err
	}

	currentPid := current[t.config.PidField]
	currentPath := gconv.String(current[t.config.PathField])
	currentDepth := gconv.Int(current[t.config.DepthField])

	dataMap := gconv.Map(data)
	if dataMap == nil {
		dataMap = make(g.Map)
	}

	currentPidStr := t.normalizePid(currentPid)
	newPidStr := t.normalizePid(newPid)

	if currentPidStr != newPidStr {
		if err := t.checkCircularReference(ctx, id, newPid); err != nil {
			return err
		}

		newPath, newDepth, err := t.calculatePath(ctx, dao, newPid)
		if err != nil {
			return err
		}

		dataMap[t.config.PidField] = newPidStr
		dataMap[t.config.PathField] = newPath
		dataMap[t.config.DepthField] = newDepth

		if err := t.updateDescendantsPath(ctx, dao, currentPath, newPath, currentDepth, newDepth); err != nil {
			return gerror.Wrap(err, "更新子孙节点路径失败")
		}
	}

	_, err = dao.Ctx(ctx).Where(t.config.IdField, id).Data(dataMap).Update()
	if err != nil {
		return gerror.Wrap(err, "更新节点失败")
	}

	return nil
}

// checkCircularReference 检查循环引用
// 防止将节点移动到自己的后代或将自己设为自己的父节点
func (t *TreeDao) checkCircularReference(ctx context.Context, id any, newPid any) error {
	idStr := gconv.String(id)
	newPidStr := gconv.String(newPid)

	// 检查是否试图将自己设为自己的父节点
	if idStr == newPidStr {
		return gerror.New("不能将父节点设为自己")
	}

	// 如果新父节点为空（根节点），则不存在循环引用
	if newPidStr == "" {
		return nil
	}

	// 检查是否试图将节点移动到自己的后代
	descendants, err := t.GetDescendants(ctx, id)
	if err != nil {
		return err
	}

	for _, desc := range descendants {
		descId := gconv.String(desc[t.config.IdField])
		if descId == newPidStr {
			return gerror.New("不能将节点移动到自己的后代")
		}
	}

	return nil
}

// updateDescendantsPath 批量更新后代节点的路径
func (t *TreeDao) updateDescendantsPath(ctx context.Context, dao iorm.DaoInstance, oldPath string, newPath string, oldDepth int, newDepth int) error {
	oldPathLike := tree.GetPathLikePattern(oldPath)
	var descendants []g.Map
	err := dao.Ctx(ctx).WhereLike(t.config.PathField, oldPathLike).Scan(&descendants)
	if err != nil {
		return gerror.Wrap(err, "查询后代节点失败")
	}

	if len(descendants) == 0 {
		return nil
	}

	// 批量更新后代节点的路径和深度
	for _, desc := range descendants {
		descPath := gconv.String(desc[t.config.PathField])
		descDepth := gconv.Int(desc[t.config.DepthField])

		// 替换路径前缀
		newDescPath := tree.ReplacePathPrefix(oldPath, newPath, descPath)
		// 计算新的深度（保持相对深度差不变）
		newDescDepth := tree.CalculateNewDepth(descDepth, oldDepth, newDepth)

		_, err = dao.Ctx(ctx).
			Where(t.config.IdField, desc[t.config.IdField]).
			Data(g.Map{
				t.config.PathField:  newDescPath,
				t.config.DepthField: newDescDepth,
			}).
			Update()
		if err != nil {
			return gerror.Wrapf(err, "更新后代节点失败，ID: %v", desc[t.config.IdField])
		}
	}

	return nil
}

// Delete 删除节点及所有子孙（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) Delete(ctx context.Context, id any) error {
	dao, err := t.ensureDao()
	if err != nil {
		return err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return err
	}

	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return err
	}

	path := gconv.String(node[t.config.PathField])
	pathLike := tree.GetPathLikePattern(path)
	_, err = dao.Ctx(ctx).WhereLike(t.config.PathField, pathLike).Delete()
	if err != nil {
		return gerror.Wrap(err, "删除节点及子孙失败")
	}

	return nil
}

// DeleteWithMove 删除节点，但将子孙节点移动到父级（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) DeleteWithMove(ctx context.Context, id any) error {
	dao, err := t.ensureDao()
	if err != nil {
		return err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return err
	}

	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return err
	}

	pid := node[t.config.PidField]
	currentPath := gconv.String(node[t.config.PathField])
	currentDepth := gconv.Int(node[t.config.DepthField])
	normalizedPid := t.normalizePid(pid)

	var children []g.Map
	err = dao.Ctx(ctx).Where(t.config.PidField, id).Scan(&children)
	if err != nil {
		return gerror.Wrap(err, "查询子节点失败")
	}

	newParentPath, newParentDepth, err := t.calculatePath(ctx, dao, normalizedPid)
	if err != nil {
		return err
	}

	// 更新所有子节点及其后代
	for _, child := range children {
		childId := child[t.config.IdField]
		childPath := gconv.String(child[t.config.PathField])
		childDepth := gconv.Int(child[t.config.DepthField])

		// 替换路径前缀
		newChildPath := tree.ReplacePathPrefix(currentPath, newParentPath, childPath)
		// 计算新的深度（保持相对深度差不变）
		newChildDepth := tree.CalculateNewDepth(childDepth, currentDepth, newParentDepth)

		// 更新子节点
		_, err = dao.Ctx(ctx).
			Where(t.config.IdField, childId).
			Data(g.Map{
				t.config.PidField:   normalizedPid,
				t.config.PathField:  newChildPath,
				t.config.DepthField: newChildDepth,
			}).
			Update()
		if err != nil {
			return gerror.Wrapf(err, "更新子节点失败，ID: %v", childId)
		}

		// 递归更新子节点的所有后代
		if err = t.updateDescendantsPath(ctx, dao, childPath, newChildPath, childDepth, newChildDepth); err != nil {
			return err
		}
	}

	_, err = dao.Ctx(ctx).Where(t.config.IdField, id).Delete()
	if err != nil {
		return gerror.Wrap(err, "删除节点失败")
	}

	return nil
}

// Move 移动节点到新父级（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) Move(ctx context.Context, id any, newPid any) error {
	dao, err := t.ensureDao()
	if err != nil {
		return err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return err
	}

	current, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return err
	}

	currentPid := current[t.config.PidField]
	currentPath := gconv.String(current[t.config.PathField])
	currentDepth := gconv.Int(current[t.config.DepthField])

	currentPidStr := t.normalizePid(currentPid)
	newPidStr := t.normalizePid(newPid)

	if currentPidStr == newPidStr {
		return nil
	}

	if err := t.checkCircularReference(ctx, id, newPidStr); err != nil {
		return err
	}

	newPath, newDepth, err := t.calculatePath(ctx, dao, newPidStr)
	if err != nil {
		return err
	}

	_, err = dao.Ctx(ctx).
		Where(t.config.IdField, id).
		Data(g.Map{
			t.config.PidField:   newPidStr,
			t.config.PathField:  newPath,
			t.config.DepthField: newDepth,
		}).
		Update()
	if err != nil {
		return gerror.Wrap(err, "移动节点失败")
	}

	if err := t.updateDescendantsPath(ctx, dao, currentPath, newPath, currentDepth, newDepth); err != nil {
		return gerror.Wrap(err, "更新子孙节点路径失败")
	}

	return nil
}

// GetDescendants 获取所有后代节点（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetDescendants(ctx context.Context, id any) ([]g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return nil, err
	}

	path := gconv.String(node[t.config.PathField])
	pathLike := tree.GetPathLikePattern(path)
	var descendants []g.Map
	err = dao.Ctx(ctx).
		WhereLike(t.config.PathField, pathLike).
		WhereNot(t.config.IdField, id).
		Scan(&descendants)
	if err != nil {
		return nil, gerror.Wrap(err, "查询后代节点失败")
	}

	return descendants, nil
}

// GetAncestors 获取所有祖先节点（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetAncestors(ctx context.Context, id any) ([]g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return nil, err
	}

	path := gconv.String(node[t.config.PathField])
	ancestorIds := t.getPathArray(path)
	if len(ancestorIds) == 0 {
		return []g.Map{}, nil
	}

	return t.getNodesByIdsInOrder(ctx, dao, ancestorIds)
}

// IsAncestor 判断 ancestorId 是否为 descendantId 的祖先（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) IsAncestor(ctx context.Context, ancestorId any, descendantId any) (bool, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return false, err
	}
	descendant, err := t.getNodeById(ctx, dao, descendantId)
	if err != nil {
		return false, err
	}

	descendantPath := gconv.String(descendant[t.config.PathField])
	ancestorIdStr := gconv.String(ancestorId)

	pathArray := t.getPathArray(descendantPath)
	for _, idStr := range pathArray {
		if idStr == ancestorIdStr {
			return true, nil
		}
	}

	return false, nil
}

// IsDescendant 判断 descendantId 是否为 ancestorId 的后代（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) IsDescendant(ctx context.Context, descendantId any, ancestorId any) (bool, error) {
	return t.IsAncestor(ctx, ancestorId, descendantId)
}

// GetTree 获取树结构（迭代构建，返回 g.Map，需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetTree(ctx context.Context, rootPid any) ([]g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	var allNodes []g.Map
	if err := dao.Ctx(ctx).OrderAsc(t.config.DepthField).OrderAsc(t.config.IdField).Scan(&allNodes); err != nil {
		return nil, gerror.Wrap(err, "查询所有节点失败")
	}

	if len(allNodes) == 0 {
		return []g.Map{}, nil
	}

	nodeMap := make(map[string]g.Map, len(allNodes))
	for _, node := range allNodes {
		idStr := gconv.String(node[t.config.IdField])
		nodeMap[idStr] = node
		node[t.config.ChildrenField] = []g.Map{}
	}

	rootPidStr := t.normalizeRootPid(rootPid)
	var rootNodes []g.Map
	for _, node := range allNodes {
		pidStr := gconv.String(node[t.config.PidField])
		if t.isRootNode(pidStr, rootPidStr) {
			rootNodes = append(rootNodes, node)
		} else if parent, ok := nodeMap[pidStr]; ok {
			children := parent[t.config.ChildrenField].([]g.Map)
			parent[t.config.ChildrenField] = append(children, node)
		}
	}

	return rootNodes, nil
}

// GetPath 获取节点路径数组（从根到当前节点，需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetPath(ctx context.Context, id any) ([]g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return nil, err
	}

	path := gconv.String(node[t.config.PathField])
	ancestorIds := t.getPathArray(path)

	// 如果没有祖先节点，只返回当前节点
	if len(ancestorIds) == 0 {
		return []g.Map{node}, nil
	}

	// 获取祖先节点（按路径顺序）
	ancestors, err := t.getNodesByIdsInOrder(ctx, dao, ancestorIds)
	if err != nil {
		return nil, err
	}

	// 将当前节点追加到末尾
	return append(ancestors, node), nil
}

// getNodesByIdsInOrder 根据ID数组按顺序获取节点
func (t *TreeDao) getNodesByIdsInOrder(ctx context.Context, dao iorm.DaoInstance, ids []string) ([]g.Map, error) {
	if len(ids) == 0 {
		return []g.Map{}, nil
	}

	var nodes []g.Map
	err := dao.Ctx(ctx).WhereIn(t.config.IdField, ids).Scan(&nodes)
	if err != nil {
		return nil, gerror.Wrap(err, "查询节点失败")
	}

	// 创建ID到节点的映射
	nodeMap := make(map[string]g.Map, len(nodes))
	for _, node := range nodes {
		idStr := gconv.String(node[t.config.IdField])
		nodeMap[idStr] = node
	}

	// 按照ID数组的顺序构建结果
	result := make([]g.Map, 0, len(ids))
	for _, idStr := range ids {
		if node, ok := nodeMap[idStr]; ok {
			result = append(result, node)
		}
	}

	return result, nil
}

// GetChildren 获取直接子节点（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetChildren(ctx context.Context, id any) ([]g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	var children []g.Map
	err = dao.Ctx(ctx).Where(t.config.PidField, id).Scan(&children)
	if err != nil {
		return nil, gerror.Wrap(err, "查询子节点失败")
	}

	return children, nil
}

// GetParent 获取父节点（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetParent(ctx context.Context, id any) (g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return nil, err
	}

	pid := node[t.config.PidField]
	normalizedPid := t.normalizePid(pid)
	if normalizedPid == "" {
		return nil, nil
	}

	parent, err := t.getNodeById(ctx, dao, normalizedPid)
	if err != nil {
		return nil, err
	}

	return parent, nil
}

// GetSiblings 获取兄弟节点（不包括自己，需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetSiblings(ctx context.Context, id any) ([]g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	if err := t.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return nil, err
	}

	pid := node[t.config.PidField]
	var siblings []g.Map
	err = dao.Ctx(ctx).
		Where(t.config.PidField, pid).
		WhereNot(t.config.IdField, id).
		Scan(&siblings)
	if err != nil {
		return nil, gerror.Wrap(err, "查询兄弟节点失败")
	}

	return siblings, nil
}

// GetDepth 获取节点深度（需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetDepth(ctx context.Context, id any) (int, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return 0, err
	}
	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return 0, err
	}
	return gconv.Int(node[t.config.DepthField]), nil
}

// GetRoot 获取根节点（深度为0的节点，需要先调用 For() 方法绑定 DAO）
func (t *TreeDao) GetRoot(ctx context.Context, id any) (g.Map, error) {
	dao, err := t.ensureDao()
	if err != nil {
		return nil, err
	}
	node, err := t.getNodeById(ctx, dao, id)
	if err != nil {
		return nil, err
	}

	path := gconv.String(node[t.config.PathField])
	if path == "" || path == "/" {
		return node, nil
	}

	pathArray := t.getPathArray(path)
	if len(pathArray) == 0 {
		return node, nil
	}

	rootId := pathArray[0]
	root, err := t.getNodeById(ctx, dao, rootId)
	if err != nil {
		return nil, err
	}

	return root, nil
}
