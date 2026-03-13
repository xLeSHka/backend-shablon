package services

import (
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"

	"go_src/internal/application/command"
	"go_src/internal/application/mappers"
	"go_src/internal/domain/entities"
	"go_src/internal/domain/repositories"
	config2 "go_src/internal/infra/config"
	"go_src/internal/infra/logger"
)

type AuthService struct {
	userRepository repositories.UserRepository
	secret         string
	logger         *logger.Logger
}

func NewAuthService(userRepository repositories.UserRepository, logger *logger.Logger, config *config2.Config) *AuthService {
	return &AuthService{
		userRepository: userRepository,
		logger:         logger,
		secret:         config.RandomSecret,
	}
}

func (s *AuthService) Register(userCommand *command.RegisterCommand) (*command.RegisterCommandResult, error) {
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
	)
	if err != nil {
		log.Errorf("failed to create user %s", err)
		return nil, err
	}
	_, err = s.userRepository.Create(userCommand.Ctx, user)
	if err != nil {
		log.Errorf("failed to create user %s", err)
		return nil, err
	}
	token, err := s.GenerateToken(&command.GenerateTokenCommand{
		Ctx:    userCommand.Ctx,
		UserID: user.ID,
	})
	return &command.RegisterCommandResult{
		Result: token.Result,
	}, nil
}
func (s *AuthService) Login(loginCommand *command.LoginCommand) (result *command.LoginCommandResult, err error) {
	lg := loginCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	user, err := s.userRepository.GetByEmail(loginCommand.Ctx, entities.NormalizeEmail(loginCommand.Email))
	if err != nil {
		log.Errorf("failed to get user by email %s", loginCommand.Email)
		return nil, err
	}
	if err := s.VerifyPassword(&command.VerifyPasswordCommand{
		Ctx:          loginCommand.Ctx,
		PasswordHash: user.PasswordHash,
		Password:     loginCommand.Password,
	}); err != nil {
		log.Errorf("failed to verify password %s", loginCommand.Password)
		return nil, err
	}
	token, err := s.GenerateToken(&command.GenerateTokenCommand{
		Ctx:    loginCommand.Ctx,
		UserID: user.ID,
	})
	if err != nil {
		return nil, err
	}
	return &command.LoginCommandResult{
		Result: token.Result,
	}, nil
}

func (s *AuthService) VerifyToken(verifyTokenCommand *command.VerifyTokenCommand) (*command.VerifyTokenCommandResult, error) {
	lg := verifyTokenCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	tokenStr := strings.TrimSpace(strings.TrimPrefix(verifyTokenCommand.AuthHeader, "Bearer "))
	if tokenStr == "" {
		log.Errorf("failed to verify token")
		return nil, &entities.DomainError{
			Message: "token required",
			Err:     entities.ErrUnauthorized,
		}
	}

	token, err := jwt.Parse(tokenStr, func(_ *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	if err != nil {
		log.Errorf("failed to verify token %s", err)
		return nil, &entities.DomainError{
			Message: "token invalid",
			Err:     entities.ErrUnauthorized,
		}
	}

	if !token.Valid || token.Method != jwt.SigningMethodHS256 {
		log.Errorf("failed to verify token %s", err)
		return nil, &entities.DomainError{
			Message: "token invalid",
			Err:     entities.ErrUnauthorized,
		}
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		log.Errorf("failed to verify token %s", err)
		return nil, &entities.DomainError{
			Message: "token invalid",
			Err:     entities.ErrUnauthorized,
		}
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		log.Errorf("failed to verify token %s", err)
		return nil, &entities.DomainError{
			Message: "token invalid",
			Err:     entities.ErrUnauthorized,
		}
	}
	id, err := uuid.Parse(userID)
	if err != nil {
		log.Errorf("failed to verify token %s", err)
		return nil, &entities.DomainError{
			Message: "token invalid",
			Err:     entities.ErrUnauthorized,
		}
	}

	return &command.VerifyTokenCommandResult{
		Result: mappers.NewVerifyTokenResultFromEntity(id),
	}, nil
}

func (s *AuthService) VerifyPassword(verifyPassword *command.VerifyPasswordCommand) error {
	lg := verifyPassword.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	valid, err := argon2id.ComparePasswordAndHash(verifyPassword.Password, verifyPassword.PasswordHash)
	if err != nil {
		log.Error("failed to compare password")
		return &entities.DomainError{
			Message: "password invalid",
			Err:     entities.ErrUnauthorized,
		}
	}

	if !valid {
		log.Error("invalid password")
		return &entities.DomainError{
			Message: "password invalid",
			Err:     entities.ErrUnauthorized,
		}
	}

	return nil
}

func (s *AuthService) GenerateToken(generateTokenCommand *command.GenerateTokenCommand) (*command.GenerateTokenCommandResult, error) {
	lg := generateTokenCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	iat := time.Now().UTC().Unix()
	claims := jwt.MapClaims{
		"sub": generateTokenCommand.UserID,
		"iat": iat,
		"exp": time.Now().UTC().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	t, err := token.SignedString([]byte(s.secret))
	if err != nil {
		log.Errorf("failed to sign token %s", err)
		return nil, &entities.DomainError{
			Message: "token invalid",
			Err:     entities.ErrUnauthorized,
		}
	}
	return &command.GenerateTokenCommandResult{
		Result: mappers.NewTokenResultFromEntity(t),
	}, nil
}

func (s *AuthService) GetMiddleware() echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		ErrorHandler: func(c echo.Context, err error) error {
			return c.JSON(http.StatusUnauthorized, echo.ErrUnauthorized)
		},
		SigningKey:    []byte(s.secret),
		SigningMethod: echojwt.AlgorithmHS256,
	})
}
