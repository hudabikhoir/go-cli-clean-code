package repository

import "go-cli-clean-code/internal/domain"

type MemoryRepo struct {
	store map[int]*domain.Item
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		store: make(map[int]*domain.Item),
	}
}

func (r *MemoryRepo) Save(item *domain.Item) (result *domain.Item, err error) {
	r.store[item.ID] = item
	return item, nil
}
