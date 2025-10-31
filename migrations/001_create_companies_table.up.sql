-- Create companies table
CREATE TABLE IF NOT EXISTS companies (
    id UUID PRIMARY KEY,
    name VARCHAR(15) NOT NULL UNIQUE,
    description TEXT,
    amount_of_employees INTEGER NOT NULL CHECK (amount_of_employees >= 0),
    registered BOOLEAN NOT NULL DEFAULT false,
    type VARCHAR(50) NOT NULL CHECK (type IN ('Corporations', 'NonProfit', 'Cooperative', 'Sole Proprietorship')),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create index on name for faster lookups
CREATE INDEX idx_companies_name ON companies(name);

-- Create index on type for filtering
CREATE INDEX idx_companies_type ON companies(type);
