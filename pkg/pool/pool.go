package pool

import "sync"

// Resettable — ограничение для типов, чьё состояние можно сбросить к нулевому
// перед возвратом объекта в пул.
type Resettable interface {
	Reset()
}

// Pool — типобезопасный контейнер объектов одного типа T, ограниченного
// интерфейсом Resettable. Безопасен для конкурентного использования из
// нескольких горутин.
type Pool[T Resettable] struct {
	mu    sync.Mutex
	items []T
	new   func() T
}

// New создаёт и возвращает указатель на Pool. newFunc используется методом
// Get(), когда пул пуст, для создания нового объекта.
func New[T Resettable](newFunc func() T) *Pool[T] {
	return &Pool[T]{new: newFunc}
}

// Get возвращает объект из пула. Если пул пуст, объект создаётся с помощью
// функции, переданной в New().
func (p *Pool[T]) Get() T {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.items) == 0 {
		return p.new()
	}

	last := len(p.items) - 1
	item := p.items[last]
	p.items = p.items[:last]
	return item
}

// Put сбрасывает состояние объекта и помещает его в пул для последующего
// повторного использования.
func (p *Pool[T]) Put(item T) {
	item.Reset()

	p.mu.Lock()
	defer p.mu.Unlock()
	p.items = append(p.items, item)
}
