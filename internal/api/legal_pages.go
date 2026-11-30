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
  <title>Privacy Policy — Aura Fitness Challenge</title>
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
    <h1>Privacy Policy</h1>
    <div class="meta">Aura Fitness Challenge &bull; Last updated: November 30, 2026</div>

    <p>Aura Fitness Challenge ("Aura", "we", "our") respects your privacy. This Privacy Policy explains what information the app collects, how it is used, and how you can delete your data.</p>

    <h2>1. Information We Collect</h2>
    <ul>
      <li><strong>Account Information:</strong> Username, email address, display name, and hashed password (or Google Sign-In identifier) used to authenticate your account.</li>
      <li><strong>Fitness, Habit &amp; Focus Logs:</strong> Habits, workout splits, exercise sets, daily progress, focus sessions, and earned XP/ranks that you choose to record.</li>
      <li><strong>Optional Location:</strong> Country, region, and city if you choose to set them for regional leaderboards. You can hide your location from leaderboards at any time in your profile settings.</li>
    </ul>

    <h2>2. Camera &amp; On-Device Pose Detection</h2>
    <p>When you use camera-based workout tracking, pose estimation is processed <strong>locally on your device</strong> using Google ML Kit. Camera frames and video are never recorded, stored, or transmitted to our servers.</p>

    <h2>3. How We Use Your Data</h2>
    <ul>
      <li>Provide and sync your habits, workouts, streaks, and XP across sessions.</li>
      <li>Display optional leaderboard rankings if you enable location visibility.</li>
      <li>Send essential account emails (such as email verification and password reset).</li>
    </ul>
    <p>We do <strong>not</strong> sell your personal data or share it with third-party advertisers.</p>

    <h2>4. Data Retention &amp; Deletion</h2>
    <p>Your data is retained only while your account is active. You can permanently delete your account and all associated data at any time from inside the app (<strong>Profile &rarr; Delete Account</strong>) or by following the instructions on our <a href="/account-deletion">Account Deletion</a> page.</p>

    <h2>5. Contact</h2>
    <p>If you have questions about this policy or your data, contact support via the developer email listed on the Google Play Store listing.</p>
  </main>
</body>
</html>
`

const accountDeletionHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Account &amp; Data Deletion — Aura Fitness Challenge</title>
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
    <div class="meta">Aura Fitness Challenge &bull; Permanent Account Removal</div>

    <p>You can permanently delete your Aura Fitness Challenge account and all associated personal data at any time.</p>

    <h2>Option 1: Delete Directly in the App (Immediate)</h2>
    <div class="box">
      <ol>
        <li>Open <strong>Aura Fitness Challenge</strong> and sign in.</li>
        <li>Go to the <strong>Profile / Settings</strong> tab.</li>
        <li>Tap <strong>Delete Account</strong> and confirm your password (or type <code>DELETE</code> for Google Sign-In accounts).</li>
      </ol>
      <p>Your account and all linked records are deleted immediately via <code>DELETE /api/me</code>.</p>
    </div>

    <h2>Option 2: Request Deletion Without the App</h2>
    <p>If you no longer have the app installed, email our support address listed on the Google Play Store store page from your registered email address with the subject <strong>"Delete Aura Account"</strong> and your username. Requests are processed within 7 days.</p>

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
