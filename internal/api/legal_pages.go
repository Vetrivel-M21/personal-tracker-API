package api

import "net/http"

func (s *Server) handleLandingPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(landingPageHTML))
}

func (s *Server) handlePrivacyPolicy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(privacyPolicyHTML))
}

func (s *Server) handleTermsOfService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(termsOfServiceHTML))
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

    <h2>5. Camera &amp; optional location (Arena)</h2>
    <ul>
      <li><strong>Camera (on-device only):</strong> If you use the AI Max-Rep Counter, camera frames are processed strictly in memory on your device to count push-up/pull-up reps and are never recorded, stored, or uploaded. Only numeric rep telemetry (and any optional external <code>https://</code> video link you explicitly paste) is submitted.</li>
      <li><strong>Optional location:</strong> You may enter a country, region, and city for regional leaderboards (no GPS permission is requested). You can hide your location at any time via <code>location_visible</code>.</li>
    </ul>

    <h2>6. What we do not do</h2>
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

const landingPageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>E-Ranker — Daily Habit, Workout &amp; RPG Progression System</title>
  <meta name="description" content="E-Ranker turns your daily habits, workouts, steps, and focus sessions into a real-life RPG progression system from E-Rank to Monarch." />
  <style>
    :root {
      --bg: #080A0F;
      --surface: #11151E;
      --surface-2: #181E2A;
      --border: rgba(255, 255, 255, 0.10);
      --cyan: #22D3EE;
      --violet: #A855F7;
      --gold: #F59E0B;
      --text: #F8FAFC;
      --muted: #94A3B8;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      background: radial-gradient(circle at 80% 10%, rgba(34, 211, 238, 0.12), transparent 40%),
                  radial-gradient(circle at 15% 20%, rgba(168, 85, 247, 0.10), transparent 35%),
                  var(--bg);
      color: var(--text);
      line-height: 1.6;
    }
    a { color: var(--cyan); text-decoration: none; }
    a:hover { text-decoration: underline; }
    .container { max-width: 980px; margin: 0 auto; padding: 24px 20px 56px; }
    header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      padding: 8px 0 32px;
      border-bottom: 1px solid var(--border);
    }
    .brand {
      display: flex;
      align-items: center;
      gap: 10px;
      font-weight: 800;
      font-size: 1.15rem;
      letter-spacing: 0.06em;
    }
    .badge {
      display: inline-block;
      padding: 4px 10px;
      border-radius: 999px;
      font-size: 0.75rem;
      font-weight: 700;
      letter-spacing: 0.06em;
      color: var(--cyan);
      background: rgba(34, 211, 238, 0.12);
      border: 1px solid rgba(34, 211, 238, 0.35);
    }
    nav { display: flex; gap: 18px; font-size: 0.92rem; }
    nav a { color: var(--muted); }
    nav a:hover { color: var(--text); }
    .hero {
      padding: 52px 0 40px;
      display: grid;
      grid-template-columns: 1.2fr 0.8fr;
      gap: 28px;
      align-items: center;
    }
    @media (max-width: 780px) {
      .hero { grid-template-columns: 1fr; padding: 32px 0 28px; }
      header { flex-wrap: wrap; }
    }
    h1 {
      font-size: clamp(2rem, 4vw, 3rem);
      line-height: 1.12;
      margin: 14px 0 16px;
      letter-spacing: -0.02em;
    }
    .lead { color: var(--muted); font-size: 1.08rem; margin: 0 0 26px; }
    .cta-row { display: flex; flex-wrap: wrap; gap: 12px; align-items: center; }
    .btn-primary {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      background: var(--cyan);
      color: #080A0F;
      font-weight: 800;
      padding: 13px 22px;
      border-radius: 10px;
      text-decoration: none;
    }
    .btn-primary:hover { opacity: 0.92; text-decoration: none; }
    .btn-secondary {
      display: inline-flex;
      align-items: center;
      padding: 12px 18px;
      border-radius: 10px;
      border: 1px solid var(--border);
      background: var(--surface);
      color: var(--text);
      font-weight: 600;
    }
    .status-card {
      background: var(--surface);
      border: 1px solid rgba(34, 211, 238, 0.35);
      border-radius: 16px;
      padding: 22px;
    }
    .status-row {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 14px;
    }
    .rank-pill {
      padding: 4px 10px;
      border-radius: 8px;
      font-weight: 800;
      font-size: 0.8rem;
      color: var(--violet);
      background: rgba(168, 85, 247, 0.16);
      border: 1px solid rgba(168, 85, 247, 0.4);
    }
    .xp-track {
      height: 10px;
      border-radius: 999px;
      background: var(--surface-2);
      overflow: hidden;
      margin: 10px 0 18px;
    }
    .xp-fill {
      width: 78%;
      height: 100%;
      background: linear-gradient(90deg, var(--cyan), var(--violet));
    }
    .stats-mini {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 10px;
    }
    .mini-box {
      background: var(--surface-2);
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: 10px;
      text-align: center;
    }
    .mini-box strong { display: block; font-size: 1.05rem; color: var(--gold); }
    .mini-box span { font-size: 0.75rem; color: var(--muted); }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
      gap: 16px;
      margin-top: 24px;
    }
    .card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 14px;
      padding: 20px;
    }
    .card h3 { margin: 0 0 8px; font-size: 1.05rem; color: var(--text); }
    .card p { margin: 0; font-size: 0.92rem; color: var(--muted); }
    footer {
      margin-top: 48px;
      padding-top: 24px;
      border-top: 1px solid var(--border);
      display: flex;
      flex-wrap: wrap;
      justify-content: space-between;
      gap: 14px;
      font-size: 0.88rem;
      color: var(--muted);
    }
    .footer-links { display: flex; flex-wrap: wrap; gap: 18px; }
  </style>
</head>
<body>
  <div class="container">
    <header>
      <div class="brand">
        <span class="badge">E-RANKER</span>
        <span>SYSTEM INTERFACE</span>
      </div>
      <nav>
        <a href="#features">Features</a>
        <a href="/privacy-policy">Privacy Policy</a>
        <a href="/terms-of-service">Terms of Service</a>
        <a href="/account-deletion">Delete Account</a>
      </nav>
    </header>

    <section class="hero">
      <div>
        <span class="badge">HABITS &bull; WORKOUTS &bull; RANK PROGRESSION</span>
        <h1>Level up your real-life discipline.</h1>
        <p class="lead">
          E-Ranker turns daily habits, structured workout splits, step tracking, and focus sessions into an RPG progression system &mdash; helping you climb from <strong>E-Rank</strong> to <strong>Monarch</strong>.
        </p>
        <div class="cta-row">
          <a class="btn-primary" href="https://play.google.com/store/apps/details?id=com.aura.tracker.personal_tracker_mobile" target="_blank" rel="noopener">
            Get it on Google Play
          </a>
          <a class="btn-secondary" href="/privacy-policy">Privacy &amp; Data Safety</a>
        </div>
      </div>

      <div class="status-card">
        <div class="status-row">
          <span style="font-size:0.8rem;color:var(--cyan);font-weight:700;letter-spacing:0.08em;">SYSTEM STATUS</span>
          <span class="rank-pill">RANK S &bull; LV. 42</span>
        </div>
        <div style="font-size:0.9rem;color:var(--muted);">Ascension EXP Progress</div>
        <div class="xp-track"><div class="xp-fill"></div></div>
        <div class="stats-mini">
          <div class="mini-box"><strong>21d</strong><span>Streak</span></div>
          <div class="mini-box"><strong>8,420</strong><span>Daily Steps</span></div>
          <div class="mini-box"><strong>+140</strong><span>Today XP</span></div>
        </div>
      </div>
    </section>

    <section id="features">
      <div class="grid">
        <div class="card">
          <h3>Hunter Progression &amp; Quests</h3>
          <p>Earn XP across STR, END, AGI, and VIT attributes. Unlock ranks from E-Rank through National and Monarch.</p>
        </div>
        <div class="card">
          <h3>Fast Daily Habits &amp; Streaks</h3>
          <p>Log Yes/No, numeric targets, and timed habits in one tap with streak protection shields and weekly consistency tracking.</p>
        </div>
        <div class="card">
          <h3>Workouts, Splits &amp; Steps</h3>
          <p>Follow personalized training splits, log sets and personal records, and sync daily steps and active minutes automatically.</p>
        </div>
        <div class="card">
          <h3>Daily Condition &amp; Focus</h3>
          <p>Track mood, energy, sleep quality, and focus timer sessions with visual monthly history and smart reminders.</p>
        </div>
      </div>
    </section>

    <footer>
      <div>&copy; 2026 Armss InfoTech &bull; E-Ranker (<a href="mailto:armssinfotect@gmail.com">armssinfotect@gmail.com</a>)</div>
      <div class="footer-links">
        <a href="/privacy-policy">Privacy Policy</a>
        <a href="/terms-of-service">Terms of Service</a>
        <a href="/account-deletion">Account Deletion</a>
      </div>
    </footer>
  </div>
</body>
</html>
`

const termsOfServiceHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Terms of Service — E-Ranker</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0f1115; color: #e8ecf2; margin: 0; padding: 24px 16px; line-height: 1.65; }
    main { max-width: 760px; margin: 0 auto; background: #171a21; border: 1px solid #262b36; border-radius: 12px; padding: 28px; }
    h1, h2 { color: #ffffff; margin-top: 1.4em; }
    h1 { margin-top: 0; font-size: 1.75rem; }
    h2 { font-size: 1.15rem; }
    p, li { color: #c5ccd8; }
    a { color: #5ce1e6; }
    .meta { font-size: 0.9rem; color: #8c96a8; margin-bottom: 1.5rem; }
  </style>
</head>
<body>
  <main>
    <h1>Terms of Service | E-Ranker</h1>
    <div class="meta">Last updated: 23 December 2026</div>

    <p>By accessing or using E-Ranker ("the Service"), operated by Armss InfoTech, you agree to be bound by these Terms of Service and our <a href="/privacy-policy">Privacy Policy</a>.</p>

    <h2>1. Eligibility</h2>
    <p>You must be at least 13 years old (or the minimum legal age in your country) to create an account and use E-Ranker.</p>

    <h2>2. Accounts &amp; Security</h2>
    <ul>
      <li>You are responsible for maintaining the confidentiality of your account credentials and Google Sign-In session.</li>
      <li>You agree not to abuse, automate, reverse-engineer, or disrupt the Service or its APIs.</li>
    </ul>

    <h2>3. Health &amp; Fitness Disclaimer</h2>
    <p>E-Ranker provides habit tracking, workout logging, and general fitness planning tools for informational and motivational purposes only. It is not medical advice. Always consult a qualified healthcare or fitness professional before beginning any exercise program, especially if you have pre-existing injuries or medical conditions.</p>

    <h2>4. User Data &amp; Account Deletion</h2>
    <p>You retain ownership of the habits, workouts, and journal entries you log. You may export or permanently delete your account and all associated data anytime in the app or via our <a href="/account-deletion">Account Deletion page</a>.</p>

    <h2>5. Changes &amp; Contact</h2>
    <p>We may update these Terms from time to time. Continued use of the Service constitutes acceptance of the updated Terms. Questions? Contact <a href="mailto:armssinfotect@gmail.com">armssinfotect@gmail.com</a>.</p>
  </main>
</body>
</html>
`
