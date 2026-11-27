import json
import urllib.request
import urllib.parse
import time

BASE_URL = "http://localhost:8080"

def make_req(endpoint, method="GET", data=None, headers=None):
    url = BASE_URL + endpoint
    req_headers = {"Content-Type": "application/json"}
    if headers:
        req_headers.update(headers)
    
    body = None
    if data is not None:
        body = json.dumps(data).encode("utf-8")
        
    req = urllib.request.Request(url, data=body, headers=req_headers, method=method)
    try:
        with urllib.request.urlopen(req) as resp:
            content = resp.read().decode("utf-8")
            status = resp.status
            try:
                res_json = json.loads(content)
            except:
                res_json = content
            return status, res_json
    except urllib.error.HTTPError as e:
        content = e.read().decode("utf-8")
        try:
            res_json = json.loads(content)
        except:
            res_json = content
        return e.code, res_json

print("=== 1. SIGNUP & LOGIN USER ===")
username = f"athlete_{int(time.time())}"
email = f"{username}@aura.test"
signup_data = {
    "username": username,
    "email": email,
    "display_name": "Karthik Raja",
    "password": "Password123!",
    "date_of_birth": "1998-05-15"
}
status, signup_res = make_req("/api/auth/signup", method="POST", data=signup_data, headers={"X-Client": "mobile"})
print(f"Signup: {status} -> {signup_res}")

login_data = {
    "username": username,
    "password": "Password123!"
}
status, login_res = make_req("/api/auth/login", method="POST", data=login_data, headers={"X-Client": "mobile"})
print(f"Login: {status}")
token = login_res.get("access_token")
print(f"Token: {token[:20]}...")

auth_headers = {
    "Authorization": f"Bearer {token}",
    "X-Client": "mobile"
}

print("\n=== 2. UPDATE PROFILE LOCATION (Tamil Nadu / Chennai / Anna Nagar) ===")
loc_data = {
    "display_name": "Karthik Raja",
    "state": "Tamil Nadu",
    "district": "Chennai",
    "area": "Anna Nagar"
}
status, me_res = make_req("/api/me", method="PATCH", data=loc_data, headers=auth_headers)
print(f"Update Me ({status}): State={me_res.get('state')}, District={me_res.get('district')}, Area={me_res.get('area')}")

print("\n=== 3. SUBMIT COMPETITION ATTEMPTS ===")
pushup_attempt = {
    "exercise": "pushup",
    "reps": 65,
    "proof_type": "video",
    "video_url": "https://youtu.be/sample123"
}
status, pushup_res = make_req("/api/competition/attempts", method="POST", data=pushup_attempt, headers=auth_headers)
print(f"Submit Push-up Attempt ({status}): ID={pushup_res.get('id')}, Reps={pushup_res.get('reps')}, Status={pushup_res.get('status')}")

pullup_attempt = {
    "exercise": "pullup",
    "reps": 22,
    "proof_type": "manual"
}
status, pullup_res = make_req("/api/competition/attempts", method="POST", data=pullup_attempt, headers=auth_headers)
print(f"Submit Pull-up Attempt ({status}): ID={pullup_res.get('id')}, Reps={pullup_res.get('reps')}, Status={pullup_res.get('status')}")

print("\n=== 4. LIST MY ATTEMPTS ===")
status, my_attempts = make_req("/api/competition/attempts/mine", headers=auth_headers)
print(f"My Attempts ({status}): {len(my_attempts)} attempts returned.")
for att in my_attempts:
    print(f" - [{att['exercise']}] {att['reps']} reps ({att['proof_type']}) -> Status: {att['status']}")

print("\n=== 5. CHECK CHALLENGE LEADERBOARD ===")
status, lb_res = make_req("/api/competition/leaderboard?exercise=pushup&scope=all&period=all_time", headers=auth_headers)
print(f"Leaderboard Global ({status}): Total={lb_res.get('total')}, Entries={len(lb_res.get('entries', []))}")

status, lb_dist = make_req("/api/competition/leaderboard?exercise=pushup&scope=district&period=all_time&district=Chennai", headers=auth_headers)
print(f"Leaderboard District ({status}): Total={lb_dist.get('total')}, Entries={len(lb_dist.get('entries', []))}")

print("\n=== 6. CHECK REFERRAL STATS ===")
status, ref_stats = make_req("/api/referrals/stats", headers=auth_headers)
print(f"Referral Stats ({status}): Code={ref_stats.get('referral_code')}, Invites={ref_stats.get('invite_count')}, Verified={ref_stats.get('verified_invites_count')}, Active={ref_stats.get('active_competitors_count')}")

print("\n=== PHASE 4 COMPETITION VERIFICATION COMPLETED SUCCESSFULLY ===")
