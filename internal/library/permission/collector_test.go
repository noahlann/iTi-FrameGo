package permission

import (
	"context"
	"testing"

	"iTi-FrameGo/internal/library/routemeta"

	"github.com/gogf/gf/v2/frame/g"
)

type permissionListReq struct {
	g.Meta `path:"/permission/list" method:"GET" tags:"permission" permission:"system.user.list"`
}

type permissionExportReq struct {
	g.Meta `path:"/permission/export" method:"POST" tags:"permission" perm:"system.user.export.batch"`
}

type permissionNoneReq struct {
	g.Meta `path:"/permission/none" method:"GET" tags:"permission"`
}

type permissionRes struct{}

type permissionController struct{}

func (permissionController) List(ctx context.Context, req *permissionListReq) (*permissionRes, error) {
	return &permissionRes{}, nil
}

func (permissionController) Export(ctx context.Context, req *permissionExportReq) (*permissionRes, error) {
	return &permissionRes{}, nil
}

func (permissionController) None(ctx context.Context, req *permissionNoneReq) (*permissionRes, error) {
	return &permissionRes{}, nil
}

func TestCollectFromRoutes(t *testing.T) {
	routemeta.ResetForTesting()
	server := g.Server("permission-collector-test")
	server.SetDumpRouterMap(false)
	server.BindObject("/", new(permissionController))

	if err := routemeta.Build(server); err != nil {
		t.Fatalf("build route meta: %v", err)
	}

	collector := &Collector{}
	resources, err := collector.collectFromRoutes(context.Background())
	if err != nil {
		t.Fatalf("collect routes: %v", err)
	}
	if len(resources) != 2 {
		t.Fatalf("expected 2 resources, got %d", len(resources))
	}
	resourceMap := make(map[string]ResourceInfo, len(resources))
	for _, resource := range resources {
		resourceMap[resource.Code] = resource
	}
	listResource, ok := resourceMap["system:user:list"]
	if !ok {
		t.Fatalf("missing list resource: %+v", resources)
	}
	if listResource.Module != "system" || listResource.Resource != "user" || listResource.Action != "list" {
		t.Fatalf("unexpected split result: %+v", listResource)
	}
	exportResource, ok := resourceMap["system:user:export:batch"]
	if !ok {
		t.Fatalf("missing export resource: %+v", resources)
	}
	if exportResource.Action != "export:batch" {
		t.Fatalf("unexpected export split result: %+v", exportResource)
	}
}
