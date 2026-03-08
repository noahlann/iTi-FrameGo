package tree

import (
	"strings"

	"github.com/gogf/gf/v2/util/gconv"
)

// Node 树节点结构
type Node struct {
	Id       string  `json:"id"`       // 节点ID
	ParentId string  `json:"parentId"` // 父节点ID
	Name     string  `json:"name"`     // 节点名称
	Children []*Node `json:"children"` // 子节点列表
	Data     any     `json:"data"`     // 节点数据
}

// Build 构建树形结构
func Build(nodes []*Node) []*Node {
	if len(nodes) == 0 {
		return []*Node{}
	}

	// 创建ID到节点的映射
	nodeMap := make(map[string]*Node)
	for _, node := range nodes {
		nodeMap[node.Id] = node
		node.Children = []*Node{} // 初始化子节点列表
	}

	// 构建树形结构
	roots := make([]*Node, 0)
	for _, node := range nodes {
		if node.ParentId == "" || node.ParentId == "0" {
			// 根节点
			roots = append(roots, node)
		} else {
			// 非根节点，添加到父节点的子节点列表
			if parent, ok := nodeMap[node.ParentId]; ok {
				parent.Children = append(parent.Children, node)
			}
		}
	}

	return roots
}

// NormalizePid 标准化 pid 值（nil, "", "0" 都视为根节点）
// 用于统一处理树结构中的父节点ID，将 nil、空字符串和 "0" 都转换为空字符串表示根节点
func NormalizePid(pid any) string {
	if pid == nil {
		return ""
	}
	pidStr := gconv.String(pid)
	if pidStr == "" || pidStr == "0" {
		return ""
	}
	return pidStr
}

// NormalizeRootPid 标准化根节点PID
// 与 NormalizePid 功能相同，但语义更明确，用于根节点判断场景
func NormalizeRootPid(rootPid any) string {
	return NormalizePid(rootPid)
}

// IsRootNode 判断是否为根节点
// pidStr: 当前节点的父节点ID字符串
// rootPidStr: 根节点的父节点ID字符串（通常为空字符串）
// 返回 true 表示当前节点是根节点
func IsRootNode(pidStr, rootPidStr string) bool {
	return pidStr == rootPidStr || (rootPidStr == "" && (pidStr == "" || pidStr == "0"))
}

// GetPathArray 解析路径为ID数组
// path: 路径字符串，格式如 "/1/2/3/" 或 "1/2/3"
// 返回路径中所有节点ID的数组，如果路径为空或只有 "/"，返回空数组
func GetPathArray(path string) []string {
	if path == "" || path == "/" {
		return []string{}
	}
	path = strings.Trim(path, "/")
	if path == "" {
		return []string{}
	}
	return strings.Split(path, "/")
}

// BuildPath 构建路径字符串
// parentPath: 父节点路径，如 "/1/2/"
// nodeId: 当前节点ID
// 返回新的路径字符串，如 "/1/2/3/"
func BuildPath(parentPath string, nodeId any) string {
	nodeIdStr := gconv.String(nodeId)
	if parentPath == "" || parentPath == "/" {
		return "/" + nodeIdStr + "/"
	}
	return parentPath + nodeIdStr + "/"
}

// CalculateDepth 计算节点深度
// parentDepth: 父节点深度，根节点为 0
// 返回当前节点深度（父节点深度 + 1）
func CalculateDepth(parentDepth int) int {
	return parentDepth + 1
}

// IsValidPath 验证路径格式是否有效
// path: 路径字符串
// 返回 true 表示路径格式有效
func IsValidPath(path string) bool {
	if path == "" {
		return false
	}
	// 路径应该以 / 开头和结尾，或者为空字符串（根节点）
	if path != "/" && (!strings.HasPrefix(path, "/") || !strings.HasSuffix(path, "/")) {
		return false
	}
	return true
}

// GetPathLikePattern 获取路径的 LIKE 查询模式
// path: 路径字符串
// 返回用于 LIKE 查询的模式字符串，如 "/1/2/%"
func GetPathLikePattern(path string) string {
	if path == "" || path == "/" {
		return "%"
	}
	return path + "%"
}

// ReplacePathPrefix 替换路径前缀
// oldPath: 旧路径前缀，如 "/1/2/"
// newPath: 新路径前缀，如 "/3/4/"
// currentPath: 当前完整路径，如 "/1/2/5/"
// 返回替换后的路径，如 "/3/4/5/"
func ReplacePathPrefix(oldPath, newPath, currentPath string) string {
	return strings.Replace(currentPath, oldPath, newPath, 1)
}

// CalculateNewDepth 计算新深度
// currentDepth: 当前深度
// oldDepth: 旧父节点深度
// newDepth: 新父节点深度
// 返回计算后的新深度（保持相对深度差不变）
func CalculateNewDepth(currentDepth, oldDepth, newDepth int) int {
	return currentDepth - oldDepth + newDepth
}
