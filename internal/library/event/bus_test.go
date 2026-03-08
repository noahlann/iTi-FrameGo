package event_test

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/library/event"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/test/gtest"
)

// TestEventBus_PublishSync 测试同步事件发布
func TestEventBus_PublishSync(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()
		executed := false

		// 注册处理器
		err := bus.Subscribe("test.sync", &event.HandlerConfig{
			Name: "TestHandler",
			Handler: func(ctx context.Context, e *event.Event) error {
				executed = true
				t.AssertEQ(e.Name, "test.sync")
				t.AssertEQ(e.Data, "test data")
				return nil
			},
		})
		t.AssertNil(err)

		// 发布同步事件
		result, err := bus.PublishSync("test.sync", "test data", event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertNE(result, nil)
		t.AssertEQ(result.Success, true)
		t.AssertEQ(executed, true)
		t.AssertEQ(len(result.HandlerResults), 1)
		t.AssertEQ(result.HandlerResults[0].Success, true)
	})
}

// TestEventBus_PublishAsync 测试异步事件发布
func TestEventBus_PublishAsync(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()
		executed := false

		// 注册处理器
		err := bus.Subscribe("test.async", &event.HandlerConfig{
			Name: "TestAsyncHandler",
			Handler: func(ctx context.Context, e *event.Event) error {
				executed = true
				return nil
			},
		})
		t.AssertNil(err)

		// 发布异步事件
		err = bus.PublishAsync("test.async", "test data", event.WithContext(ctx))
		t.AssertNil(err)

		// 等待异步处理完成
		time.Sleep(500 * time.Millisecond)
		t.AssertEQ(executed, true)
	})
}

// TestEventBus_HandlerOrder 测试处理器执行顺序
func TestEventBus_HandlerOrder(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()
		order := []int{}

		// 注册多个处理器（不同的 Order）
		bus.Subscribe("test.order", &event.HandlerConfig{
			Name:  "Handler3",
			Order: 3,
			Handler: func(ctx context.Context, e *event.Event) error {
				order = append(order, 3)
				return nil
			},
		})

		bus.Subscribe("test.order", &event.HandlerConfig{
			Name:  "Handler1",
			Order: 1,
			Handler: func(ctx context.Context, e *event.Event) error {
				order = append(order, 1)
				return nil
			},
		})

		bus.Subscribe("test.order", &event.HandlerConfig{
			Name:  "Handler2",
			Order: 2,
			Handler: func(ctx context.Context, e *event.Event) error {
				order = append(order, 2)
				return nil
			},
		})

		// 发布事件
		result, err := bus.PublishSync("test.order", nil, event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(result.Success, true)

		// 验证执行顺序
		t.AssertEQ(len(order), 3)
		t.AssertEQ(order[0], 1)
		t.AssertEQ(order[1], 2)
		t.AssertEQ(order[2], 3)
	})
}

// TestEventBus_HandlerTimeout 测试处理器超时
func TestEventBus_HandlerTimeout(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()

		// 注册一个会超时的处理器
		err := bus.Subscribe("test.timeout", &event.HandlerConfig{
			Name:    "TimeoutHandler",
			Timeout: 100 * time.Millisecond,
			Handler: func(ctx context.Context, e *event.Event) error {
				time.Sleep(500 * time.Millisecond) // 睡眠超过超时时间
				return nil
			},
		})
		t.AssertNil(err)

		// 发布事件
		result, err := bus.PublishSync("test.timeout", nil, event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(result.Success, false)
		t.AssertEQ(len(result.HandlerResults), 1)
		t.AssertEQ(result.HandlerResults[0].Success, false)
		t.AssertEQ(result.HandlerResults[0].Status, 2) // 2表示超时
	})
}

// TestEventBus_HandlerRetry 测试处理器重试
func TestEventBus_HandlerRetry(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()
		attemptCount := 0

		// 注册一个会失败的处理器
		err := bus.Subscribe("test.retry", &event.HandlerConfig{
			Name:       "RetryHandler",
			RetryTimes: 2,
			Handler: func(ctx context.Context, e *event.Event) error {
				attemptCount++
				if attemptCount < 3 {
					return fmt.Errorf("模拟失败")
				}
				return nil
			},
		})
		t.AssertNil(err)

		// 发布事件
		result, err := bus.PublishSync("test.retry", nil, event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(result.Success, true)
		t.AssertEQ(attemptCount, 3) // 1次初始执行 + 2次重试
		t.AssertEQ(result.HandlerResults[0].RetryTimes, 2)
	})
}

// TestEventBus_HandlerError 测试处理器错误处理
func TestEventBus_HandlerError(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()

		// 注册一个会失败的处理器
		err := bus.Subscribe("test.error", &event.HandlerConfig{
			Name: "ErrorHandler",
			Handler: func(ctx context.Context, e *event.Event) error {
				return fmt.Errorf("处理失败")
			},
		})
		t.AssertNil(err)

		// 发布事件
		result, err := bus.PublishSync("test.error", nil, event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(result.Success, false)
		t.AssertEQ(len(result.HandlerResults), 1)
		t.AssertEQ(result.HandlerResults[0].Success, false)
		t.AssertNE(result.HandlerResults[0].Error, nil)
	})
}

// TestEventBus_MultipleHandlers 测试多个处理器
func TestEventBus_MultipleHandlers(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()
		handler1Executed := false
		handler2Executed := false

		// 注册多个处理器
		bus.Subscribe("test.multiple", &event.HandlerConfig{
			Name: "Handler1",
			Handler: func(ctx context.Context, e *event.Event) error {
				handler1Executed = true
				return nil
			},
		})

		bus.Subscribe("test.multiple", &event.HandlerConfig{
			Name: "Handler2",
			Handler: func(ctx context.Context, e *event.Event) error {
				handler2Executed = true
				return nil
			},
		})

		// 发布事件
		result, err := bus.PublishSync("test.multiple", nil, event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(result.Success, true)
		t.AssertEQ(handler1Executed, true)
		t.AssertEQ(handler2Executed, true)
		t.AssertEQ(len(result.HandlerResults), 2)
	})
}

// TestEventBus_EventOptions 测试事件选项
func TestEventBus_EventOptions(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()

		// 注册处理器
		err := bus.Subscribe("test.options", &event.HandlerConfig{
			Name: "OptionsHandler",
			Handler: func(ctx context.Context, e *event.Event) error {
				t.AssertEQ(e.Source, "test_source")
				t.AssertEQ(len(e.Tags), 2)
				t.AssertEQ(e.Tags[0], "tag1")
				t.AssertEQ(e.Tags[1], "tag2")
				t.AssertEQ(e.Metadata["key"], "value")
				t.AssertEQ(e.TraceID, "test-trace-id")
				return nil
			},
		})
		t.AssertNil(err)

		// 发布事件（带选项）
		result, err := bus.PublishSync("test.options", nil,
			event.WithContext(ctx),
			event.WithSource("test_source"),
			event.WithTags("tag1", "tag2"),
			event.WithMetadata(map[string]any{"key": "value"}),
			event.WithTraceID("test-trace-id"),
		)
		t.AssertNil(err)
		t.AssertEQ(result.Success, true)
	})
}

// TestEventBus_Unsubscribe 测试取消订阅
func TestEventBus_Unsubscribe(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		ctx := gctx.New()
		executed := false

		// 注册处理器
		err := bus.Subscribe("test.unsubscribe", &event.HandlerConfig{
			Name: "UnsubscribeHandler",
			Handler: func(ctx context.Context, e *event.Event) error {
				executed = true
				return nil
			},
		})
		t.AssertNil(err)

		// 取消订阅
		err = bus.Unsubscribe("test.unsubscribe", "UnsubscribeHandler")
		t.AssertNil(err)

		// 发布事件
		result, err := bus.PublishSync("test.unsubscribe", nil, event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(executed, false)
		t.AssertEQ(len(result.HandlerResults), 0)
	})
}

// TestEventBus_GetHandlers 测试获取处理器列表
func TestEventBus_GetHandlers(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		// 注册处理器
		bus.Subscribe("test.get", &event.HandlerConfig{
			Name:    "Handler1",
			Handler: func(ctx context.Context, e *event.Event) error { return nil },
		})

		bus.Subscribe("test.get", &event.HandlerConfig{
			Name:    "Handler2",
			Handler: func(ctx context.Context, e *event.Event) error { return nil },
		})

		// 获取处理器列表
		handlers := bus.GetHandlers("test.get")
		t.AssertEQ(len(handlers), 2)
	})
}

// TestEventBus_GetAllEvents 测试获取所有事件
func TestEventBus_GetAllEvents(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bus := event.NewEventBus(nil)
		defer bus.Close()

		// 注册多个事件
		bus.Subscribe("event1", &event.HandlerConfig{
			Name:    "Handler1",
			Handler: func(ctx context.Context, e *event.Event) error { return nil },
		})

		bus.Subscribe("event2", &event.HandlerConfig{
			Name:    "Handler2",
			Handler: func(ctx context.Context, e *event.Event) error { return nil },
		})

		// 获取所有事件
		events := bus.GetAllEvents()
		t.AssertEQ(len(events), 2)
	})
}

// TestDefaultBus 测试默认事件总线
func TestDefaultBus(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		ctx := gctx.New()
		executed := false

		// 使用全局函数订阅
		err := event.Subscribe("test.default", &event.HandlerConfig{
			Name: "DefaultHandler",
			Handler: func(ctx context.Context, e *event.Event) error {
				executed = true
				return nil
			},
		})
		t.AssertNil(err)

		// 使用全局函数发布
		result, err := event.PublishSync("test.default", "test", event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(result.Success, true)
		t.AssertEQ(executed, true)
	})
}

// TestSimpleSubscribe 测试简化订阅
func TestSimpleSubscribe(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		ctx := gctx.New()
		executed := false

		// 使用简化订阅
		err := event.SimpleSubscribe("test.simple", func(ctx context.Context, e *event.Event) error {
			executed = true
			return nil
		})
		t.AssertNil(err)

		// 发布事件
		result, err := event.PublishSync("test.simple", "test", event.WithContext(ctx))
		t.AssertNil(err)
		t.AssertEQ(result.Success, true)
		t.AssertEQ(executed, true)
	})
}

// BenchmarkEventBus_PublishSync 基准测试：同步发布
func BenchmarkEventBus_PublishSync(b *testing.B) {
	bus := event.NewEventBus(nil)
	defer bus.Close()

	ctx := gctx.New()

	bus.Subscribe("bench.sync", &event.HandlerConfig{
		Name: "BenchHandler",
		Handler: func(ctx context.Context, e *event.Event) error {
			return nil
		},
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.PublishSync("bench.sync", "test", event.WithContext(ctx))
	}
}

// BenchmarkEventBus_PublishAsync 基准测试：异步发布
func BenchmarkEventBus_PublishAsync(b *testing.B) {
	bus := event.NewEventBus(nil)
	defer bus.Close()

	ctx := gctx.New()

	bus.Subscribe("bench.async", &event.HandlerConfig{
		Name: "BenchAsyncHandler",
		Handler: func(ctx context.Context, e *event.Event) error {
			return nil
		},
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.PublishAsync("bench.async", "test", event.WithContext(ctx))
	}
}
