-- Serves the publication quota (CountRecentAds: user_id = ? AND created_at > ?), checked on every POST /ads.
CREATE INDEX ads_user_id_created_at_idx ON ads (user_id, created_at);
