#!/usr/bin/env bash
set -euo pipefail

BASE_URL=${BASE_URL:-http://localhost:8888}
USER_PREFIX=${USER_PREFIX:-tester}
TS=$(date +%s)
USERNAME="${USER_PREFIX}_${TS}"
EMAIL="${USERNAME}@example.com"
PASSWORD="Passw0rd!"
AUTH_TOKEN=${AUTH_TOKEN:-}
USER_ID_OVERRIDE=${USER_ID_OVERRIDE:-}

pass=0; fail=0; total=0

has_jq=false
if command -v jq >/dev/null 2>&1; then has_jq=true; fi

extract_json() {
  local json="$1"; local key="$2"
  if [ "$has_jq" = true ]; then
    echo "$json" | jq -r ".${key}"
  else
    echo "$json" | sed -n "s/.*\"$key\"[ ]*:[ ]*\"\{0,1\}\([^,}]*\)\"\{0,1\}.*/\1/p" | head -n1 | tr -d '"'
  fi
}

assert_status() {
  local name="$1"; local code="$2"; local expected="$3"
  total=$((total+1))
  if [ "$code" = "$expected" ]; then
    pass=$((pass+1)); echo "[OK] $name ($code)"
  else
    fail=$((fail+1)); echo "[ERR] $name ($code != $expected)"; return 1
  fi
}

resp=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/user/register" -H "Content-Type: application/json" -d '{"username":"'$USERNAME'","email":"'$EMAIL'","password":"'$PASSWORD'","first_name":"Test","last_name":"User"}')
body=$(echo "$resp" | sed '$d'); code=$(echo "$resp" | tail -n1)
assert_status "Register" "$code" "200"
USER_ID=$(extract_json "$body" 'id')
if ! echo "${USER_ID:-}" | grep -Eq '^[0-9]+$'; then USER_ID=-1; fi
echo "USER_ID=$USER_ID"

if [ -n "$USER_ID_OVERRIDE" ]; then
  USER_ID="$USER_ID_OVERRIDE"
  echo "Override USER_ID=$USER_ID"
fi

resp=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/user/login" -H "Content-Type: application/json" -d '{"email":"'$EMAIL'","password":"'$PASSWORD'"}')
body=$(echo "$resp" | sed '$d'); code=$(echo "$resp" | tail -n1)
assert_status "Login" "$code" "200"
TOKEN=$(extract_json "$body" 'access_token')
echo "TOKEN=${TOKEN:-}"

if [ -n "$AUTH_TOKEN" ]; then
  TOKEN="$AUTH_TOKEN"
  echo "Override TOKEN set"
fi

POST_ID=""
if [ "$USER_ID" -gt 0 ] && [ -n "${TOKEN:-}" ]; then
  resp=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/posts" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"user_id":'$USER_ID',"title":"Hello World","content":"Content","excerpt":"Ex","slug":"hello-'$TS'","status":"POST_STATUS_PUBLISHED","comment_status":"open"}')
  body=$(echo "$resp" | sed '$d'); code=$(echo "$resp" | tail -n1)
  assert_status "CreatePost" "$code" "200" || true
  POST_ID=$(extract_json "$body" 'post.id')
fi
echo "POST_ID=${POST_ID:-}"

if [ -n "${POST_ID:-}" ] && [ -n "${TOKEN:-}" ]; then
  resp=$(curl -s -w "\n%{http_code}" -X PUT "$BASE_URL/posts/$POST_ID" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"id":'$POST_ID',"user_id":'$USER_ID',"title":"Hello Updated","content":"Updated","excerpt":"Upd","status":"POST_STATUS_PUBLISHED","comment_status":"open"}')
  code=$(echo "$resp" | tail -n1)
  assert_status "UpdatePost" "$code" "200" || true
fi

resp=$(curl -s -w "\n%{http_code}" "$BASE_URL/posts?page=1&limit=10&status=POST_STATUS_PUBLISHED")
code=$(echo "$resp" | tail -n1)
assert_status "ListPosts" "$code" "200"

# Skip GetPost: API handler未实现

if [ -n "${POST_ID:-}" ] && [ -n "${TOKEN:-}" ]; then
  resp=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/comments" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"user_id":'$USER_ID',"post_id":'$POST_ID',"content":"Nice post","parent_id":0}')
  body=$(echo "$resp" | sed '$d'); code=$(echo "$resp" | tail -n1)
  assert_status "CreateComment" "$code" "200" || true
  COMMENT_ID=$(extract_json "$body" 'comment.id')
  echo "COMMENT_ID=${COMMENT_ID:-}"
fi

if [ -n "${POST_ID:-}" ]; then
  resp=$(curl -s -w "\n%{http_code}" "$BASE_URL/comments?post_id=$POST_ID&page=1&limit=10&status=COMMENT_STATUS_PENDING")
  code=$(echo "$resp" | tail -n1)
  assert_status "ListComments" "$code" "200"
fi

# Skip DeleteComment: API handler未实现

if [ "$USER_ID" -gt 0 ]; then
  resp=$(curl -s -w "\n%{http_code}" "$BASE_URL/users/$USER_ID/posts?page=1&limit=10&status=POST_STATUS_PUBLISHED")
  code=$(echo "$resp" | tail -n1)
  assert_status "ListUserPosts" "$code" "200"
fi

if [ "$USER_ID" -gt 0 ]; then
  resp=$(curl -s -w "\n%{http_code}" "$BASE_URL/user/profile/$USER_ID")
  code=$(echo "$resp" | tail -n1)
  assert_status "GetProfile" "$code" "200"
fi

echo "RESULT: total=$total pass=$pass fail=$fail"
test "$fail" -eq 0
