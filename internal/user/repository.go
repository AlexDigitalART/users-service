package user

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	db.AutoMigrate(&User{})
	return &Repository{db: db}
}

func (r *Repository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *Repository) GetByID(id uint32) (*User, error) {
	var user User
	err := r.db.First(&user, id).Error
	return &user, err
}

func (r *Repository) GetAll() ([]*User, error) {
	var users []*User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *Repository) UpdateByID(id uint32, user *User) error {
	return r.db.Model(&User{}).Where("id = ?", id).Updates(user).Error
}

func (r *Repository) DeleteByID(id uint32) error {
	return r.db.Delete(&User{}, id).Error
}
