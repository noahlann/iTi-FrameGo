package handler

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/utility/db"
	entityUtil "iTi-FrameGo/utility/entity"
	"regexp"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gutil"
)

// ISorter 排序器接口，实现该接口即可使用Handler匹配排序，支持多字段排序
type ISorter interface {
	GetSorters() []*basedto.Sorter
}

// Sorter 排序器
func Sorter(in ISorter) func(m *gdb.Model) *gdb.Model {
	return func(m *gdb.Model) *gdb.Model {
		masterTable, ts := entityUtil.GetModelTable(m)
		fields, err := m.TableFields(masterTable)
		if err != nil {
			g.Log().Panicf(m.GetCtx(), "failed to sorter TableFields err:%+v", err)
		}

		sorters := in.GetSorters()
		aliases := extractTableAliases(ts)
		if len(aliases) > 0 {
			var newSorters []*basedto.Sorter
			var removeIndex []int
			for as, table := range aliases {
				// 关联表
				fds, err := m.TableFields(table)
				if err != nil {
					g.Log().Panicf(m.GetCtx(), "failed to sorter TableFields err2:%+v", err)
				}

				var sorter2 []*basedto.Sorter
				for k, sorter := range sorters {
					as2 := as
					if gstr.Contains(sorter.Field, `.`) {
						as2 += "."
					}
					if gstr.HasPrefix(sorter.Field, as2) {
						sorter2 = append(sorter2, &basedto.Sorter{
							Field: gstr.Replace(sorter.Field, as2, ""),
							Order: sorter.Order,
						})
						removeIndex = append(removeIndex, k)
					}
				}

				if len(sorter2) > 0 {
					sorter2 = mappingAndFilterToTableFields(fds, sorter2)
					for _, v := range sorter2 {
						v.Field = db.QuoteField(as, v.Field)
					}
					newSorters = append(newSorters, sorter2...)
				}
			}

			// 移除关联表字段
			sorters = mappingAndFilterToTableFields(fields, removeSorterIndexes(sorters, removeIndex))
			for _, v := range sorters {
				v.Field = db.QuoteField(masterTable, v.Field)
			}

			sorters = append(newSorters, sorters...)
		} else {
			// 单表
			sorters = mappingAndFilterToTableFields(fields, sorters)
			for _, v := range sorters {
				v.Field = db.QuoteField(masterTable, v.Field)
			}
		}

		hasSort := false
		for _, sorter := range sorters {
			if len(sorter.Field) == 0 {
				continue
			}

			switch sorter.Order {
			case "desc": // 降序
				hasSort = true
				m = m.OrderDesc(sorter.Field)
			case "asc": // 升序
				hasSort = true
				m = m.OrderAsc(sorter.Field)
			default:
				continue
			}
		}

		if hasSort {
			return m
		}

		// 不存在排序条件，默认使用主表主键做降序排序
		var pk string
		for name, field := range fields {
			if gstr.ContainsI(gstr.ToUpper(field.Key), gstr.ToUpper(consts.IndexPK)) {
				pk = name
				break
			}
		}

		// 没有主键
		if len(pk) == 0 {
			return m
		}

		// 存在别名，优先匹配别名
		if len(aliases) > 0 {
			for as, table := range aliases {
				if table == masterTable {
					return m.OrderDesc(db.QuoteField(as, pk))
				}
			}
		}
		return m.OrderDesc(db.QuoteField(masterTable, pk))
	}
}

// extractTableAliases 解析关联条件中的关联表别名
func extractTableAliases(ts string) map[string]string {
	re := regexp.MustCompile("`?([^`\\s]+)`?\\s+AS\\s+`?([^`\\s]+)`?\\s")
	matches := re.FindAllStringSubmatch(ts, -1)

	result := make(map[string]string)
	for _, match := range matches {
		result[match[2]] = match[1]
	}
	return result
}

// removeSorterIndexes 移除指定索引的排序器
func removeSorterIndexes(slice []*basedto.Sorter, indexes []int) []*basedto.Sorter {
	removed := make([]*basedto.Sorter, 0)
	indexMap := make(map[int]bool)

	for _, index := range indexes {
		indexMap[index] = true
	}

	for i, value := range slice {
		if !indexMap[i] {
			removed = append(removed, value)
		}
	}
	return removed
}

// mappingAndFilterToTableFields 将排序字段映射为实际的表字段
func mappingAndFilterToTableFields(fieldsMap map[string]*gdb.TableField, sorters []*basedto.Sorter) (ser []*basedto.Sorter) {
	if len(fieldsMap) == 0 {
		return
	}

	var fields []string
	for _, v := range sorters {
		fields = append(fields, v.Field)
	}

	fieldsKeyMap := make(map[string]interface{}, len(fieldsMap))
	for k := range fieldsMap {
		fieldsKeyMap[k] = nil
	}

	var inputFieldsArray = gstr.SplitAndTrim(gstr.Join(fields, ","), ",")
	for _, field := range inputFieldsArray {
		if _, ok := fieldsKeyMap[field]; ok {
			continue
		}

		if !gregex.IsMatchString(`^[\w\-]+$`, field) {
			continue
		}

		if foundKey, _ := gutil.MapPossibleItemByKey(fieldsKeyMap, field); foundKey != "" {
			for _, v := range sorters {
				if v.Field == field {
					v.Field = foundKey
				}
			}
		}
	}
	return sorters
}
