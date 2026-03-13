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

func (s *UserService) CreateUser(userCommand *command.CreateUserCommand) (*command.CreateUserCommandResult, error) {
	lg := userCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	user, err := entities.NewUser(
		userCommand.Email,
		userCommand.FullName,
		userCommand.Password,
		userCommand.Role,
	)
	if err != nil {
		log.Errorf("failed to create user %s", err)
		return nil, err
	}
	createdUser, err := s.userRepository.Create(userCommand.Ctx, user)
	if err != nil {
		log.Errorf("failed to create user %s", err)
		return nil, err
	}
	result := &command.CreateUserCommandResult{
		Result: mapper.NewUserResultFromEntity(createdUser),
	}
	return result, nil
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
	if updateUserCommand.Role != "" {
		err := user.UpdateUserRole(updateUserCommand.Role)
		if err != nil {
			log.Errorf("failed to update user role %s", err)
			return nil, err
		}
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

func (s *UserService) UpdateUserRole(updateUserCommand *command.UpdateUserRoleCommand) (*command.UpdateUserCommandResult, error) {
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
	if err := user.UpdateUserRole(updateUserCommand.Role); err != nil {
		log.Errorf("failed to update user role %s", err)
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
	if _, ok := entities.Roles[entities.UserRole(userQuery.Role)]; !ok && userQuery.Role != "" {
		log.Errorf("failed to get user by role %s", entities.UserRole(userQuery.Role))
		return nil, &entities.DomainError{
			Message: "User role is not found",
			Err:     entities.ErrInvalidValue,
		}
	}
	users, err := s.userRepository.GetAll(userQuery.Ctx,
		entities.NewPaginationFilter(userQuery.Size, userQuery.Page), userQuery.Role,
	)
	if err != nil {
		log.Errorf("failed to get users %s", err)
		return nil, err
	}
	total, err := s.userRepository.GetTotal(userQuery.Ctx, userQuery.Role)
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
