package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
)

type NotificationRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewNotificationRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *NotificationRepository {
	return &NotificationRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *NotificationRepository) CreateRule(ctx context.Context, rule *entities.NotificationRule) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	recipients, err := json.Marshal(rule.Recipients)
	if err != nil {
		log.Errorf("Error marshalling recipients: %s", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("Error marshalling recipients: %v", err),
			Err:     err,
		}
	}
	events := make([]string, 0, len(rule.Events))
	for _, event := range rule.Events {
		events = append(events, string(event))
	}
	channels := make([]string, 0, len(rule.Channels))
	for _, channel := range rule.Channels {
		channels = append(channels, string(channel))
	}
	experimentIDs := make([]pgtype.UUID, 0, len(rule.Filters.ExperimentIDs))
	for _, experimentID := range rule.Filters.ExperimentIDs {
		experimentIDs = append(experimentIDs, UUIDToPgtypeUUID(experimentID))
	}
	metricIDs := make([]pgtype.UUID, 0, len(rule.Filters.Metrics))
	for _, metricID := range rule.Filters.Metrics {
		metricIDs = append(metricIDs, UUIDToPgtypeUUID(metricID))
	}
	//nolint:gosec
	_, err = r.queries.CreateRule(ctx, queries.CreateRuleParams{
		ID:               UUIDToPgtypeUUID(rule.ID),
		UserID:           UUIDToPgtypeUUID(rule.UserID),
		Name:             rule.Name,
		Description:      StringToText(rule.Description),
		Enabled:          rule.Enabled,
		Events:           events,
		Channels:         channels,
		ExperimentIds:    experimentIDs,
		Severities:       rule.Filters.Severity,
		MetricIds:        metricIDs,
		Environments:     rule.Filters.Environment,
		Recipients:       recipients,
		MaxNotifications: int32(rule.RateLimit.MaxNotifications),
		WindowSeconds:    int32(rule.RateLimit.WindowSeconds),
		Priority:         int32(rule.Priority),
		CreatedAt:        TimeToPgtypeTimestampz(rule.CreatedAt),
		UpdatedAt:        TimeToPgtypeTimestampz(rule.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error creating rule: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23502" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23503" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23505" {
				return &entities.DomainError{
					Message: "duplicate key value violates unique constraint",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}
	return nil
}

func (r *NotificationRepository) GetRuleByID(ctx context.Context, id, userID uuid.UUID) (*entities.NotificationRule, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	rule, err := r.queries.GetRuleByID(ctx, queries.GetRuleByIDParams{
		ID:     UUIDToPgtypeUUID(id),
		UserID: UUIDToPgtypeUUID(userID),
	})
	if err != nil {
		log.Errorf("Error getting rule: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "notification rule not found",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}

	return fromSqlcRule(rule)
}

func fromSqlcRule(notifRule queries.NotificationRule) (*entities.NotificationRule, error) {
	var notificationRule entities.NotificationRule
	err := json.Unmarshal(notifRule.Recipients, &notificationRule.Recipients)
	if err != nil {
		return nil, &entities.DomainError{
			Message: fmt.Sprintf("Error marshalling recipients: %v", err),
			Err:     err,
		}
	}
	notificationRule.ID = uuid.MustParse(notifRule.ID.String())
	notificationRule.UserID = uuid.MustParse(notifRule.UserID.String())
	notificationRule.Name = notifRule.Name
	notificationRule.Description = notifRule.Description.String
	notificationRule.Enabled = notifRule.Enabled
	notificationRule.Priority = int(notifRule.Priority)
	var events []entities.NotificationEvent
	for _, event := range notifRule.Events {
		events = append(events, entities.NotificationEvent(event))
	}
	var channels []entities.NotificationChannel
	for _, channel := range notifRule.Channels {
		channels = append(channels, entities.NotificationChannel(channel))
	}
	var experimentIDs []uuid.UUID
	for _, experimentID := range notifRule.ExperimentIds {
		experimentIDs = append(experimentIDs, uuid.MustParse(experimentID.String()))
	}
	var metricIDs []uuid.UUID
	for _, metricID := range notifRule.MetricIds {
		metricIDs = append(metricIDs, uuid.MustParse(metricID.String()))
	}
	var environments []string
	for _, environment := range notifRule.Environments {
		environments = append(environments, string(environment))
	}
	var severities []string
	for _, severity := range notifRule.Severities {
		severities = append(severities, string(severity))
	}
	notificationRule.RateLimit = &entities.RateLimit{
		MaxNotifications: int(notifRule.MaxNotifications),
		WindowSeconds:    int(notifRule.WindowSeconds),
	}
	notificationRule.Filters = &entities.NotificationFilters{
		ExperimentIDs: experimentIDs,
		Metrics:       metricIDs,
		Environment:   environments,
		Severity:      severities,
	}
	notificationRule.Events = events
	notificationRule.Channels = channels
	notificationRule.CreatedAt = notifRule.CreatedAt.Time
	notificationRule.UpdatedAt = notifRule.UpdatedAt.Time
	return &notificationRule, nil
}

func (r *NotificationRepository) GetRules(ctx context.Context, enabled *bool, event entities.NotificationEvent, experimentID uuid.UUID, severity string, metricID uuid.UUID, environment string) ([]*entities.NotificationRule, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	notifRules, err := r.queries.GetRules(ctx, queries.GetRulesParams{
		Enabled:      BoolToPgtypeBool(enabled),
		Event:        StringToText(string(event)),
		ExperimentID: UUIDToPgtypeUUID(experimentID),
		MetricID:     UUIDToPgtypeUUID(metricID),
		Severity:     StringToText(severity),
		Environment:  StringToText(environment),
	})
	if err != nil {
		log.Errorf("Error getting rules: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.NotificationRule{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}

	var rules []*entities.NotificationRule

	for _, rule := range notifRules {
		notificationRule, err := fromSqlcRule(rule)
		if err != nil {
			log.Errorf("Error converting rule to notification rule: %s", err)
			return nil, err
		}

		rules = append(rules, notificationRule)
	}

	return rules, nil
}

func (r *NotificationRepository) UpdateRule(ctx context.Context, rule *entities.NotificationRule) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	recipients, err := json.Marshal(rule.Recipients)
	if err != nil {
		log.Errorf("Error marshalling recipients: %s", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("Error marshalling recipients: %v", err),
			Err:     err,
		}
	}
	var events []string
	for _, event := range rule.Events {
		events = append(events, string(event))
	}
	var channels []string
	for _, channel := range rule.Channels {
		channels = append(channels, string(channel))
	}
	var experimentIDs []pgtype.UUID
	for _, experimentID := range rule.Filters.ExperimentIDs {
		experimentIDs = append(experimentIDs, UUIDToPgtypeUUID(experimentID))
	}
	var metricIDs []pgtype.UUID
	for _, metricID := range rule.Filters.Metrics {
		metricIDs = append(metricIDs, UUIDToPgtypeUUID(metricID))
	}
	//nolint:gosec
	_, err = r.queries.UpdateRule(ctx, queries.UpdateRuleParams{
		ID:               UUIDToPgtypeUUID(rule.ID),
		UserID:           UUIDToPgtypeUUID(rule.UserID),
		Name:             rule.Name,
		Description:      StringToText(rule.Description),
		Enabled:          rule.Enabled,
		Events:           events,
		Channels:         channels,
		ExperimentIds:    experimentIDs,
		Severities:       rule.Filters.Severity,
		MetricIds:        metricIDs,
		Environments:     rule.Filters.Environment,
		Recipients:       recipients,
		MaxNotifications: int32(rule.RateLimit.MaxNotifications),
		WindowSeconds:    int32(rule.RateLimit.WindowSeconds),
		Priority:         int32(rule.Priority),
		UpdatedAt:        TimeToPgtypeTimestampz(rule.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error updating rule: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return &entities.DomainError{
				Message: "failed to update rule",
				Err:     entities.ErrNotFound,
			}
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23502" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23503" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23505" {
				return &entities.DomainError{
					Message: "duplicate key value violates unique constraint",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}
	return nil
}

func (r *NotificationRepository) DeleteRule(ctx context.Context, id, userID uuid.UUID) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := r.queries.DeleteRule(ctx, queries.DeleteRuleParams{
		ID:     UUIDToPgtypeUUID(id),
		UserID: UUIDToPgtypeUUID(userID),
	})
	if err != nil {
		log.Errorf("Error deleting rule: %s", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("Error deleting notification rule: %v", err),
			Err:     err,
		}
	}
	return nil
}
