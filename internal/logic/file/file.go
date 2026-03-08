package file

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/iorm/handler"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/format"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type sFile struct{}

func NewFile() *sFile {
	return &sFile{}
}

func init() {
	service.RegisterFile(NewFile())
}

// Model 文件Orm模型
func (s *sFile) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysFile.Ctx(ctx), option...)
}

// ListOrPage 获取文件列表或分页
func (s *sFile) ListOrPage(ctx context.Context, in *systemdto.FileQueryInp) (list []*systemdto.FileItem, totalCount int, err error) {
	var (
		cols = dao.SysFile.Columns()
		m    = dao.SysFile.Ctx(ctx)
	)

	// 关键字搜索
	if in.Filename != "" {
		m = m.WhereLike(cols.Filename, "%"+in.Filename+"%")
	}

	// 驱动筛选
	m = m.Where(cols.Driver, in.Driver).
		Where(cols.Kind, in.Kind).
		Where(cols.Extension, in.Extension).
		Where(cols.CreatedBy, in.CreatedBy).
		Where(cols.Status, *in.Status)

	// 创建时间范围
	if len(in.CreatedAt) == 2 {
		m = m.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 排序
	m = m.Order(cols.CreatedAt + " DESC").
		OmitEmptyWhere().OmitNilWhere()

	// 分页或列表
	var entities []*entity.SysFile
	if in.Pagination() {
		err = m.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&entities, &totalCount, false)
	} else {
		err = m.Limit(consts.DefaultLimit).Scan(&entities)
	}

	// 转换为输出模型
	list = make([]*systemdto.FileItem, 0, len(entities))
	for _, e := range entities {
		item := &systemdto.FileItem{}
		if err = gconv.Struct(e, item); err != nil {
			return nil, 0, err
		}
		// 生成访问URL
		url, _ := storager.GetObjectURL(ctx, e.FilePath, e.Driver,
			storager.WithAccessType(consts.FileAccessPublic),
			storager.WithExpireSeconds(0))
		if url == "" {
			url = e.FilePath
		}
		item.Url = url
		list = append(list, item)
	}

	return list, totalCount, nil
}

// Detail 获取文件详情
func (s *sFile) Detail(ctx context.Context, id string) (res *systemdto.FileDetailModel, err error) {
	var entity *entity.SysFile
	if err = dao.SysFile.Ctx(ctx).WherePri(id).Scan(&entity); err != nil {
		return nil, err
	}

	if entity == nil {
		return nil, gerror.NewCode(gcode.CodeNotFound, "文件不存在")
	}

	url, _ := storager.GetObjectURL(ctx, entity.FilePath, entity.Driver,
		storager.WithAccessType(consts.FileAccessPublic),
		storager.WithExpireSeconds(0))
	if url == "" {
		url = entity.FilePath
	}
	res = &systemdto.FileDetailModel{
		SysFile:      entity,
		Url:          url,
		FileSizeText: format.FileSize(entity.FileSize),
	}

	// 获取创建人和更新人名称（可选）
	if entity.CreatedBy != "" {
		if user, _ := service.SysUser().GetFullUser(ctx, entity.CreatedBy); user != nil {
			res.CreatorName = user.Realname
			if res.CreatorName == "" {
				res.CreatorName = user.Username
			}
		}
	}

	if entity.UpdatedBy != "" {
		if user, _ := service.SysUser().GetFullUser(ctx, entity.UpdatedBy); user != nil {
			res.UpdaterName = user.Realname
			if res.UpdaterName == "" {
				res.UpdaterName = user.Username
			}
		}
	}

	return res, nil
}

// Update 更新文件
func (s *sFile) Update(ctx context.Context, in *systemdto.FileUpdateInp) error {
	// 检查文件是否存在
	exists, err := dao.SysFile.Ctx(ctx).WherePri(in.Id).Exist()
	if err != nil {
		return err
	}
	if !exists {
		return gerror.NewCode(gcode.CodeNotFound, "文件不存在")
	}

	// 构建更新数据
	data := g.Map{
		dao.SysFile.Columns().UpdatedBy: token.UserId(ctx),
	}

	if in.Remark != "" {
		data[dao.SysFile.Columns().Remark] = in.Remark
	}

	if in.Status != nil {
		data[dao.SysFile.Columns().Status] = *in.Status
	}

	_, err = dao.SysFile.Ctx(ctx).
		WherePri(in.Id).
		Data(data).
		OmitEmptyData().
		Update()

	return err
}

// Delete 删除文件
func (s *sFile) Delete(ctx context.Context, in *basedto.IdsInp) error {
	if len(in.Ids) == 0 {
		return gerror.New("请选择要删除的文件")
	}

	// 检查权限：只能删除自己上传的文件，或者管理员可以删除所有
	// userId := token.UserId(ctx)

	// TODO 判断管理员
	// cUser, err := token.FullUser(ctx)
	// if err != nil {
	// 	return err
	// }

	// 这里可以添加权限检查逻辑
	// 例如：检查是否是管理员，或者检查文件的 created_by 是否是当前用户

	_, err := dao.SysFile.Ctx(ctx).
		WhereIn(dao.SysFile.Columns().Id, in.Ids).
		Delete()

	return err
}

// Stats 文件统计
func (s *sFile) Stats(ctx context.Context) (*systemdto.FileStatsModel, error) {
	var (
		cols = dao.SysFile.Columns()
		res  = &systemdto.FileStatsModel{
			DriverStats: make([]*systemdto.DriverStat, 0),
			KindStats:   make([]*systemdto.KindStat, 0),
		}
	)

	// 总数和总大小
	type TotalResult struct {
		TotalCount int64 `json:"totalCount"`
		TotalSize  int64 `json:"totalSize"`
	}
	var total TotalResult
	err := dao.SysFile.Ctx(ctx).
		Fields("COUNT(*) as totalCount, IFNULL(SUM(file_size), 0) as totalSize").
		Where(cols.Status, consts.StatusEnabled).
		Scan(&total)
	if err != nil {
		return nil, err
	}
	res.TotalCount = total.TotalCount
	res.TotalSize = total.TotalSize

	// 按驱动统计
	err = dao.SysFile.Ctx(ctx).
		Fields(cols.Driver+", COUNT(*) as count, IFNULL(SUM(file_size), 0) as size").
		Where(cols.Status, consts.StatusEnabled).
		Group(cols.Driver).
		Scan(&res.DriverStats)
	if err != nil {
		return nil, err
	}

	// 按类型统计
	err = dao.SysFile.Ctx(ctx).
		Fields(cols.Kind+", COUNT(*) as count, IFNULL(SUM(file_size), 0) as size").
		Where(cols.Status, consts.StatusEnabled).
		Group(cols.Kind).
		Scan(&res.KindStats)
	if err != nil {
		return nil, err
	}

	return res, nil
}

// GetFileById 根据ID获取文件
func (s *sFile) GetFileById(ctx context.Context, id string) (*entity.SysFile, error) {
	var file *entity.SysFile
	err := dao.SysFile.Ctx(ctx).WherePri(id).Scan(&file)
	return file, err
}

// UpdateFileUrl 更新文件URL（在上传时调用）
func (s *sFile) UpdateFileUrl(ctx context.Context, id string, url string) error {
	_, err := dao.SysFile.Ctx(ctx).
		WherePri(id).
		Data(do.SysFile{
			Url: url,
		}).
		Update()
	return err
}
