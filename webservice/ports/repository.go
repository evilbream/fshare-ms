package ports

import "webservice/internal/application/core/domain"

type ServerRepository interface {
	Get(id uint64) (domain.Server, bool)
	Save(server domain.Server) (domain.Server, error)
	List() ([]domain.Server, error)
	Delete(id uint64) error
}

type UserRepository interface {
	Get(id int64) (domain.User, bool)
	Save(user domain.User) (domain.User, error)
	Delete(id int64) error
}
