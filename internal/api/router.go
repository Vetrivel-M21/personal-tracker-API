package api

import (
	"context"
	"net/http"
	"strings"
)

// Server holds the shared dependencies every handler needs.
type Server struct {
	cfg          *Config
	pool         *DB
	limiter      *RateLimiter
	fcmMgr       *fcmClientManager
	lbCache      *leaderboardCache
	locCache     *locationCache
	photonClient *http.Client
}

// NewServer constructs a Server ready to build routes from.
func NewServer(cfg *Config, pool *DB) *Server {
	return &Server{
		cfg:          cfg,
		pool:         pool,
		limiter:      NewRateLimiter(cfg),
		fcmMgr:       &fcmClientManager{},
		lbCache:      newLeaderboardCache(),
		locCache:     newLocationCache(),
		photonClient: newPhotonHTTPClient(),
	}
}

// PurgeExpiredSessions deletes session rows expired more than 30 days ago.
// Exported so cmd/api's daily cleanup ticker can call it.
func (s *Server) PurgeExpiredSessions(ctx context.Context) error {
	return purgeExpiredSessions(ctx, s.pool)
}

// withAuthExceptPublic wraps next with requireAuth, except for /healthz,
// /api/auth/*, and optional-auth endpoints which remain reachable without a session.
func (s *Server) withAuthExceptPublic(next http.Handler) http.Handler {
	protected := s.requireAuth(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" ||
			r.URL.Path == "/healthz" ||
			r.URL.Path == "/privacy-policy" ||
			r.URL.Path == "/privacy" ||
			r.URL.Path == "/terms" ||
			r.URL.Path == "/terms-of-service" ||
			r.URL.Path == "/account-deletion" ||
			r.URL.Path == "/delete-account" ||
			r.URL.Path == "/api/config/features" ||
			strings.HasPrefix(r.URL.Path, "/api/auth/") {
			next.ServeHTTP(w, r)
			return
		}

		// Optional-auth endpoints: allow anonymous access, enrich with user id if valid token exists
		if (r.URL.Path == "/api/events" && r.Method == http.MethodPost) ||
			(r.URL.Path == "/api/competition/leaderboard" && r.Method == http.MethodGet) {
			if token, ok := accessTokenFromRequest(r); ok {
				if uid, err := parseAccessToken(s.cfg.JWTSecret, token); err == nil {
					r = r.WithContext(contextWithUserID(r.Context(), uid))
				}
			}
			next.ServeHTTP(w, r)
			return
		}

		protected.ServeHTTP(w, r)
	})
}

// Routes builds the full handler chain: recovery -> logging -> origin check
// -> auth (except public routes) -> mux.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.handleLandingPage)
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /api/config/features", s.handleGetFeatureFlags)
	mux.HandleFunc("GET /privacy-policy", s.handlePrivacyPolicy)
	mux.HandleFunc("GET /privacy", s.handlePrivacyPolicy)
	mux.HandleFunc("GET /terms-of-service", s.handleTermsOfService)
	mux.HandleFunc("GET /terms", s.handleTermsOfService)
	mux.HandleFunc("GET /account-deletion", s.handleAccountDeletion)
	mux.HandleFunc("GET /delete-account", s.handleAccountDeletion)

	mux.HandleFunc("POST /api/auth/signup", s.handleSignup)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("POST /api/auth/refresh", s.handleRefresh)
	mux.HandleFunc("POST /api/auth/google", s.handleGoogleLogin)
	mux.HandleFunc("POST /api/auth/verify-email", s.handleVerifyEmail)
	mux.HandleFunc("POST /api/auth/resend-verification", s.handleResendVerification)
	mux.HandleFunc("POST /api/auth/forgot-password", s.handleForgotPassword)
	mux.HandleFunc("POST /api/auth/reset-password", s.handleResetPassword)
	mux.HandleFunc("POST /api/auth/email/request-otp", s.handleRequestEmailLoginOTP)
	mux.HandleFunc("POST /api/auth/email/verify-otp", s.handleVerifyEmailLoginOTP)

	mux.HandleFunc("GET /api/me", s.handleGetMe)
	mux.HandleFunc("PATCH /api/me", s.handleUpdateMe)
	mux.HandleFunc("PUT /api/me/preferences", s.handleUpdatePreferences)
	mux.HandleFunc("GET /api/me/profile", s.handleGetUserProfile)
	mux.HandleFunc("PUT /api/me/profile", s.handlePutUserProfile)
	mux.HandleFunc("POST /api/me/consent", s.handlePostConsent)
	mux.HandleFunc("DELETE /api/me", s.handleDeleteAccount)
	mux.HandleFunc("PATCH /api/me/password", s.handleChangePassword)
	mux.HandleFunc("GET /api/me/stats", s.handleGetMeStats)
	mux.HandleFunc("GET /api/me/export", s.handleExportData)
	mux.HandleFunc("PUT /api/me/notifications/token", s.handleUpsertDeviceToken)
	mux.HandleFunc("DELETE /api/me/notifications/token", s.handleDeleteDeviceToken)
	mux.HandleFunc("GET /api/me/notifications/preferences", s.handleGetNotificationPreferences)
	mux.HandleFunc("PUT /api/me/notifications/preferences", s.handlePutNotificationPreferences)
	mux.HandleFunc("POST /api/me/notifications/test", s.handleTestNotification)

	mux.HandleFunc("POST /api/focus-sessions", s.handleLogFocusSession)
	mux.HandleFunc("GET /api/focus-sessions", s.handleListFocusSessions)

	mux.HandleFunc("GET /api/calisthenics/skills", s.handleListCalisthenicsSkills)
	mux.HandleFunc("POST /api/calisthenics/skills/{skillId}/unlock", s.handleUnlockCalisthenicsSkill)

	mux.HandleFunc("GET /api/habits", s.handleListHabits)
	mux.HandleFunc("POST /api/habits", s.handleCreateHabit)
	mux.HandleFunc("PATCH /api/habits/{id}", s.handleUpdateHabit)
	mux.HandleFunc("DELETE /api/habits/{id}", s.handleDeleteHabit)
	mux.HandleFunc("POST /api/habits/{id}/restore", s.handleRestoreHabit)

	mux.HandleFunc("GET /api/todos", s.handleListTodos)
	mux.HandleFunc("POST /api/todos", s.handleCreateTodo)
	mux.HandleFunc("PATCH /api/todos/{id}", s.handleUpdateTodo)
	mux.HandleFunc("DELETE /api/todos/{id}", s.handleDeleteTodo)

	mux.HandleFunc("GET /api/progress/{date}", s.handleGetProgress)
	mux.HandleFunc("GET /api/progress", s.handleListProgress)
	mux.HandleFunc("PUT /api/progress/{date}", s.handleUpsertProgress)
	mux.HandleFunc("DELETE /api/progress/{date}", s.handleDeleteProgress)

	mux.HandleFunc("GET /api/activity/today", s.handleGetTodayActivity)
	mux.HandleFunc("PUT /api/activity/today", s.handleUpsertTodayActivity)
	mux.HandleFunc("GET /api/activity/summary", s.handleGetActivitySummary)
	mux.HandleFunc("PATCH /api/activity/goals", s.handleUpdateActivityGoals)

	mux.HandleFunc("GET /api/leaderboard", s.handleLeaderboard)
	mux.HandleFunc("GET /api/users", s.handleListUsers)
	mux.HandleFunc("GET /api/users/{id}/habits-summary", s.handleUserHabitsSummary)
	mux.HandleFunc("POST /api/users/{id}/kudos", s.handleGiveKudos)

	mux.HandleFunc("GET /api/workouts/templates", s.handleListWorkoutTemplates)
	mux.HandleFunc("GET /api/workouts/templates/{id}", s.handleGetWorkoutTemplate)
	mux.HandleFunc("POST /api/workouts/templates/{id}/clone", s.handleCloneWorkoutTemplate)
	mux.HandleFunc("GET /api/workouts/splits", s.handleListWorkoutSplits)
	mux.HandleFunc("POST /api/workouts/splits", s.handleCreateWorkoutSplit)
	mux.HandleFunc("GET /api/workouts/splits/active", s.handleGetActiveWorkoutSplit)
	mux.HandleFunc("POST /api/workouts/splits/deactivate", s.handleDeactivateWorkoutSplit)
	mux.HandleFunc("GET /api/workouts/splits/{id}", s.handleGetWorkoutSplit)
	mux.HandleFunc("PATCH /api/workouts/splits/{id}", s.handleUpdateWorkoutSplit)
	mux.HandleFunc("DELETE /api/workouts/splits/{id}", s.handleDeleteWorkoutSplit)
	mux.HandleFunc("POST /api/workouts/splits/{id}/activate", s.handleActivateWorkoutSplit)
	mux.HandleFunc("POST /api/workouts/splits/{id}/days", s.handleAddSplitDay)
	mux.HandleFunc("PUT /api/workouts/splits/{id}/days/reorder", s.handleReorderSplitDays)
	mux.HandleFunc("PATCH /api/workouts/splits/{id}/days/{dayId}", s.handleUpdateSplitDay)
	mux.HandleFunc("DELETE /api/workouts/splits/{id}/days/{dayId}", s.handleDeleteSplitDay)
	mux.HandleFunc("POST /api/workouts/splits/{id}/days/{dayId}/exercises", s.handleAddSplitExercise)
	mux.HandleFunc("PUT /api/workouts/splits/{id}/days/{dayId}/exercises/reorder", s.handleReorderSplitExercises)
	mux.HandleFunc("PATCH /api/workouts/splits/{id}/days/{dayId}/exercises/{exId}", s.handleUpdateSplitExercise)
	mux.HandleFunc("DELETE /api/workouts/splits/{id}/days/{dayId}/exercises/{exId}", s.handleDeleteSplitExercise)

	mux.HandleFunc("POST /api/workouts/sessions", s.handleLogWorkoutSession)
	mux.HandleFunc("GET /api/workouts/sessions", s.handleListWorkoutSessions)
	mux.HandleFunc("POST /api/workout-sessions", s.handleLogWorkoutSession)
	mux.HandleFunc("GET /api/workout-sessions", s.handleListWorkoutSessions)
	mux.HandleFunc("GET /api/workouts/sessions/{id}", s.handleGetWorkoutSession)
	mux.HandleFunc("PUT /api/workouts/sessions/{id}", s.handleUpdateWorkoutSession)
	mux.HandleFunc("DELETE /api/workouts/sessions/{id}", s.handleDeleteWorkoutSession)
	mux.HandleFunc("GET /api/workouts/exercise-names", s.handleListExerciseNames)
	mux.HandleFunc("GET /api/workouts/exercise-history/{name}", s.handleGetExerciseHistory)
	mux.HandleFunc("GET /api/exercises", s.handleListExercises)

	// Personalized Plan Engine
	mux.HandleFunc("POST /api/plans/generate", s.handleGeneratePlan)
	mux.HandleFunc("POST /api/plans/accept", s.handleAcceptPlan)
	mux.HandleFunc("POST /api/plans/regenerate", s.handleRegeneratePlan)

	// Hunter System & Level-up quests
	mux.HandleFunc("GET /api/quests/today", s.handleGetTodayQuest)
	mux.HandleFunc("POST /api/quests/{id}/start", s.handleStartQuest)
	mux.HandleFunc("PUT /api/quests/{id}/progress", s.handleUpdateQuestProgress)
	mux.HandleFunc("POST /api/quests/{id}/complete", s.handleCompleteQuest)
	mux.HandleFunc("GET /api/me/system", s.handleGetHunterSystemProfile)
	mux.HandleFunc("GET /api/levels", s.handleGetLevels)

	// Challenge competition & local leaderboard
	mux.HandleFunc("POST /api/competition/attempts", s.requireCompetitionEnabled(s.handleSubmitAttempt))
	mux.HandleFunc("POST /api/competition/attempts/{id}/report", s.requireCompetitionEnabled(s.handleReportAttempt))
	mux.HandleFunc("GET /api/competition/attempts/mine", s.requireCompetitionEnabled(s.handleListMyAttempts))
	mux.HandleFunc("GET /api/competition/leaderboard", s.requireCompetitionEnabled(s.handleGetChallengeLeaderboard))
	mux.HandleFunc("GET /api/locations/suggest", s.handleLocationSuggest)

	// Admin verification & moderation of attempts
	mux.HandleFunc("GET /api/admin/attempts/pending", s.handleAdminListPendingAttempts)
	mux.HandleFunc("GET /api/admin/attempts/reports", s.handleAdminListReports)
	mux.HandleFunc("PATCH /api/admin/attempts/reports/{id}", s.handleAdminReviewReport)
	mux.HandleFunc("PATCH /api/admin/attempts/{id}", s.handleAdminReviewAttempt)
	mux.HandleFunc("PATCH /api/admin/users/{id}/arena-status", s.handleAdminSetArenaStatus)

	// Referrals, viral growth & telemetry
	mux.HandleFunc("POST /api/events", s.handleRecordEvent)
	mux.HandleFunc("GET /api/events/stats", s.handleGetGrowthMetrics)
	mux.HandleFunc("GET /api/referrals/stats", s.handleGetReferralStats)

	var handler http.Handler = mux
	handler = s.rateLimitMiddleware(handler)
	handler = s.withAuthExceptPublic(handler)
	handler = s.requireOrigin(handler)
	handler = loggingMiddleware(handler)
	handler = recoverMiddleware(handler)
	return handler
}
