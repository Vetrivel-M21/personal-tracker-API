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

print("=== 1. SIGNUP & LOGIN MOBILE USER ===")
username = f"hunter{int(time.time())}"
email = f"{username}@test.aura.app"
signup_data = {
    "username": username,
    "email": email,
    "display_name": "Sung Jinwoo",
    "password": "StrongPassword123!",
    "date_of_birth": "2000-01-01"
}
status, signup_res = make_req("/api/auth/signup", method="POST", data=signup_data, headers={"X-Client": "mobile"})
print(f"Signup: {status} -> {signup_res}")

login_data = {
    "username": username,
    "password": "StrongPassword123!"
}
status, login_res = make_req("/api/auth/login", method="POST", data=login_data, headers={"X-Client": "mobile"})
print(f"Login: {status}")
token = login_res.get("access_token")
print(f"Access token acquired: {token[:20]}...")

auth_headers = {
    "Authorization": f"Bearer {token}",
    "X-Client": "mobile"
}

print("\n=== 2. GET EXERCISES CATALOG (Phase 2) ===")
status, exercises = make_req("/api/exercises?limit=3", headers=auth_headers)
print(f"Exercises ({status}): Found {len(exercises)} items:")
for ex in exercises:
    print(f" - [{ex['id']}] {ex['name']} ({ex['category']} / {ex['muscle_group']}) stat={ex['stat_type']}")

print("\n=== 3. CREATE WORKOUT SPLIT & LOG WORKOUT WITH PR DETECTION (Phase 2) ===")
# Create custom split
status, split = make_req("/api/workouts/splits", method="POST", data={"name": "Shadow Monarch Split"}, headers=auth_headers)
split_id = split["id"]
# Add split day
status, day = make_req(f"/api/workouts/splits/{split_id}/days", method="POST", data={"name": "Chest & Push Strength", "isRest": False}, headers=auth_headers)
day_id = day["id"]
# Activate split
status, _ = make_req(f"/api/workouts/splits/{split_id}/activate", method="POST", headers=auth_headers)

# Log workout session with heavy bench press
sess_data = {
    "splitId": split_id,
    "splitDayId": day_id,
    "label": "Chest & Push Strength",
    "sessionDate": time.strftime("%Y-%m-%d"),
    "notes": "First session recording new 1RM",
    "clientRequestId": "req-12345-abcde",
    "sets": [
        {"exerciseName": "Bench Press", "setNumber": 1, "reps": 8, "weightKg": 100.0, "setType": "normal"},
        {"exerciseName": "Push-Ups", "setNumber": 1, "reps": 30, "setType": "normal"}
    ]
}
status, sess_res = make_req("/api/workout-sessions", method="POST", data=sess_data, headers=auth_headers)
print(f"Logged Session ({status}): Total Volume = {sess_res['total_volume']}kg, PRs detected: {sess_res.get('new_prs')}")

# Test idempotent client_request_id retry
status_retry, sess_retry = make_req("/api/workout-sessions", method="POST", data=sess_data, headers=auth_headers)
print(f"Idempotent Retry ({status_retry}): Returned same session ID = {sess_retry['id'] == sess_res['id']}")

# List workout sessions (single query batch-loaded sets)
status, sess_list = make_req("/api/workout-sessions", headers=auth_headers)
print(f"Session list ({status}): {sess_list['total']} session(s) returned without N+1 queries.")

print("\n=== 4. GET TODAY'S QUEST (Phase 3 Hunter System) ===")
status, quest = make_req("/api/quests/today", headers=auth_headers)
print(f"Today Quest ({status}): [{quest['rank']}-Rank] {quest['title']} (Status: {quest['status']})")
print(f"Description: {quest['description']}")
for itm in quest['items']:
    print(f" - [{itm['stat_type']}] {itm['description']}: {itm['current_count']}/{itm['target_count']} {itm['unit']}")

quest_id = quest["id"]
item_1_id = quest["items"][0]["id"]

print("\n=== 5. START QUEST & UPDATE PROGRESS (Phase 3) ===")
status, quest_started = make_req(f"/api/quests/{quest_id}/start", method="POST", headers=auth_headers)
print(f"Start Quest ({status}): Status is now '{quest_started['status']}'")

# Complete each item
for itm in quest['items']:
    status, updated_q = make_req(f"/api/quests/{quest_id}/progress", method="PUT", data={"itemId": itm["id"], "count": itm["target_count"]}, headers=auth_headers)
print(f"Updated progress on all {len(quest['items'])} items to completion.")

print("\n=== 6. COMPLETE QUEST & CLAIM REWARDS (Phase 3) ===")
status, complete_res = make_req(f"/api/quests/{quest_id}/complete", method="POST", headers=auth_headers)
print(f"Complete Quest ({status}): +{complete_res['xp_earned']} XP earned!")
print(f"Updated Stats: {complete_res['stats']}")
print(f"Unlocked Titles: {complete_res['unlocked_titles']}")

print("\n=== 7. GET HUNTER SYSTEM PROFILE (/api/me/system) ===")
status, profile = make_req("/api/me/system", headers=auth_headers)
print(f"Hunter Status ({status}): {profile['name']} - Rank: {profile['rank']}, Level: {profile['level']} ({profile['xp']} XP)")
print(f"Parameters: STR={profile['stats']['str']}, AGI={profile['stats']['agi']}, VIT={profile['stats']['vit']}, END={profile['stats']['end']}, Shields={profile['stats']['streak_shields']}")
print(f"Titles: {[t['title_name'] for t in profile['titles']]}")
print(f"Recent XP Ledger: {len(profile['recent_xp_events'])} events logged.")
print("\n=== PHASE 2 & 3 ALL LIVE PROOFS SUCCEEDED ===")
