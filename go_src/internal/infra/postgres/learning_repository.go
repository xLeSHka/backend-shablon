package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
	"go_src/pkg/dsl"
)

type LearningRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewLearningRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *LearningRepository {
	return &LearningRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *LearningRepository) Create(ctx context.Context, l *entities.ExperimentLearning) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := ExecInTx(ctx, r.pgxpool, func(tq *queries.Queries) error {
		_, err := r.queries.CreateLearning(ctx, queries.CreateLearningParams{
			ExperimentID: UUIDToPgtypeUUID(l.ExperimentID),
			Hypothesis:   l.Hypothesis,
			MetricID:     UUIDToPgtypeUUID(l.MetricID),
			Result:       string(l.Result),
			Action:       string(l.Action),
			Reason:       string(l.Reason),
			Outcome:      l.Outcome,
			Insights:     StringToText(l.Insights),
			FlagKey:      l.FlagKey,
			Target:       StringToText(l.Target),
			CreatedBy:    UUIDToPgtypeUUID(l.CreatedBy),
			CreatedAt:    TimeToPgtypeTimestampz(l.CreatedAt),
			UpdatedAt:    TimeToPgtypeTimestampz(l.UpdatedAt),
		})
		if err != nil {
			return err
		}
		snapshotJSON, err := json.Marshal(l)
		if err != nil {
			return err
		}
		//nolint:gosec
		_, err = tq.CreateLearningSnapshot(ctx, queries.CreateLearningSnapshotParams{
			ID:             UUIDToPgtypeUUID(uuid.New()),
			ExperimentID:   UUIDToPgtypeUUID(l.ExperimentID),
			ChangedBy:      UUIDToPgtypeUUID(l.CreatedBy),
			ChangedAt:      TimeToPgtypeTimestampz(l.CreatedAt),
			ConfigSnapshot: snapshotJSON,
			ChangeReason:   StringToText(l.Hypothesis),
		})
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Errorf("Error creating learning: %s", err)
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
		if errors.Is(err, pgx.ErrNoRows) {
			return &entities.DomainError{
				Message: "failed to add approvers to group",
				Err:     entities.ErrNotFound,
			}
		}
		return &entities.DomainError{
			Message: "Failed to create learning experiment",
			Err:     err,
		}
	}
	return err
}

const (
	wFlagKey       = 4
	wLayerID       = 3
	wMetricEach    = 2
	wMetricMax     = 6
	wGuardrailEach = 1
	wGuardrailMax  = 3
	wTargetingMax  = 4.0
	scoreMax       = float64(wFlagKey + wLayerID + wMetricMax + wGuardrailMax + wTargetingMax)
)

type GuardrailIncidentJSON struct {
	MetricName  string    `json:"metric_name"`
	MetricType  string    `json:"metric_type"`
	MetricValue float64   `json:"metric_value"`
	Threshold   float64   `json:"threshold"`
	Action      string    `json:"action"`
	VariantName string    `json:"variant_name"`
	TriggeredAt time.Time `json:"triggered_at"`
}

func (r *LearningRepository) GetByExperimentID(ctx context.Context, id uuid.UUID) (*entities.ExperimentLearning, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	learning, err := r.queries.GetLearningByExperimentID(ctx, UUIDToPgtypeUUID(id))
	if err != nil {
		log.Errorf("Error getting learning: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "Learning not found",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}
	return fromSqlcLearning(learning)
}

func fromSqlcLearning(learning queries.GetLearningByExperimentIDRow) (*entities.ExperimentLearning, error) {
	guardrails, err := generateGuardrailUsed(learning.GuardrailIncidents)
	if err != nil {
		return nil, err
	}
	return &entities.ExperimentLearning{
		ExperimentID:   uuid.MustParse(learning.ExperimentID.String()),
		Hypothesis:     learning.Hypothesis,
		MetricID:       uuid.MustParse(learning.MetricID.String()),
		Result:         entities.LearningResult(learning.Result),
		Action:         entities.LearningAction(learning.Action),
		Outcome:        learning.Outcome,
		Insights:       learning.Insights.String,
		FlagKey:        learning.FlagKey,
		Reason:         learning.Reason,
		GuardrailsUsed: guardrails,
		LayerID:        learning.LayerID.String,
		MetricTypes:    learning.MetricTypes,
		Target:         learning.Target.String,
		CreatedBy:      uuid.MustParse(learning.CreatedBy.String()),
		CreatedAt:      learning.CreatedAt.Time,
		UpdatedAt:      learning.UpdatedAt.Time,
	}, nil
}

func (r *LearningRepository) Update(ctx context.Context, l *entities.ExperimentLearning) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := ExecInTx(ctx, r.pgxpool, func(tq *queries.Queries) error {
		_, err := r.queries.UpdateLearning(ctx, queries.UpdateLearningParams{
			ExperimentID: UUIDToPgtypeUUID(l.ExperimentID),
			Hypothesis:   l.Hypothesis,
			MetricID:     UUIDToPgtypeUUID(l.MetricID),
			Result:       string(l.Result),
			Action:       string(l.Action),
			Reason:       l.Reason,
			Outcome:      l.Outcome,
			LayerID:      StringToText(l.LayerID),
			Insights:     StringToText(l.Insights),
			FlagKey:      l.FlagKey,
			Target:       StringToText(l.Target),
			UpdatedAt:    TimeToPgtypeTimestampz(l.UpdatedAt),
		})
		if err != nil {
			return err
		}
		snapshotJSON, err := json.Marshal(l)
		if err != nil {
			return err
		}
		_, err = tq.CreateLearningSnapshot(ctx, queries.CreateLearningSnapshotParams{
			ID:             UUIDToPgtypeUUID(uuid.New()),
			ExperimentID:   UUIDToPgtypeUUID(l.ExperimentID),
			ChangedBy:      UUIDToPgtypeUUID(l.CreatedBy),
			ChangedAt:      TimeToPgtypeTimestampz(l.CreatedAt),
			ChangeReason:   StringToText(l.Hypothesis),
			ConfigSnapshot: snapshotJSON,
		})
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Errorf("Error updating learning: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return &entities.DomainError{
				Message: "Learning not found",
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
			Message: err.Error(),
			Err:     err,
		}
	}
	return nil
}

func generateGuardrailUsed(guardrailIncidents []byte) ([]string, error) {
	var incidents []GuardrailIncidentJSON
	if err := json.Unmarshal(guardrailIncidents, &incidents); err != nil {
		return nil, &entities.DomainError{
			Message: "Failed to parse guardrail incidents",
			Err:     err,
		}
	}
	guardrails := make([]string, 0, len(incidents))
	for _, guardrailIncident := range incidents {
		guardrails = append(guardrails, fmt.Sprintf(
			"Metric name: %s\tMetric type: %s\tMetric value: %v\tThreshold: %v\tAction: %s\tVariant name: %v\tTriggered at: %v",
			guardrailIncident.MetricName,
			guardrailIncident.MetricType,
			guardrailIncident.MetricValue,
			guardrailIncident.Threshold,
			guardrailIncident.Action,
			guardrailIncident.VariantName,
			guardrailIncident.TriggeredAt.Format(time.RFC3339),
		))
	}
	return guardrails, nil
}

func (r *LearningRepository) GetTotalVersions(ctx context.Context, id, experimentId uuid.UUID) (int64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	total, err := r.queries.GetTotalLearningVersions(ctx, queries.GetTotalLearningVersionsParams{
		ID:           UUIDToPgtypeUUID(id),
		ExperimentID: UUIDToPgtypeUUID(experimentId),
	})
	if err != nil {
		log.Errorf("Error getting total learning versions: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, &entities.DomainError{
			Message: "Failed to get total learning versions",
			Err:     err,
		}
	}
	return total, nil
}

func (r *LearningRepository) GetLearningVersions(ctx context.Context, id, changedBy uuid.UUID, filter entities.PaginationFilter) ([]*entities.LearningVersion, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	learnings, err := r.queries.GetLearningSnapshots(ctx, queries.GetLearningSnapshotsParams{
		ExperimentID: UUIDToPgtypeUUID(id),
		ChangedBy:    UUIDToPgtypeUUID(changedBy),
		Limit:        int32(filter.Limit),
		Offset:       int32(filter.Offset),
	})
	if err != nil {
		log.Errorf("Error getting learning snapshots: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.LearningVersion{}, nil
		}
		return nil, &entities.DomainError{
			Message: "Failed to get learning snapshots",
			Err:     err,
		}
	}
	results := make([]*entities.LearningVersion, 0, len(learnings))
	for _, learning := range learnings {
		ver, err := fromSqlcToLearningVersion(learning)
		if err != nil {
			log.Errorf("Error converting learning versions: %s", err)
			return nil, &entities.DomainError{
				Message: "Failed to convert learning versions",
				Err:     err,
			}
		}
		results = append(results, ver)

	}
	return results, nil
}

func (r *LearningRepository) GetLearningVersion(ctx context.Context, id, experimentID uuid.UUID) (*entities.LearningVersion, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	learning, err := r.queries.GetLearningVersion(ctx, queries.GetLearningVersionParams{
		ID:           UUIDToPgtypeUUID(id),
		ExperimentID: UUIDToPgtypeUUID(experimentID),
	})
	if err != nil {
		log.Errorf("Error getting learning version: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "Failed to get learning version",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "Failed to get learning version",
			Err:     err,
		}
	}
	return fromSqlcToLearningVersion(learning)
}

func fromSqlcToLearningVersion(version queries.ExperimentLearningsVersion) (*entities.LearningVersion, error) {
	var learning entities.LearningVersion
	err := json.Unmarshal(version.ConfigSnapshot, &learning)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Failed to parse learning version",
			Err:     err,
		}
	}
	return &entities.LearningVersion{
		ID:           uuid.MustParse(version.ID.String()),
		ExperimentID: uuid.MustParse(version.ExperimentID.String()),
		ChangeReason: version.ChangeReason.String,
		Snapshot:     learning,
		CreatedBy:    uuid.MustParse(version.ChangedBy.String()),
		CreatedAt:    version.ChangedAt.Time,
	}, nil
}

func (r *LearningRepository) FindSimilar(ctx context.Context, id uuid.UUID, limit *int) ([]*entities.ExperimentLearning, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	learning, err := r.queries.GetLearningByExperimentID(ctx, UUIDToPgtypeUUID(id))
	if err != nil {
		log.Errorf("Error getting learning: %s", err)
		return nil, fmt.Errorf("source learning not found: %w", err)
	}
	lim := 5
	if limit == nil {
		limit = &lim
	}
	targeting := dsl.ExtractTargetingTokens(learning.Target.String)
	learnings, err := r.queries.GetCandidatesForSimilarity(ctx, queries.GetCandidatesForSimilarityParams{
		ExperimentID: UUIDToPgtypeUUID(id),
		Limit:        int32(500),
	})
	if err != nil {
		log.Errorf("Error getting candidates: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.ExperimentLearning{}, nil
		}
		return nil, &entities.DomainError{
			Message: fmt.Sprintf("Failed to get candidates for similarity: %v", err),
			Err:     err,
		}
	}
	type scored struct {
		l     *entities.ExperimentLearning
		score float64
	}
	var candidates []scored
	for _, learn := range learnings {
		lEntity := fromSqlcGetCandidates(learn)
		sc := 0.0
		if lEntity.FlagKey == learning.FlagKey {
			sc += wFlagKey
		}
		if lEntity.LayerID != "" && lEntity.LayerID == learning.LayerID.String {
			sc += wLayerID
		}
		if overlap := setIntersection(learning.MetricTypes, lEntity.MetricTypes); len(overlap) > 0 {
			pts := math.Min(float64(len(overlap)*wMetricEach), wMetricEach)
			sc += pts
		}
		lEntityTargeting := dsl.ExtractTargetingTokens(lEntity.Target)
		if j := jaccardSimilarity(targeting, lEntityTargeting); j > 0 {
			pts := j * wTargetingMax
			sc += pts
		}
		guardrails, err := generateGuardrailUsed(learning.GuardrailIncidents)
		if err != nil {
			log.Errorf("Error generating guardrails: %s", err)
			return nil, err
		}
		lEntity.GuardrailsUsed = guardrails
		if sc > 0 {
			candidates = append(candidates, scored{l: lEntity, score: sc})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})
	result := make([]*entities.ExperimentLearning, 0, min(len(candidates), *limit))
	if len(candidates) < *limit {
		for _, candidate := range candidates {
			result = append(result, candidate.l)
		}
	} else {
		for _, candidate := range candidates[:*limit] {
			result = append(result, candidate.l)
		}
	}
	return result, nil
}

func fromSqlcGetCandidates(learning queries.GetCandidatesForSimilarityRow) *entities.ExperimentLearning {
	return &entities.ExperimentLearning{
		ExperimentID: uuid.MustParse(learning.ExperimentID.String()),
		Hypothesis:   learning.Hypothesis,
		MetricID:     uuid.MustParse(learning.MetricID.String()),
		Result:       entities.LearningResult(learning.Result),
		Action:       entities.LearningAction(learning.Action),
		Outcome:      learning.Outcome,
		Reason:       learning.Reason,
		Insights:     learning.Insights.String,
		FlagKey:      learning.FlagKey,
		LayerID:      learning.LayerID.String,
		MetricTypes:  learning.MetricTypes,
		Target:       learning.Target.String,
		CreatedBy:    uuid.MustParse(learning.CreatedBy.String()),
		CreatedAt:    learning.CreatedAt.Time,
		UpdatedAt:    learning.UpdatedAt.Time,
	}
}
