package repository

import "go-cli-clean-code/internal/domain"

type RepoAdapter struct {
	mem  *MemoryRepo
	json *JSONRepo
	repo string
}

func NewRepoAdapter(mem *MemoryRepo, json *JSONRepo, repo string) *RepoAdapter {
	return &RepoAdapter{
		mem:  mem,
		json: json,
		repo: repo,
	}
}

func (r *RepoAdapter) Save(item *domain.Item) (result *domain.Item, err error) {
	if r.repo == "json" {
		result, err = r.json.Save(item)
	} else {
		result, err = r.mem.Save(item)
	}
	return
}
