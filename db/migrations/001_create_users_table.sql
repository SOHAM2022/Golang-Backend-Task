-- Migration: Create users table
-- Why: Store user information with name and date of birth
-- SERIAL = auto-incrementing integer for IDs
-- TEXT = variable-length string
-- DATE = date without time (perfect for birthdate storage)

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create an index on name for faster lookups (optional but good practice)
CREATE INDEX idx_users_name ON users(name);
