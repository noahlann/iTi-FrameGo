package routemeta

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"unsafe"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type routeMetaFullReq struct {
	g.Meta `path:"/meta/full" method:"GET" tags:"demo" summary:"full-summary" description:"full-description" permission:"system.user.list"`
}

type routeMetaShortReq struct {
	g.Meta `path:"/meta/short/{id}" method:"GET" sm:"short-summary" dc:"short-description" p:"system.user.export.batch" tags:"demo-short"`
}

type routeMetaRes struct{}

type routeMetaController struct{}

func (routeMetaController) Full(ctx context.Context, req *routeMetaFullReq) (*routeMetaRes, error) {
	return &routeMetaRes{}, nil
}

func (routeMetaController) Short(ctx context.Context, req *routeMetaShortReq) (*routeMetaRes, error) {
	return &routeMetaRes{}, nil
}

func TestBuildAndLookup(t *testing.T) {
	ResetForTesting()
	server := g.Server("routemeta-build-test")
	server.SetDumpRouterMap(false)
	server.BindHandler("GET:/plain", func(r *ghttp.Request) {})
	server.BindObject("/", new(routeMetaController))

	if err := Build(server); err != nil {
		t.Fatalf("build meta: %v", err)
	}

	full := GetByMethodPath("GET", "/meta/full")
	if full == nil {
		t.Fatal("expected full route metadata")
	}
	if full.Summary != "full-summary" || full.Description != "full-description" || full.Permission != "system.user.list" {
		t.Fatalf("unexpected full metadata: %+v", full)
	}
	if full.Meta["summary"] != "full-summary" || full.Meta["description"] != "full-description" {
		t.Fatalf("expected original meta, got %+v", full.Meta)
	}

	short := GetByMethodPath("GET", "/meta/short/{id}")
	if short == nil {
		t.Fatal("expected short route metadata")
	}
	if short.Summary != "short-summary" || short.Description != "short-description" || short.Permission != "system.user.export.batch" {
		t.Fatalf("unexpected short metadata: %+v", short)
	}
	if short.Meta["p"] != "system.user.export.batch" {
		t.Fatalf("expected original short tag in meta, got %+v", short.Meta)
	}

	plain := GetByMethodPath("GET", "/plain")
	if plain == nil {
		t.Fatal("expected plain route")
	}
	if plain.Permission != "" || len(plain.Meta) != 0 {
		t.Fatalf("expected empty meta for non-strict route, got %+v", plain)
	}
}

func TestBuildFailsBeforeLazyGroupRoutesCommitted(t *testing.T) {
	ResetForTesting()
	server := g.Server("routemeta-lazy-test")
	server.SetDumpRouterMap(false)
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Bind(new(routeMetaController))
	})

	if err := Build(server); err == nil {
		t.Fatal("expected build to fail before lazy group routes are committed")
	}
}

func TestGetRequestRouteUsesServeHandler(t *testing.T) {
	ResetForTesting()
	server := g.Server("routemeta-request-test")
	server.SetDumpRouterMap(false)
	server.BindObject("/", new(routeMetaController))

	if err := Build(server); err != nil {
		t.Fatalf("build meta: %v", err)
	}

	short := GetByMethodPath("GET", "/meta/short/{id}")
	if short == nil {
		t.Fatal("expected dynamic route metadata")
	}

	request := &ghttp.Request{Request: &http.Request{Method: "GET", URL: &url.URL{Path: "/meta/short/123"}}}
	setUnexportedField(t, request, "serveHandler", &ghttp.HandlerItemParsed{Handler: short.Handler})

	route := GetRequestRoute(request)
	if route == nil {
		t.Fatal("expected route from serve handler")
	}
	if route.Permission != "system.user.export.batch" {
		t.Fatalf("unexpected route permission: %+v", route)
	}
}

func TestKey(t *testing.T) {
	if got := Key("get", "/demo"); got != "GET /demo" {
		t.Fatalf("unexpected key: %s", got)
	}
}

func setUnexportedField(t *testing.T, obj any, fieldName string, value any) {
	t.Helper()
	field := reflect.ValueOf(obj).Elem().FieldByName(fieldName)
	if !field.IsValid() {
		t.Fatalf("field %s not found", fieldName)
	}
	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(reflect.ValueOf(value))
}
