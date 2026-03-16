package scheduler

import (
	"sort"
	"sync"

	"github.com/gogf/gf/v2/errors/gerror"
)

type HandlerRegistry struct {
	mu       sync.RWMutex
	handlers map[string]HandlerFunc
	metas    map[string]*HandlerMeta
	defaults map[string]*DefaultSchedule
}

func NewRegistry() *HandlerRegistry {
	return &HandlerRegistry{
		handlers: make(map[string]HandlerFunc),
		metas:    make(map[string]*HandlerMeta),
		defaults: make(map[string]*DefaultSchedule),
	}
}

func (r *HandlerRegistry) Register(key string, fn HandlerFunc, meta *HandlerMeta, opts ...RegisterOption) error {
	if key == "" {
		return gerror.New("scheduler register: empty key")
	}
	if fn == nil {
		return gerror.New("scheduler register: nil handler")
	}

	entry := &registryEntry{handler: fn, meta: meta}
	for _, opt := range opts {
		opt(entry)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.handlers[key]; ok {
		return gerror.Newf("scheduler register: duplicate key %s", key)
	}
	metaCopy := &HandlerMeta{Key: key}
	if meta != nil {
		metaCopy.Name = meta.Name
		metaCopy.Description = meta.Description
	}
	r.handlers[key] = fn
	r.metas[key] = metaCopy
	if entry.defaultSchedule != nil {
		r.defaults[key] = entry.defaultSchedule
	}
	return nil
}

// MustRegister 用于 init() 阶段注册 handler，注册失败时 panic。
func (r *HandlerRegistry) MustRegister(key string, fn HandlerFunc, meta *HandlerMeta, opts ...RegisterOption) {
	if err := r.Register(key, fn, meta, opts...); err != nil {
		panic(err)
	}
}

func (r *HandlerRegistry) Get(key string) (HandlerFunc, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	fn, ok := r.handlers[key]
	return fn, ok
}

func (r *HandlerRegistry) Exists(key string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.handlers[key]
	return ok
}

// GetMeta 返回指定 key 的 handler 元数据副本。
func (r *HandlerRegistry) GetMeta(key string) (*HandlerMeta, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	meta, ok := r.metas[key]
	if !ok {
		return nil, false
	}
	copy := *meta
	return &copy, true
}

func (r *HandlerRegistry) List() []*HandlerMeta {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*HandlerMeta, 0, len(r.metas))
	for _, meta := range r.metas {
		copyMeta := *meta
		list = append(list, &copyMeta)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Key < list[j].Key
	})
	return list
}

// DefaultSchedules 返回所有带 DefaultSchedule 的 handler 配置（用于自动同步内置任务）。
func (r *HandlerRegistry) DefaultSchedules() map[string]*DefaultSchedule {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]*DefaultSchedule, len(r.defaults))
	for k, v := range r.defaults {
		copy := *v
		result[k] = &copy
	}
	return result
}

var defaultRegistry = NewRegistry()

// Register 向默认注册中心注册 handler，返回 error。
func Register(key string, fn HandlerFunc, meta *HandlerMeta, opts ...RegisterOption) error {
	return defaultRegistry.Register(key, fn, meta, opts...)
}

// MustRegister 向默认注册中心注册 handler，失败时 panic。适用于 init() 阶段。
func MustRegister(key string, fn HandlerFunc, meta *HandlerMeta, opts ...RegisterOption) {
	defaultRegistry.MustRegister(key, fn, meta, opts...)
}

func DefaultRegistry() *HandlerRegistry {
	return defaultRegistry
}
