package service

import (
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
)

type CategoryService interface {
	CreateCategory(req *CreateCategoryRequest) (*entity.Category, error)
	GetAllCategories() ([]entity.Category, error)
	UpdateCategory(id uint, req *UpdateCategoryRequest) error
	DeleteCategory(id uint) error
}

type categoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

// --- DTOs ---
type CreateCategoryRequest struct {
	Name     string `json:"name" binding:"required"`
	ParentID *uint  `json:"parent_id"`
}

type UpdateCategoryRequest struct {
	Name     string `json:"name"`
	ParentID *uint  `json:"parent_id"`
	IsActive *bool  `json:"is_active"`
}

// --- Implementation ---

func (s *categoryService) CreateCategory(req *CreateCategoryRequest) (*entity.Category, error) {
	cat := &entity.Category{
		Name:     req.Name,
		ParentID: req.ParentID,
		IsActive: true,
	}
	err := s.repo.Create(cat)
	return cat, err
}

func (s *categoryService) GetAllCategories() ([]entity.Category, error) {
	return s.repo.FindAll()
}

func (s *categoryService) UpdateCategory(id uint, req *UpdateCategoryRequest) error {
	cat, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if req.Name != "" {
		cat.Name = req.Name
		cat.Slug = "" // Reset slug để hook tạo lại slug mới
	}
	if req.ParentID != nil {
		cat.ParentID = req.ParentID
	}
	if req.IsActive != nil {
		cat.IsActive = *req.IsActive
	}

	return s.repo.Update(cat)
}

func (s *categoryService) DeleteCategory(id uint) error {
	return s.repo.Delete(id)
}