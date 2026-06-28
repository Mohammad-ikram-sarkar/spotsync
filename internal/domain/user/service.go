package user

type UserService struct {
	repo *UserRepository
}

func NewUserService(repo *UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetProfile(id uint) (*User, error) {
	return s.repo.FindByID(id)
}
