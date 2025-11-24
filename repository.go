package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Job struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	Skills      []string  `json:"skills"`
	MinSalary   int       `json:"min_salary"`
	MaxSalary   int       `json:"max_salary"`
	CreatedAt   time.Time `json:"created_at"`
}

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

func (r *Repo) CreateJob(ctx context.Context, j *Job) error {
	j.ID = uuid.New()
	j.CreatedAt = time.Now()

	_, err := r.db.Exec(ctx, `
		INSERT INTO jobs (id, title, description, location, skills, min_salary, max_salary, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, j.ID, j.Title, j.Description, j.Location, j.Skills, j.MinSalary, j.MaxSalary, j.CreatedAt)
	return err
}

func (r *Repo) GetJob(ctx context.Context, id uuid.UUID) (*Job, error) {
	j := Job{}
	err := r.db.QueryRow(ctx, `
		SELECT id, title, description, location, skills, min_salary, max_salary, created_at
		FROM jobs WHERE id = $1
	`, id).Scan(&j.ID, &j.Title, &j.Description, &j.Location, &j.Skills,
		&j.MinSalary, &j.MaxSalary, &j.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &j, err
}

func (r *Repo) QueryJobs(ctx context.Context, location string, minSalary int, skills []string) ([]Job, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, description, location, skills, min_salary, max_salary, created_at
		FROM jobs
		WHERE ($1 = '' OR location = $1)
		AND ($2 = 0 OR max_salary >= $2)
	`, location, minSalary)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var result []Job

	for rows.Next() {
		var j Job
		err := rows.Scan(&j.ID, &j.Title, &j.Description, &j.Location, &j.Skills,
			&j.MinSalary, &j.MaxSalary, &j.CreatedAt)
		if err != nil {
			return nil, err
		}

		if containsAll(j.Skills, skills) {
			result = append(result, j)
		}
	}
	return result, nil
}

func containsAll(jobSkills, req []string) bool {
	m := map[string]bool{}
	for _, s := range jobSkills {
		m[s] = true
	}
	for _, r := range req {
		if !m[r] {
			return false
		}
	}
	return true
}

func SerializeQuery(key string, val interface{}) string {
	b, _ := json.Marshal(val)
	return key + ":" + string(b)
}
