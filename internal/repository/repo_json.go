package repository

import (
	"encoding/json"
	"go-cli-clean-code/internal/domain"
	"os"
)

type JSONRepo struct {
	file  string
	store map[int]*domain.Item
}

func NewJSONRepo(filename string) *JSONRepo {
	repo := &JSONRepo{
		file:  filename,
		store: make(map[int]*domain.Item),
	}
	repo.load()
	return repo
}

func (r *JSONRepo) load() {
	file, err := os.ReadFile(r.file)
	if err != nil {
		return
	}

	json.Unmarshal(file, &r.store)
}

func (r *JSONRepo) storeFile() {
	data, err := json.MarshalIndent(r.store, "", " ")
	if err != nil {
		return
	}
	os.WriteFile(r.file, data, 0644)
}

func (r *JSONRepo) Save(item *domain.Item) (result *domain.Item, err error) {
	r.store[item.ID] = item
	r.storeFile()
	return item, nil
}
