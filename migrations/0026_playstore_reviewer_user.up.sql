-- Seed a dedicated Google Play Store reviewer account (password hash finalized on boot in migrate.go)

INSERT IGNORE INTO users (
    id,
    username,
    password_hash,
    display_name,
    xp,
    email,
    email_verified,
    has_password,
    referral_code,
    needs_profile_setup
) VALUES (
    '00000000-0000-4000-8000-000000000099',
    'playreviewer',
    '__PENDING_BCRYPT_ON_BOOT__',
    'Play Reviewer',
    450,
    'playreviewer@arminfo.in',
    true,
    true,
    'ERANKER1',
    false
);

INSERT IGNORE INTO streak_shields (user_id, shield_count)
VALUES ('00000000-0000-4000-8000-000000000099', 1);

INSERT IGNORE INTO user_stats (user_id, str_stat, agi_stat, vit_stat, end_stat, streak_shields)
VALUES ('00000000-0000-4000-8000-000000000099', 14, 12, 13, 11, 1);

INSERT IGNORE INTO user_profiles (
    user_id,
    primary_goal,
    experience,
    training_weekdays,
    session_minutes,
    equipment,
    units,
    consent_version,
    consent_at,
    onboarding_completed_at
) VALUES (
    '00000000-0000-4000-8000-000000000099',
    'general',
    'beginner',
    '[1, 3, 5]',
    30,
    'bodyweight',
    'metric',
    'v1',
    CURRENT_TIMESTAMP(6),
    CURRENT_TIMESTAMP(6)
);

INSERT IGNORE INTO habits (id, user_id, name, color, icon, schedule, habit_type, target_value, unit, xp_reward, stat_type)
VALUES
    ('00000000-0000-4000-8000-000000000101', '00000000-0000-4000-8000-000000000099', 'Hydrate 3L Water', '#22D3EE', 'water', 127, 'numeric', 3, 'L', 10, 'VIT'),
    ('00000000-0000-4000-8000-000000000102', '00000000-0000-4000-8000-000000000099', 'Deep Focus Session', '#A855F7', 'timer', 127, 'timer', 900, 'min', 15, 'END'),
    ('00000000-0000-4000-8000-000000000103', '00000000-0000-4000-8000-000000000099', 'Morning Mobility', '#F59E0B', 'bolt', 127, 'boolean', 1, '', 10, 'STR');

INSERT IGNORE INTO workout_splits (id, user_id, name, source, is_active, is_generated, profile_version, last_regenerated_at)
VALUES ('00000000-0000-4000-8000-000000000201', '00000000-0000-4000-8000-000000000099', 'E-Ranker Starter Split', 'generated', true, true, 'v1', CURRENT_TIMESTAMP(6));

INSERT IGNORE INTO workout_split_days (id, split_id, day_order, name, is_rest, weekday)
VALUES
    ('00000000-0000-4000-8000-000000000301', '00000000-0000-4000-8000-000000000201', 1, 'Upper Body Conditioning', false, 1),
    ('00000000-0000-4000-8000-000000000302', '00000000-0000-4000-8000-000000000201', 2, 'Active Recovery', true, 2),
    ('00000000-0000-4000-8000-000000000303', '00000000-0000-4000-8000-000000000201', 3, 'Full Body Strength', false, 3),
    ('00000000-0000-4000-8000-000000000304', '00000000-0000-4000-8000-000000000201', 4, 'Active Recovery', true, 4),
    ('00000000-0000-4000-8000-000000000305', '00000000-0000-4000-8000-000000000201', 5, 'Core & Conditioning', false, 5),
    ('00000000-0000-4000-8000-000000000306', '00000000-0000-4000-8000-000000000201', 6, 'Rest Day', true, 6),
    ('00000000-0000-4000-8000-000000000307', '00000000-0000-4000-8000-000000000201', 7, 'Rest Day', true, 7);

INSERT IGNORE INTO workout_split_exercises (id, split_day_id, exercise_order, exercise_name, target_sets, target_reps, notes)
VALUES
    ('00000000-0000-4000-8000-000000000401', '00000000-0000-4000-8000-000000000301', 1, 'Push-Ups', 3, '12', 'Controlled tempo'),
    ('00000000-0000-4000-8000-000000000402', '00000000-0000-4000-8000-000000000303', 1, 'Bodyweight Squats', 3, '15', 'Full depth'),
    ('00000000-0000-4000-8000-000000000403', '00000000-0000-4000-8000-000000000305', 1, 'Plank Hold', 3, '45s', 'Brace core');
