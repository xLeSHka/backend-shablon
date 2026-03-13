package postgres

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	queries "go_src/internal/infra/postgres/sqlc"
)

func ExecInTx(ctx context.Context, pool *pgxpool.Pool, action func(tq *queries.Queries) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	tq := queries.New(tx)

	if err = action(tq); err != nil {
		if txErr := tx.Rollback(ctx); txErr != nil {
			return txErr
		}
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		if txErr := tx.Rollback(ctx); txErr != nil {
			return txErr
		}
		return err
	}

	return nil
}

func UUIDPToPgtypeUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{
			Valid: false,
		}
	}
	return UUIDToPgtypeUUID(*id)
}

func UUIDToPgtypeUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{
			Valid: false,
		}
	}
	data, err := id.MarshalBinary()
	if err != nil {
		return pgtype.UUID{
			Valid: false,
		}
	}
	return pgtype.UUID{
		Bytes: [16]byte(data),
		Valid: true,
	}
}

func StringToText(text string) pgtype.Text {
	if text == "" {
		return pgtype.Text{
			Valid: false,
		}
	}
	return pgtype.Text{
		String: text,
		Valid:  true,
	}
}

func IntPToPgtypeInt4(num *int) pgtype.Int4 {
	if num == nil {
		return pgtype.Int4{
			Valid: false,
		}
	}
	//nolint:gosec
	return pgtype.Int4{
		Int32: int32(*num),
		Valid: true,
	}
}

func IntToPgtypeInt4(num int) pgtype.Int4 {
	//nolint:gosec
	return pgtype.Int4{
		Int32: int32(num),
		Valid: true,
	}
}

func NumericToFloat(numeric pgtype.Numeric) float64 {
	number, err := numeric.Float64Value()
	if err != nil || !numeric.Valid {
		return 0
	}
	return number.Float64
}

func FloatToNumeric(number float64) (value pgtype.Numeric) {
	parse := strconv.FormatFloat(number, 'f', -1, 64)
	if err := value.Scan(parse); err != nil {
		return pgtype.Numeric{Valid: false}
	}
	return value
}

func TimeToPgtypeTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{
			Valid: false,
		}
	}
	if t.IsZero() {
		return pgtype.Timestamptz{
			Valid: false,
		}
	}
	return pgtype.Timestamptz{
		Time:  *t,
		Valid: true,
	}
}

func TimeToPgtypeTimestampz(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{Valid: false}
	}
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func BoolToPgtypeBool(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{Valid: false}
	}

	return pgtype.Bool{Bool: *b, Valid: true}
}

func setIntersection(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return []string{}
	}
	setA := make(map[string]struct{}, len(a))
	for _, v := range a {
		setA[strings.ToLower(v)] = struct{}{}
	}

	var intersection []string
	seen := make(map[string]struct{})

	for _, v := range b {
		lowerV := strings.ToLower(v)
		if _, exists := setA[lowerV]; exists {
			if _, alreadyAdded := seen[lowerV]; !alreadyAdded {
				intersection = append(intersection, v)
				seen[lowerV] = struct{}{}
			}
		}
	}

	return intersection
}

func jaccardSimilarity(a, b map[string]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0.0
	}

	intersection := 0
	for k := range a {
		if _, ok := b[k]; ok {
			intersection++
		}
	}

	union := len(a) + len(b) - intersection

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}
