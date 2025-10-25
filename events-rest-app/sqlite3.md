# SQLite3 commands


```bash
  Enter CLI
sqlite3 api.db

--- List tables 
.tables

-- Show table schema (column names, types, constraints)
.schema users

-- Enable pretty printing (recommended)
.headers on
.mode column
.width auto

-- View all data in the chosen table
SELECT * FROM users;

-- Search by email (or any field)
SELECT id, email FROM users WHERE email = 'alice@example.com';

-- Partial match (e.g., domain)
SELECT id, email FROM users WHERE email LIKE '%@example.com';

-- Delete by ID (safest – uses primary key)
DELETE FROM users WHERE id = 1;

-- Quit CLI
.q
