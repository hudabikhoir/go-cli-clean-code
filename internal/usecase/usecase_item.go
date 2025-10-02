package usecase

import "go-cli-clean-code/internal/domain"

// kontrak interface untuk repository
type ItemRepository interface {
	Save(item *domain.Item) (result *domain.Item, err error)
	// FindALl() (result []*domain.Item, err error)
	// FindByID(id int) (result *domain.Item, err error)
	// Update(item *domain.Item) (err error)
	// Delete(id int) (err error)
}

type ItemUseCase struct {
	repo   ItemRepository
	nextID int
}

func NewItemUseCase(r ItemRepository) *ItemUseCase {
	return &ItemUseCase{
		repo:   r,
		nextID: 1,
	}
}

func (uc *ItemUseCase) Create(name string, qty int, price float64) (result *domain.Item, err error) {
	item := &domain.Item{
		ID:    uc.nextID,
		Name:  name,
		Qty:   qty,
		Price: price,
	}
	uc.nextID++
	return uc.repo.Save(item)
}
