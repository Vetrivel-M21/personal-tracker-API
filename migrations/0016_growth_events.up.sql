-- Migration 0016: Growth Events & Viral Tracking

CREATE TABLE growth_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    event_name text NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Indexes for event aggregation and user attribution queries
CREATE INDEX growth_events_name_created_idx ON growth_events (event_name, created_at DESC);
CREATE INDEX growth_events_user_created_idx ON growth_events (user_id, created_at DESC);
CREATE INDEX growth_events_created_at_idx ON growth_events (created_at DESC);

