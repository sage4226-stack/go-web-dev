package user

type Service struct {
	repo Repository
}

func NewService(r Repository) *Service {
	return &Service{
		repo: r,
	}
}

func (s *Service) CreateUser(name string, password string, gender string) (err error) {
	u := &User{
		Name:     name,
		Password: password,
		Gender:   gender,
	}
	return s.repo.Save(u)

}

func (s *Service) GetUser(id int) (*User, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return u, nil
}
