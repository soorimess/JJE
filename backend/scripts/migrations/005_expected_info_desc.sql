-- Store expected info description alongside score details for display in results
ALTER TABLE score_details
  ADD COLUMN IF NOT EXISTS expected_info_description TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS max_score INT NOT NULL DEFAULT 0;
