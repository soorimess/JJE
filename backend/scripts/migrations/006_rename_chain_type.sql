-- Add 'chain' to evaluation_type enum and migrate existing data
ALTER TYPE evaluation_type ADD VALUE IF NOT EXISTS 'chain';

-- Migrate existing chain_end_only evaluations to chain
UPDATE evaluations SET type = 'chain' WHERE type = 'chain_end_only';
