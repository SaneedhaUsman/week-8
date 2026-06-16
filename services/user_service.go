package services

import (
	"errors"
	"week-8/models"
	"week-8/repositories"

	"gorm.io/gorm"
)

type UserService struct {
	userRepo *repositories.UserRepository
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		userRepo: repositories.NewUserRepository(db),
	}
}

func (s *UserService) GetAllUsers(search string) ([]models.User, error) {
	return s.userRepo.GetAllUsers(search)
}

func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *UserService) BlockUser(id uint) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return errors.New("user not found")
	}
	if user.Role == "admin" {
		return errors.New("cannot block admin users")
	}
	user.Status = "blocked"
	return s.userRepo.Update(user)
}

func (s *UserService) UnblockUser(id uint) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return errors.New("user not found")
	}
	user.Status = "active"
	return s.userRepo.Update(user)
}

func (s *UserService) GetDashboardStats() (map[string]int64, error) {
	total, err := s.userRepo.CountAll()
	if err != nil {
		return nil, err
	}

	active, err := s.userRepo.CountByStatus("active")
	if err != nil {
		return nil, err
	}

	blocked, err := s.userRepo.CountByStatus("blocked")
	if err != nil {
		return nil, err
	}

	return map[string]int64{
		"total_users":   total,
		"active_users":  active,
		"blocked_users": blocked,
	}, nil
}
