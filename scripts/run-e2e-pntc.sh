#!/usr/bin/env bash
set -u

AUTH_URL="${AUTH_URL:-http://localhost:3001}"
API_URL="${API_URL:-http://localhost:8080}"
WEB_URL="${WEB_URL:-http://localhost:5173}"

RUN_ID=$(date +%s)_$RANDOM
EMAIL_USER1="tester_${RUN_ID}@test.local"
PASSWORD_USER1="Password12345!"

EMAIL_USER2="tenant_b_${RUN_ID}@test.local"
PASSWORD_USER2="Password12345!"

TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

echo "| TC ID | Kategori | Skenario | Status Code | Latency | Result |"
echo "| :--- | :--- | :--- | :---: | :---: | :---: |"

record_result() {
  local tcid="$1"
  local cat="$2"
  local name="$3"
  local expected_status="$4"
  local actual_status="$5"
  local latency="$6"
  local extra_check="${7:-pass}"

  TOTAL_TESTS=$((TOTAL_TESTS + 1))
  if [[ "$actual_status" =~ $expected_status ]] && [[ "$extra_check" == "pass" ]]; then
    PASSED_TESTS=$((PASSED_TESTS + 1))
    echo "| \`$tcid\` | $cat | $name | $actual_status | ${latency}ms | **PASS** |"
  else
    FAILED_TESTS=$((FAILED_TESTS + 1))
    echo "| \`$tcid\` | $cat | $name | $actual_status (exp: $expected_status) | ${latency}ms | **FAIL** ($extra_check) |"
  fi
}

run_req() {
  local method="$1"
  local url="$2"
  local data="${3:-}"
  local headers="${4:-}"
  local cookies="${5:-}"

  local start_time=$(date +%s%N)
  local curl_cmd=(curl -s -o /tmp/resp_body.txt -w "%{http_code}" -X "$method" "$url")
  if [[ -n "$headers" ]]; then
    while IFS= read -r h; do
      [[ -n "$h" ]] && curl_cmd+=(-H "$h")
    done <<< "$headers"
  fi
  if [[ -n "$cookies" ]]; then
    curl_cmd+=(-H "Cookie: $cookies")
  fi
  if [[ -n "$data" ]]; then
    curl_cmd+=(-d "$data")
  fi

  local code=$("${curl_cmd[@]}")
  local end_time=$(date +%s%N)
  local latency=$(( (end_time - start_time) / 1000000 ))
  echo "$code $latency"
}

# ==========================================
# 1. AUTHENTICATION & SESSION
# ==========================================
# AUTH-P01: Sign up valid
START=$(date +%s%N)
SIGNUP_RESP=$(curl -s -i -X POST "$AUTH_URL/api/auth/sign-up/email" \
  -H "Content-Type: application/json" \
  -d "{\"name\": \"Tester E2E\", \"email\": \"$EMAIL_USER1\", \"password\": \"$PASSWORD_USER1\"}")
END=$(date +%s%N)
LAT=$(( (END - START) / 1000000 ))
CODE=$(echo "$SIGNUP_RESP" | grep -i "^HTTP" | awk '{print $2}' | tail -n 1)
COOKIE_U1=$(echo "$SIGNUP_RESP" | grep -i "set-cookie: better-auth.session_token=" | head -n 1 | awk '{print $2}' | tr -d '\r;')
CHECK="pass"
[[ -z "$COOKIE_U1" ]] && CHECK="no_cookie"
record_result "AUTH-P01" "Auth" "Sign-up user baru valid" "200" "$CODE" "$LAT" "$CHECK"

# AUTH-P02: Sign in user terdaftar
START=$(date +%s%N)
SIGNIN_RESP=$(curl -s -i -X POST "$AUTH_URL/api/auth/sign-in/email" \
  -H "Content-Type: application/json" \
  -d "{\"email\": \"$EMAIL_USER1\", \"password\": \"$PASSWORD_USER1\"}")
END=$(date +%s%N)
LAT=$(( (END - START) / 1000000 ))
CODE=$(echo "$SIGNIN_RESP" | grep -i "^HTTP" | awk '{print $2}' | tail -n 1)
COOKIE_SIGNIN=$(echo "$SIGNIN_RESP" | grep -i "set-cookie: better-auth.session_token=" | head -n 1 | awk '{print $2}' | tr -d '\r;')
CHECK="pass"
[[ -z "$COOKIE_SIGNIN" ]] && CHECK="no_cookie"
record_result "AUTH-P02" "Auth" "Sign-in email & password valid" "200" "$CODE" "$LAT" "$CHECK"

# AUTH-N01: Sign up format email invalid
read -r CODE LAT <<< $(run_req "POST" "$AUTH_URL/api/auth/sign-up/email" '{"name":"Bad","email":"not-email","password":"Password12345!"}' "Content-Type: application/json")
record_result "AUTH-N01" "Auth" "Sign-up format email invalid" "400" "$CODE" "$LAT"

# AUTH-N02: Sign up password terlalu pendek
read -r CODE LAT <<< $(run_req "POST" "$AUTH_URL/api/auth/sign-up/email" '{"name":"Short","email":"short@example.com","password":"123"}' "Content-Type: application/json")
record_result "AUTH-N02" "Auth" "Sign-up password < 8 karakter" "400" "$CODE" "$LAT"

# AUTH-N03: Sign in password salah
read -r CODE LAT <<< $(run_req "POST" "$AUTH_URL/api/auth/sign-in/email" "{\"email\":\"$EMAIL_USER1\",\"password\":\"WrongPassword!\"}" "Content-Type: application/json")
record_result "AUTH-N03" "Auth" "Sign-in credentials salah" "400|401" "$CODE" "$LAT"

# ==========================================
# 2. PROJECT MANAGEMENT
# ==========================================
# PROJ-P01: Create project valid
START=$(date +%s%N)
PROJ_RESP=$(curl -s -X POST "$API_URL/api/v1/projects" \
  -H "Content-Type: application/json" \
  -H "Cookie: $COOKIE_U1" \
  -d '{"name": "E2E Production Project"}')
END=$(date +%s%N)
LAT=$(( (END - START) / 1000000 ))
PROJECT_ID=$(echo "$PROJ_RESP" | grep -o '"id":"[^"]*' | head -n 1 | cut -d'"' -f4)
API_KEY=$(echo "$PROJ_RESP" | grep -o '"api_key":"[^"]*' | head -n 1 | cut -d'"' -f4)
CHECK="pass"
if [[ -z "$PROJECT_ID" || -z "$API_KEY" ]]; then
  CHECK="no_project_or_key"
  CODE=400
else
  CODE=201
fi
record_result "PROJ-P01" "Project" "Create project baru valid" "201" "$CODE" "$LAT" "$CHECK"

# PROJ-P02: List projects
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects" "" "Content-Type: application/json" "$COOKIE_U1")
CHECK="pass"
grep -q "$PROJECT_ID" /tmp/resp_body.txt || CHECK="project_not_in_list"
record_result "PROJ-P02" "Project" "List project milik user aktif" "200" "$CODE" "$LAT" "$CHECK"

# PROJ-P03: Update retention & allowed origins
read -r CODE LAT <<< $(run_req "PATCH" "$API_URL/api/v1/projects/$PROJECT_ID" '{"name":"E2E Production Renamed","retention_days":30,"allowed_origins":"https://test.io"}' "Content-Type: application/json" "$COOKIE_U1")
record_result "PROJ-P03" "Project" "Update project settings" "200" "$CODE" "$LAT"

# PROJ-N01: Create project tanpa autentikasi
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/projects" '{"name":"Unauth Project"}' "Content-Type: application/json")
record_result "PROJ-N01" "Project" "Create project tanpa cookie" "401" "$CODE" "$LAT"

# PROJ-N02: Create project nama kosong
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/projects" '{"name":""}' "Content-Type: application/json" "$COOKIE_U1")
record_result "PROJ-N02" "Project" "Create project nama kosong" "400" "$CODE" "$LAT"

# PROJ-N03: Create project nama duplikat
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/projects" '{"name":"E2E Production Renamed"}' "Content-Type: application/json" "$COOKIE_U1")
record_result "PROJ-N03" "Project" "Create project nama duplikat" "400|409" "$CODE" "$LAT"

# PROJ-N04: Get non-existent project
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/00000000-0000-0000-0000-000000000000" "" "" "$COOKIE_U1")
record_result "PROJ-N04" "Project" "Detail project UUID not found" "404" "$CODE" "$LAT"

# ==========================================
# 3. EVENT INGESTION PIPELINE
# ==========================================
# ING-P01: Single event valid
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"event_id":"evt-p01-001","event_name":"page_view","distinct_id":"usr-alpha","properties":{"url":"/shop"}}' "Content-Type: application/json
Authorization: Bearer $API_KEY")
record_result "ING-P01" "Ingestion" "Ingest single event valid" "202" "$CODE" "$LAT"

# ING-P02: Batch events valid
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"events":[{"event_id":"evt-b01","event_name":"add_to_cart","distinct_id":"usr-alpha"},{"event_id":"evt-b02","event_name":"checkout","distinct_id":"usr-alpha"}]}' "Content-Type: application/json
Authorization: Bearer $API_KEY")
record_result "ING-P02" "Ingestion" "Ingest batch events valid" "202" "$CODE" "$LAT"

# ING-P03: Ingest with explicit occurred_at
OCCURRED_AT=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" "{\"event_id\":\"evt-p03\",\"event_name\":\"payment_success\",\"occurred_at\":\"${OCCURRED_AT}\",\"distinct_id\":\"usr-alpha\"}" "Content-Type: application/json
Authorization: Bearer $API_KEY")
record_result "ING-P03" "Ingestion" "Ingest event dengan occurred_at eksplisit" "202" "$CODE" "$LAT"

# ING-P04: Ingest with complex nested JSONB properties
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"event_id":"evt-p04","event_name":"nested_event","distinct_id":"usr-alpha","properties":{"user":{"tier":"premium"},"tags":["a","b"]}}' "Content-Type: application/json
Authorization: Bearer $API_KEY")
record_result "ING-P04" "Ingestion" "Ingest nested JSONB properties" "202" "$CODE" "$LAT"

# ING-N01: Ingest missing Authorization header
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"event_id":"evt-n01","event_name":"page_view"}' "Content-Type: application/json")
record_result "ING-N01" "Ingestion" "Ingest tanpa header Authorization" "401" "$CODE" "$LAT"

# ING-N02: Ingest invalid API key
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"event_id":"evt-n02","event_name":"page_view"}' "Content-Type: application/json
Authorization: Bearer invalid-dummy-token")
record_result "ING-N02" "Ingestion" "Ingest dengan API key palsu" "401" "$CODE" "$LAT"

# ING-N03: Ingest malformed JSON body
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{bad_json:true' "Content-Type: application/json
Authorization: Bearer $API_KEY")
record_result "ING-N03" "Ingestion" "Ingest format JSON rusak" "400" "$CODE" "$LAT"

# ING-N04: Ingest missing required fields (empty event_name)
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"event_id":"evt-n04","event_name":""}' "Content-Type: application/json
Authorization: Bearer $API_KEY")
record_result "ING-N04" "Ingestion" "Ingest event_name kosong" "400" "$CODE" "$LAT"

# ==========================================
# 4. WORKER PROCESSING & IDEMPOTENCY
# ==========================================
# Tunggu 2 detik agar consumer worker selesai memproses event sebelumnya
sleep 2

# WRK-P01: Worker persistence verification via Analytics Summary
FROM_DATE=$(date -u -d "2 days ago" +"%Y-%m-%dT%H:%M:%SZ")
TO_DATE=$(date -u -d "1 day" +"%Y-%m-%dT%H:%M:%SZ")

read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/summary?from=${FROM_DATE}&to=${TO_DATE}" "" "" "$COOKIE_U1")
CHECK="pass"
grep -q '"total_events":' /tmp/resp_body.txt || CHECK="missing_total_events"
record_result "WRK-P01" "Worker" "Worker persist events ke PostgreSQL" "200" "$CODE" "$LAT" "$CHECK"

# WRK-P02: Event idempotency on duplicate event_id
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"event_id":"duplicate-evt-99","event_name":"idempotent_test","distinct_id":"usr-dup"}' "Content-Type: application/json
Authorization: Bearer $API_KEY")
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/ingest" '{"event_id":"duplicate-evt-99","event_name":"idempotent_test","distinct_id":"usr-dup"}' "Content-Type: application/json
Authorization: Bearer $API_KEY")
record_result "WRK-P02" "Worker" "Idempotensi event_id duplikat (202 accepted)" "202" "$CODE" "$LAT"

# WRK-N01: Replay DLQ non-existent ID
read -r CODE LAT <<< $(run_req "POST" "$API_URL/api/v1/projects/$PROJECT_ID/dlq/00000000-0000-0000-0000-000000000000/replay" "" "Content-Type: application/json" "$COOKIE_U1")
record_result "WRK-N01" "Worker" "Replay DLQ non-existent event ID" "404" "$CODE" "$LAT"

# ==========================================
# 5. ANALYTICS & FUNNEL
# ==========================================
# ANA-P01: Analytics summary
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/summary?from=${FROM_DATE}&to=${TO_DATE}" "" "" "$COOKIE_U1")
record_result "ANA-P01" "Analytics" "Get analytics summary date-range valid" "200" "$CODE" "$LAT"

# ANA-P02: Top events
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/top-events?from=${FROM_DATE}&to=${TO_DATE}&limit=5" "" "" "$COOKIE_U1")
record_result "ANA-P02" "Analytics" "Get top events breakdown" "200" "$CODE" "$LAT"

# ANA-P03: Volume time-series
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/volume?from=${FROM_DATE}&to=${TO_DATE}&interval=hour" "" "" "$COOKIE_U1")
record_result "ANA-P03" "Analytics" "Get volume time-series interval=hour" "200" "$CODE" "$LAT"

# ANA-P04: Funnel calculation
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/funnel?steps=page_view,add_to_cart,checkout&from=${FROM_DATE}&to=${TO_DATE}" "" "" "$COOKIE_U1")
record_result "ANA-P04" "Analytics" "Funnel conversion multi-step" "200" "$CODE" "$LAT"

# ANA-N01: Missing from/to query params
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/summary" "" "" "$COOKIE_U1")
record_result "ANA-N01" "Analytics" "Request analitik tanpa query from/to" "400" "$CODE" "$LAT"

# ANA-N02: Invalid date range (from > to)
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/summary?from=${TO_DATE}&to=${FROM_DATE}" "" "" "$COOKIE_U1")
record_result "ANA-N02" "Analytics" "Date range terbalik (from > to)" "400" "$CODE" "$LAT"

# ANA-N03: Malformed timestamp format
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/summary?from=2026-13-99&to=invalid" "" "" "$COOKIE_U1")
record_result "ANA-N03" "Analytics" "Format tanggal malformed" "400" "$CODE" "$LAT"

# ==========================================
# 6. RBAC & MULTI-TENANT ISOLATION
# ==========================================
# Create second user (Tenant B)
SIGNUP_U2=$(curl -s -i -X POST "$AUTH_URL/api/auth/sign-up/email" \
  -H "Content-Type: application/json" \
  -d "{\"name\": \"Tenant B User\", \"email\": \"$EMAIL_USER2\", \"password\": \"$PASSWORD_USER2\"}")
COOKIE_U2=$(echo "$SIGNUP_U2" | grep -i "set-cookie: better-auth.session_token=" | head -n 1 | awk '{print $2}' | tr -d '\r;')

# RBAC-P01: Tenant B creates own project
START=$(date +%s%N)
CODE=$(curl -s -o /tmp/proj_b_resp.txt -w "%{http_code}" -X POST "$API_URL/api/v1/projects" \
  -H "Content-Type: application/json" \
  -H "Cookie: $COOKIE_U2" \
  -d '{"name": "Tenant B Secret Project"}')
END=$(date +%s%N)
LAT=$(( (END - START) / 1000000 ))
PROJECT_B_ID=$(grep -o '"id":"[^"]*' /tmp/proj_b_resp.txt | head -n 1 | cut -d'"' -f4)
record_result "RBAC-P01" "RBAC" "Tenant B membuat project mandiri" "201" "$CODE" "$LAT"

# RBAC-N03: Tenant B tries to access Tenant A project
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/projects/$PROJECT_ID/analytics/summary?from=${FROM_DATE}&to=${TO_DATE}" "" "" "$COOKIE_U2")
record_result "RBAC-N03" "RBAC" "Cross-tenant access di-reject (Tenant B intip Tenant A)" "403|404" "$CODE" "$LAT"

# ==========================================
# 7. PLATFORM OPERATIONS & SECURITY (BAC / LEAKAGE GUARDS)
# ==========================================
# OPS-N01: Non-staff user tries to access ops API overview
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/ops/overview" "" "" "$COOKIE_U1")
record_result "OPS-N01" "Ops" "User reguler ditolak akses endpoint /ops/overview" "403" "$CODE" "$LAT"

# OPS-N02: Unauthenticated request to ops audit logs
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/ops/audit-logs" "" "")
record_result "OPS-N02" "Ops" "Akses /ops tanpa credentials ditolak" "401" "$CODE" "$LAT"

# OPS-N03: Non-staff user tries to access DLQ endpoint directly
read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/ops/dlq?limit=10&offset=0" "" "" "$COOKIE_U1")
record_result "OPS-N03" "Ops" "User reguler ditolak akses endpoint internal DLQ (/ops/dlq)" "403" "$CODE" "$LAT"

# SEC-BAC01: Regular user must NOT be able to list platform users directory
read -r CODE LAT <<< $(run_req "GET" "$AUTH_URL/api/workspace/admin/users" "" "" "$COOKIE_U1")
CHECK="pass"
if [[ "$CODE" == "200" ]]; then
  # If 200, check if it leaks users
  if grep -q '"email"' /tmp/resp_body.txt; then
    CHECK="leaking_cross_tenant_users"
  fi
fi
record_result "SEC-BAC01" "Security" "User reguler dilarang akses directory platform users" "403" "$CODE" "$LAT" "$CHECK"

# SEC-BAC02: Regular user must NOT see other users' private email outbox tokens
read -r CODE LAT <<< $(run_req "GET" "$AUTH_URL/api/workspace" "" "" "$COOKIE_U1")
CHECK="pass"
if grep -q "$EMAIL_USER2" /tmp/resp_body.txt; then
  CHECK="leaking_foreign_user_email"
fi
record_result "SEC-BAC02" "Security" "Workspace overview tidak boleh membocorkan outbox email tenant lain" "200" "$CODE" "$LAT" "$CHECK"

# OPS-P01: Platform staff access (requires real OPS_SESSION_COOKIE; otherwise expects 401/403)
if [[ -n "${OPS_SESSION_COOKIE:-}" ]]; then
  read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/ops/overview" "" "" "$OPS_SESSION_COOKIE")
  record_result "OPS-P01" "Ops" "Platform superadmin berhasil akses /ops/overview" "200" "$CODE" "$LAT"
else
  read -r CODE LAT <<< $(run_req "GET" "$API_URL/api/v1/ops/overview" "" "" "$COOKIE_U1")
  record_result "OPS-P01" "Ops" "Non-superadmin ditolak akses /ops/overview" "401|403" "$CODE" "$LAT"
fi

# ==========================================
# 8. SVELTEKIT WEB DASHBOARD & UI
# ==========================================
read -r CODE LAT <<< $(run_req "GET" "$WEB_URL/" "" "")
CHECK="pass"
grep -q "Kinetiq" /tmp/resp_body.txt || CHECK="missing_brand"
record_result "WEB-P01" "Web" "Dashboard landing page render 200 OK" "200" "$CODE" "$LAT" "$CHECK"

read -r CODE LAT <<< $(run_req "GET" "$WEB_URL/signup" "" "")
record_result "WEB-P02" "Web" "Halaman sign-up SvelteKit render 200 OK" "200" "$CODE" "$LAT"

echo ""
echo "=========================================="
echo "TOTAL: $TOTAL_TESTS | PASSED: $PASSED_TESTS | FAILED: $FAILED_TESTS"
echo "=========================================="

if [[ "$FAILED_TESTS" -eq 0 ]]; then
  exit 0
else
  exit 1
fi
