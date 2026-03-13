package services

import (
	"go_src/internal/application/command"
	"go_src/internal/application/common"
	mapper "go_src/internal/application/mappers"
	"go_src/internal/application/query"
	"go_src/internal/domain/entities"
	"go_src/internal/domain/repositories"
	"go_src/internal/infra/logger"
)

type UserService struct {
	userRepository repositories.UserRepository
	logger         *logger.Logger
}

func NewUserService(userRepository repositories.UserRepository, logger *logger.Logger) *UserService {
	return &UserService{
		userRepository: userRepository,
		logger:         logger,
	}
}

func (s *UserService) UpdateUser(updateUserCommand *command.UpdateUserCommand) (*command.UpdateUserCommandResult, error) {
	lg := updateUserCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	user, err := s.userRepository.GetByID(updateUserCommand.Ctx, updateUserCommand.ID)
	if err != nil {
		log.Errorf("failed to get user by id %s", updateUserCommand.ID)
		return nil, err
	}
	if err := user.UpdateUser(updateUserCommand.Email, updateUserCommand.Password, updateUserCommand.FullName); err != nil {
		log.Errorf("failed to update user entity %s", err)
		return nil, err
	}

	updatedUser, err := s.userRepository.Update(updateUserCommand.Ctx, user)
	if err != nil {
		log.Errorf("failed to update user %s", err)
		return nil, err
	}
	result := &command.UpdateUserCommandResult{
		Result: mapper.NewUserResultFromEntity(updatedUser),
	}
	return result, nil
}

func (s *UserService) GetUserByID(userQuery *query.GetUserByIDQuery) (*query.GetUserByIDQueryResult, error) {
	lg := userQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	user, err := s.userRepository.GetByID(userQuery.Ctx, userQuery.ID)
	if err != nil {
		log.Errorf("failed to get user by id %s", userQuery.ID)
		return nil, err
	}
	result := &query.GetUserByIDQueryResult{
		Result: mapper.NewUserResultFromEntity(user),
	}
	return result, nil
}

func (s *UserService) GetUserByEmail(userQuery *query.GetUserByEmailQuery) (*query.GetUserByEmailQueryResult, error) {
	lg := userQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	if err := entities.ValidateEmail(userQuery.Email); err != nil {
		log.Errorf("failed to validate email %s", err)
		return nil, err
	}
	user, err := s.userRepository.GetByEmail(userQuery.Ctx, entities.NormalizeEmail(userQuery.Email))
	if err != nil {
		log.Errorf("failed to get user by email %s", err)
		return nil, err
	}
	result := &query.GetUserByEmailQueryResult{
		Result: mapper.NewUserResultFromEntity(user),
	}
	return result, nil
}

func (s *UserService) GetAllUser(userQuery *query.GetAllUserQuery) (*query.GetAllUserQueryResult, error) {
	lg := userQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}

	users, err := s.userRepository.GetAll(userQuery.Ctx,
		entities.NewPaginationFilter(userQuery.Size, userQuery.Page),
	)
	if err != nil {
		log.Errorf("failed to get users %s", err)
		return nil, err
	}
	total, err := s.userRepository.GetTotal(userQuery.Ctx)
	if err != nil {
		log.Errorf("failed to get total users %s", err)
		return nil, err
	}
	results := make([]*common.UserResult, 0, len(users))
	for _, user := range users {
		results = append(results, mapper.NewUserResultFromEntity(user))
	}
	result := &query.GetAllUserQueryResult{
		Result: results,
		Total:  total,
	}
	return result, nil
}
