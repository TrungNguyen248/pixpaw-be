package repository

import (
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"gorm.io/gorm"
)

type CategoryRepository interface {
	Create(category *entity.Category) error
	FindAll() ([]entity.Category, error)
	FindByID(id uint) (*entity.Category, error)
	Update(category *entity.Category) error
	Delete(id uint) error
}

type categoryRepo struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepo{db: db}
}

func (r *categoryRepo) Create(category *entity.Category) error {
	return r.db.Create(category).Error
}

func (r *categoryRepo) FindAll() ([]entity.Category, error) {
	var categories []entity.Category
	// Chỉ lấy danh mục gốc (ParentID IS NULL) và kèm theo con của nó
	// Nếu bạn muốn lấy list phẳng thì bỏ Where đi
	err := r.db.Preload("Children").Where("parent_id IS NULL").Find(&categories).Error
	return categories, err
}

func (r *categoryRepo) FindByID(id uint) (*entity.Category, error) {
	var category entity.Category
	err := r.db.Preload("Children").First(&category, id).Error
	return &category, err
}

func (r *categoryRepo) Update(category *entity.Category) error {
	return r.db.Save(category).Error
}

func (r *categoryRepo) Delete(id uint) error {
	return r.db.Delete(&entity.Category{}, id).Error
}