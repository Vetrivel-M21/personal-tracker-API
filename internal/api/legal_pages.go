package api

import "net/http"

func (s *Server) handlePrivacyPolicy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(privacyPolicyHTML))
}

func (s *Server) handleAccountDeletion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(accountDeletionHTML))
}

const privacyPolicyHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Privacy Policy — E-Ranker</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0f1115; color: #e8ecf2; margin: 0; padding: 24px 16px; line-height: 1.65; }
    main { max-width: 760px; margin: 0 auto; background: #171a21; border: 1px solid #262b36; border-radius: 12px; padding: 28px; }
    h1, h2 { color: #ffffff; margin-top: 1.4em; }
    h1 { margin-top: 0; font-size: 1.75rem; }
    h2 { font-size: 1.15rem; }
    h3 { font-size: 1rem; color: #e8ecf2; margin-top: 1.1em; }
    p, li { color: #c5ccd8; }
    a { color: #5ce1e6; }
    code { background: #11141a; padding: 2px 6px; border-radius: 4px; font-size: 0.9em; }
    .meta { font-size: 0.9rem; color: #8c96a8; margin-bottom: 1.5rem; }
  </style>
</head>
<body>
  <main>
    <h1>Privacy Policy | E-Ranker</h1>
    <div class="meta">Last updated: 7 December 2026</div>

    <p>E-Ranker ("we", "us") is a daily habit, workout, and RPG progression app with training plans, habits, daily condition tracking, and a gamified Hunter System. This policy explains what we collect, why, and your choices.</p>

    <h2>1. Who we are</h2>
    <p>E-Ranker is operated by Armss InfoTech.<br />Contact: <a href="mailto:armssinfotect@gmail.com">armssinfotect@gmail.com</a></p>

    <h2>2. Information we collect</h2>

    <h3>Account information</h3>
    <p>When you create an account or sign in we collect:</p>
    <ul>
      <li>Email address and password (password is stored hashed)</li>
      <li>Display name</li>
      <li>Optional Google account identifiers if you use Google sign-in</li>
      <li>Email verification and password-reset codes</li>
      <li>Date of birth (used for age-related safety rules)</li>
    </ul>

    <h3>Profile and location</h3>
    <p>You may provide:</p>
    <ul>
      <li>Country, region, city, and related location labels</li>
      <li>Whether your location is visible on regional leaderboards</li>
      <li>Whether your profile is private</li>
    </ul>
    <p>Location is used for territory/leaderboard ranking (e.g. city or country scope). We do not continuously track your GPS path for runs.</p>

    <h3>Fitness and progress data</h3>
    <p>To run the app we store data you create, including:</p>
    <ul>
      <li>Habits and daily completion logs (including mood, energy, sleep quality, weight, and notes if logged)</li>
      <li>Daily step count, active minutes, estimated distance, and activity goals (when step tracking is enabled)</li>
      <li>Workout routines, sessions, and set logs (exercise, sets, reps, weight, duration, notes)</li>
      <li>Training plans generated or accepted for you</li>
      <li>Daily quests, XP, level, rank, hunter stats, and titles</li>
      <li>Competition attempts (e.g. max push-ups / pull-ups) and verification status</li>
      <li>Calisthenics skill progress</li>
      <li>Focus sessions and todos</li>
      <li>Limited social actions (e.g. kudos) and referral stats</li>
    </ul>

    <h3>Device permissions</h3>
    <ul>
      <li><strong>Camera:</strong> Used only for the on-device AI rep counter (pose detection). Video frames are processed on your device for counting; we do not use the camera for advertising.</li>
      <li><strong>Network:</strong> Required to sync your account and progress with our servers.</li>
    </ul>

    <h3>Technical data</h3>
    <ul>
      <li>Authentication tokens and session data</li>
      <li>Basic server logs (e.g. IP address, device/app version) for security and abuse prevention</li>
      <li>Optional product analytics events (e.g. feature usage) to improve the app</li>
    </ul>

    <h2>3. How we use your information</h2>
    <p>We use your data to:</p>
    <ul>
      <li>Create and secure your account</li>
      <li>Sync progress across devices</li>
      <li>Generate and manage training plans and daily quests</li>
      <li>Run leaderboards and competition features (respecting your privacy settings)</li>
      <li>Provide hunter rank, XP, stats, and titles</li>
      <li>Prevent fraud, abuse, and under-age misuse</li>
      <li>Improve the product</li>
      <li>Respond to support and legal requests</li>
    </ul>

    <h2>4. Sharing</h2>
    <p>We do <strong>not</strong> sell your personal data.</p>
    <p>We may share data only with:</p>
    <ul>
      <li>Infrastructure providers that host our API and database (under contract, only to run the service)</li>
      <li>Google, if you choose Google sign-in</li>
      <li>Authorities when required by law</li>
    </ul>
    <p>Leaderboards and community features may show limited public profile information (e.g. display name, rank, verified scores) according to the privacy settings you choose (<code>profile_private</code>, <code>location_visible</code>).</p>

    <h2>5. What we do not do</h2>
    <ul>
      <li>We do not sell personal data</li>
      <li>We do not use your fitness logs for third-party advertising</li>
      <li>We do not read Apple Health / HealthKit or Google Fit as a core data source (unless you later enable an explicit integration we clearly disclose)</li>
      <li>We do not require access to your contacts or calendar</li>
    </ul>

    <h2>6. Retention and deletion</h2>
    <ul>
      <li>Account and synced data are kept while your account is active</li>
      <li>You can permanently delete your account in the app (or by emailing us or visiting our <a href="/account-deletion">Account Deletion</a> page). We process deletion requests within 30 days</li>
      <li>You can export your data via the in-app export feature where available (<code>/api/me/export</code>)</li>
      <li>Backups and security logs may be retained for a limited period after deletion</li>
    </ul>

    <h2>7. Children&rsquo;s privacy</h2>
    <p>E-Ranker is not directed at children under 13 (or the minimum age in your country). We use date of birth and related checks to apply age-appropriate limits. If you believe a child has created an account, contact us and we will delete it.</p>

    <h2>8. Security</h2>
    <p>We use industry-standard measures including hashed passwords, authenticated API access, and HTTPS. No method of transmission or storage is 100% secure.</p>

    <h2>9. Your rights</h2>
    <p>Depending on where you live, you may have rights to access, correct, export, or delete your data, and to object to or restrict certain processing. Contact us to exercise these rights.</p>

    <h2>10. International transfers</h2>
    <p>Your data may be processed on servers in India. By using E-Ranker you understand that your information may be transferred to and stored in those locations.</p>

    <h2>11. Changes</h2>
    <p>We may update this policy. We will change the &ldquo;Last updated&rdquo; date and, for material changes, provide additional notice in the app or by email when appropriate.</p>

    <h2>12. Contact</h2>
    <p>Questions or requests: <a href="mailto:armssinfotect@gmail.com">armssinfotect@gmail.com</a></p>
  </main>
</body>
</html>
`

const accountDeletionHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Account &amp; Data Deletion — E-Ranker</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0f1115; color: #e8ecf2; margin: 0; padding: 24px 16px; line-height: 1.65; }
    main { max-width: 760px; margin: 0 auto; background: #171a21; border: 1px solid #262b36; border-radius: 12px; padding: 28px; }
    h1, h2 { color: #ffffff; margin-top: 1.4em; }
    h1 { margin-top: 0; font-size: 1.75rem; }
    h2 { font-size: 1.15rem; }
    p, li { color: #c5ccd8; }
    a { color: #5ce1e6; }
    .meta { font-size: 0.9rem; color: #8c96a8; margin-bottom: 1.5rem; }
    .box { background: #11141a; border: 1px solid #2c3340; border-radius: 8px; padding: 16px; margin: 16px 0; }
  </style>
</head>
<body>
  <main>
    <h1>Account &amp; Data Deletion</h1>
    <div class="meta">E-Ranker &bull; Permanent Account Removal</div>

    <p>You can permanently delete your E-Ranker account and all associated personal data at any time.</p>

    <h2>Option 1: Delete Directly in the App (Immediate)</h2>
    <div class="box">
      <ol>
        <li>Open <strong>E-Ranker</strong> and sign in.</li>
        <li>Go to <strong>Me &rarr; Profile &amp; Account</strong>.</li>
        <li>Tap <strong>Delete Account</strong> and confirm your password (or type <code>DELETE</code> for Google Sign-In accounts).</li>
      </ol>
      <p>Your account and all linked records are deleted immediately via <code>DELETE /api/me</code>.</p>
    </div>

    <h2>Option 2: Request Deletion Without the App</h2>
    <p>If you no longer have the app installed, email <a href="mailto:armssinfotect@gmail.com">armssinfotect@gmail.com</a> from your registered email address with the subject <strong>"Delete E-Ranker Account"</strong> and your username. Requests are processed within 30 days.</p>

    <h2>What Data Is Deleted</h2>
    <ul>
      <li>User profile, email address, credentials, and optional location fields.</li>
      <li>All habits, daily progress logs, workout splits, workout sessions, focus sessions, todos, and XP/rank history.</li>
      <li>All active login sessions and refresh tokens.</li>
    </ul>
    <p>Deletion is permanent and cannot be undone. See our <a href="/privacy-policy">Privacy Policy</a> for more details.</p>
  </main>
</body>
</html>
`
