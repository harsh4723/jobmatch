CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    location TEXT NOT NULL,
    skills TEXT[] NOT NULL,
    min_salary INT NOT NULL,
    max_salary INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
