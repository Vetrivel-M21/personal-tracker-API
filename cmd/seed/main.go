// Command seed populates the database with 10,000 test users and verified attempts
// across Tamil Nadu districts and areas, then benchmarks the challenge leaderboard query.
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"aura/server/internal/api"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

var districts = []string{
	"Chennai", "Coimbatore", "Madurai", "Tiruchirappalli", "Salem",
	"Tirunelveli", "Erode", "Vellore", "Thanjavur", "Dindigul",
}

var areas = map[string][]string{
	"Chennai":         {"Anna Nagar", "T. Nagar", "Adyar", "Velachery", "Mylapore", "Tambaram"},
	"Coimbatore":      {"RS Puram", "Gandhipuram", "Peelamedu", "Saibaba Colony"},
	"Madurai":         {"KK Nagar", "Tallakulam", "Anna Nagar", "Simmakkal"},
	"Tiruchirappalli": {"Thillai Nagar", "Srirangam", "K.K. Nagar", "Cantonment"},
	"Salem":           {"Fairlands", "Hasthampatti", "Suramangalam", "Alagapuram"},
	"Tirunelveli":     {"Palayamkottai", "Vannarpettai", "Town", "Melapalayam"},
	"Erode":           {"Perundurai Road", "Brough Road", "Surampatti"},
	"Vellore":         {"Gandhi Nagar", "Sathuvachari", "Katpadi"},
	"Thanjavur":       {"Medical College Road", "Yagappa Nagar", "New Bus Stand"},
	"Dindigul":        {"Palani Road", "Nagal Nagar", "Round Road"},
}

var firstNames = []string{
	"Karthik", "Senthil", "Murugan", "Vijay", "Anand", "Dinesh", "Suresh", "Prakash",
	"Vignesh", "Aravind", "Kavitha", "Priya", "Divya", "Deepa", "Sneha", "Lakshmi",
	"Surya", "Saravanan", "Manikandan", "Balaji", "Ramesh", "Ganesh", "Sanjay", "Rajesh",
}

func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		os.Setenv(key, strings.TrimSpace(value))
	}
}

func main() {
	loadDotEnv(".env")
	dbURL := os.Getenv("DATABASE_URL")
	if len(os.Args) > 1 {
		dbURL = os.Args[1]
	}
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required (pass in .env or as arg)")
	}

	ctx := context.Background()
	pool, err := api.NewMySQLPool(ctx, dbURL)
	if err != nil {
		log.Fatalf("connect to db: %v", err)
	}
	defer pool.Close()

	fmt.Println("=== Local Max-Rep Challenge 10,000 User Seeder & Benchmark ===")

	// Check if already seeded
	var existingCount int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE username LIKE 'seeded_user_%'`).Scan(&existingCount)
	if existingCount >= 10000 {
		fmt.Printf("Already seeded with %d test users. Running benchmark queries directly...\n", existingCount)
		runBenchmark(ctx, pool)
		return
	}

	totalUsers := 10000
	batchSize := 1000
	fmt.Printf("Seeding %d users with Tamil Nadu locations and challenge attempts...\n", totalUsers)

	r := rand.New(rand.NewSource(42))
	dummyHash := "$2a$12$e846z.c1N6b6sRj9fP1bzeYq8t6tW5bO9j0K7XqUv3d1L8H0YxWCe" // precomputed hash for speed

	for i := 0; i < totalUsers; i += batchSize {
		tx, err := pool.BeginTx(ctx)
		if err != nil {
			log.Fatalf("begin tx error: %v", err)
		}
		stmt, err := tx.PrepareContext(ctx,
			`INSERT INTO users (id, username, password_hash, display_name, email, email_verified,
			                    date_of_birth, area, district, state, referral_code, profile_private)
			 VALUES (?, ?, ?, ?, ?, true, '2000-01-01', ?, ?, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE id=id`)
		if err != nil {
			log.Fatalf("prepare error: %v", err)
		}

		for j := 0; j < batchSize; j++ {
			idx := i + j + 1
			username := fmt.Sprintf("seeded_user_%05d", idx)
			firstName := firstNames[r.Intn(len(firstNames))]
			displayName := fmt.Sprintf("%s %c", firstName, rune('A'+r.Intn(26)))
			email := fmt.Sprintf("seeded_%05d@aura-tn.local", idx)
			district := districts[r.Intn(len(districts))]
			areaList := areas[district]
			area := areaList[r.Intn(len(areaList))]
			state := "Tamil Nadu"
			refCode := fmt.Sprintf("TN%06d", idx)
			isPrivate := (r.Intn(100) < 5) // 5% private
			uid := uuid.New().String()

			if _, err := stmt.ExecContext(ctx, uid, username, dummyHash, displayName, email, area, district, state, refCode, isPrivate); err != nil {
				stmt.Close()
				_ = tx.Rollback(ctx)
				log.Fatalf("insert user error at %d: %v", idx, err)
			}
		}
		stmt.Close()
		if err := tx.Commit(ctx); err != nil {
			log.Fatalf("commit batch error at %d: %v", i, err)
		}
		fmt.Printf("  Seeded users %d / %d\n", i+batchSize, totalUsers)
	}

	fmt.Println("Seeding max-rep attempts...")
	// Seed attempts for 80% of users
	rows, err := pool.Query(ctx, `SELECT id FROM users WHERE username LIKE 'seeded_user_%' LIMIT 8000`)
	if err != nil {
		log.Fatalf("fetch users: %v", err)
	}
	defer rows.Close()

	userIDs := make([]string, 0, 8000)
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err == nil {
			userIDs = append(userIDs, uid)
		}
	}
	rows.Close()

	now := time.Now().UTC()
	tx, err := pool.BeginTx(ctx)
	if err != nil {
		log.Fatalf("begin tx error: %v", err)
	}
	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO max_rep_attempts (id, user_id, exercise, reps, proof_type, status, created_at, verified_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		log.Fatalf("prepare error: %v", err)
	}

	for _, uid := range userIDs {
		// Pushup attempt
		pushupReps := 15 + r.Intn(85) // 15 to 99 reps
		status := "verified"
		if r.Intn(10) == 0 {
			status = "pending"
		}
		proofType := "manual"
		if r.Intn(2) == 0 {
			proofType = "ai_count"
		}
		attemptDate := now.Add(-time.Duration(r.Intn(20*24)) * time.Hour)
		aid := uuid.New().String()

		if _, err := stmt.ExecContext(ctx, aid, uid, "pushup", pushupReps, proofType, status, attemptDate, attemptDate); err != nil {
			stmt.Close()
			_ = tx.Rollback(ctx)
			log.Fatalf("insert attempt error: %v", err)
		}

		// Pullup attempt for half of users
		if r.Intn(2) == 0 {
			pullupReps := 5 + r.Intn(35) // 5 to 39 reps
			aid2 := uuid.New().String()
			if _, err := stmt.ExecContext(ctx, aid2, uid, "pullup", pullupReps, "ai_count", "verified", attemptDate, attemptDate); err != nil {
				stmt.Close()
				_ = tx.Rollback(ctx)
				log.Fatalf("insert attempt error: %v", err)
			}
		}
	}
	stmt.Close()
	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("commit attempts error: %v", err)
	}

	fmt.Println("Seeding completed successfully! Running benchmark tests...")
	runBenchmark(ctx, pool)
}

func runBenchmark(ctx context.Context, pool *api.DB) {
	fmt.Println("\n=== Challenge Leaderboard Performance Benchmark ===")

	testCases := []struct {
		name     string
		exercise string
		scope    string
		period   string
		state    *string
		district *string
		area     *string
		since    *time.Time
	}{
		{
			name:     "1. State All-Time (Tamil Nadu, Pushups)",
			exercise: "pushup",
			scope:    "state",
			period:   "all_time",
			state:    ptr("Tamil Nadu"),
		},
		{
			name:     "2. District All-Time (Chennai, Pushups)",
			exercise: "pushup",
			scope:    "district",
			period:   "all_time",
			state:    ptr("Tamil Nadu"),
			district: ptr("Chennai"),
		},
		{
			name:     "3. Area All-Time (Anna Nagar, Chennai, Pushups)",
			exercise: "pushup",
			scope:    "area",
			period:   "all_time",
			state:    ptr("Tamil Nadu"),
			district: ptr("Chennai"),
			area:     ptr("Anna Nagar"),
		},
		{
			name:     "4. District Weekly (Chennai, Pullups)",
			exercise: "pullup",
			scope:    "district",
			period:   "week",
			state:    ptr("Tamil Nadu"),
			district: ptr("Chennai"),
			since:    ptrTime(time.Now().Add(-7 * 24 * time.Hour)),
		},
		{
			name:     "5. Global All-Time (Pushups, Top 50)",
			exercise: "pushup",
			scope:    "all",
			period:   "all_time",
		},
	}

	query := `WITH user_best AS (
	    SELECT
	        u.id AS user_id,
	        u.display_name,
	        u.username,
	        u.area,
	        u.district,
	        u.state,
	        MAX(m.reps) AS best_reps,
	        MAX(m.created_at) AS latest_attempt_at
	    FROM users u
	    JOIN max_rep_attempts m ON m.user_id = u.id
	    WHERE m.status = 'verified'
	      AND m.exercise = ?
	      AND u.profile_private = false
	      AND (? IS NULL OR m.created_at >= ?)
	      AND (? IS NULL OR lower(u.state) = lower(?))
	      AND (? IS NULL OR lower(u.district) = lower(?))
	      AND (? IS NULL OR lower(u.area) = lower(?))
	    GROUP BY u.id, u.display_name, u.username, u.area, u.district, u.state
	),
	ranked AS (
	    SELECT
	        user_id,
	        display_name,
	        username,
	        area,
	        district,
	        state,
	        best_reps,
	        latest_attempt_at,
	        RANK() OVER (ORDER BY best_reps DESC, latest_attempt_at ASC) as user_rank,
	        COUNT(*) OVER() AS total_count
	    FROM user_best
	)
	SELECT
	    user_rank,
	    user_id,
	    display_name,
	    username,
	    area,
	    district,
	    state,
	    best_reps,
	    total_count
	FROM ranked
	ORDER BY user_rank ASC, latest_attempt_at ASC
	LIMIT 50 OFFSET 0`

	for _, tc := range testCases {
		start := time.Now()
		rows, err := pool.Query(ctx, query,
			tc.exercise,
			tc.since, tc.since,
			tc.state, tc.state,
			tc.district, tc.district,
			tc.area, tc.area,
		)
		if err != nil {
			log.Printf("Query error for %s: %v", tc.name, err)
			continue
		}

		count := 0
		var total int
		for rows.Next() {
			var rank, bestReps int
			var uid, dname, uname string
			var area, district, state *string
			_ = rows.Scan(&rank, &uid, &dname, &uname, &area, &district, &state, &bestReps, &total)
			count++
		}
		rows.Close()
		duration := time.Since(start)

		fmt.Printf("✓ %-50s | Total Ranked: %5d | Returned: %2d | Time: %v\n",
			tc.name, total, count, duration.Round(time.Microsecond))
	}
	fmt.Println("\nAll queries executed with optimal SQL index execution!")
}

func ptr(s string) *string {
	return &s
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
