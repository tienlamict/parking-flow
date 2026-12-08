package repository

import (
	"fmt"
	"sync"
)

// BoNho là Repo lưu trong bộ nhớ, an toàn khi dùng từ nhiều goroutine.
type BoNho[T any] struct {
	ten   string
	layMa func(T) string
	mu    sync.RWMutex
	dong  map[string]T
	thuTu []string
}

// NewBoNho tạo kho rỗng. layMa trả về mã của một đối tượng.
func NewBoNho[T any](ten string, layMa func(T) string) *BoNho[T] {
	return &BoNho[T]{ten: ten, layMa: layMa, dong: map[string]T{}}
}

func (b *BoNho[T]) Them(v T) error {
	ma := b.layMa(v)
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, co := b.dong[ma]; co {
		return fmt.Errorf("%s %q: %w", b.ten, ma, ErrDaTonTai)
	}
	b.dong[ma] = v
	b.thuTu = append(b.thuTu, ma)
	return nil
}

func (b *BoNho[T]) Lay(ma string) (T, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	v, co := b.dong[ma]
	if !co {
		var rong T
		return rong, fmt.Errorf("%s %q: %w", b.ten, ma, ErrKhongTimThay)
	}
	return v, nil
}

func (b *BoNho[T]) Luu(v T) error {
	ma := b.layMa(v)
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, co := b.dong[ma]; !co {
		return fmt.Errorf("%s %q: %w", b.ten, ma, ErrKhongTimThay)
	}
	b.dong[ma] = v
	return nil
}

func (b *BoNho[T]) Loc(dieuKien func(T) bool) []T {
	b.mu.RLock()
	defer b.mu.RUnlock()
	var kq []T
	for _, ma := range b.thuTu {
		if v := b.dong[ma]; dieuKien == nil || dieuKien(v) {
			kq = append(kq, v)
		}
	}
	return kq
}

var _ Repo[int] = (*BoNho[int])(nil)
