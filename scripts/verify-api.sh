#!/usr/bin/env bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"

json_field() {
	python3 -c 'import json, sys; data = json.load(sys.stdin); print(data[sys.argv[1]])' "$1"
}

assert_status() {
	local actual="$1"
	local expected="$2"
	local label="$3"
	if [[ "$actual" != "$expected" ]]; then
		echo "FAIL [$label]: expected HTTP $expected, got $actual" >&2
		exit 1
	fi
	echo "PASS [$label]: HTTP $actual"
}

echo "Verifying Trello Clone API at $API_URL"

health_code=$(curl -sS -o /dev/null -w '%{http_code}' "$API_URL/health")
assert_status "$health_code" "200" "GET /health"

docs_code=$(curl -sS -o /dev/null -w '%{http_code}' "$API_URL/docs")
assert_status "$docs_code" "200" "GET /docs"

spec_code=$(curl -sS -o /dev/null -w '%{http_code}' "$API_URL/openapi.json")
assert_status "$spec_code" "200" "GET /openapi.json"

board_resp=$(curl -sS -w '\n%{http_code}' -X POST "$API_URL/boards" \
	-H 'Content-Type: application/json' \
	-d '{"title":"CRUD Verification Board","description":"Created by verify-api.sh"}')
board_body=$(printf '%s\n' "$board_resp" | sed '$d')
board_code=$(printf '%s\n' "$board_resp" | tail -n1)
assert_status "$board_code" "201" "POST /boards"
board_id=$(printf '%s' "$board_body" | json_field id)

list_boards_code=$(curl -sS -o /dev/null -w '%{http_code}' "$API_URL/boards?q=CRUD")
assert_status "$list_boards_code" "200" "GET /boards?q=CRUD"

todo_resp=$(curl -sS -w '\n%{http_code}' -X POST "$API_URL/boards/$board_id/columns" \
	-H 'Content-Type: application/json' \
	-d '{"title":"To Do"}')
todo_body=$(printf '%s\n' "$todo_resp" | sed '$d')
todo_code=$(printf '%s\n' "$todo_resp" | tail -n1)
assert_status "$todo_code" "201" "POST /boards/{boardId}/columns (To Do)"
todo_id=$(printf '%s' "$todo_body" | json_field id)

dup_code=$(curl -sS -o /dev/null -w '%{http_code}' -X POST "$API_URL/boards/$board_id/columns" \
	-H 'Content-Type: application/json' \
	-d '{"title":"to do"}')
assert_status "$dup_code" "409" "POST /boards/{boardId}/columns duplicate title"

doing_resp=$(curl -sS -w '\n%{http_code}' -X POST "$API_URL/boards/$board_id/columns" \
	-H 'Content-Type: application/json' \
	-d '{"title":"In Progress"}')
doing_body=$(printf '%s\n' "$doing_resp" | sed '$d')
doing_code=$(printf '%s\n' "$doing_resp" | tail -n1)
assert_status "$doing_code" "201" "POST /boards/{boardId}/columns (In Progress)"
doing_id=$(printf '%s' "$doing_body" | json_field id)

card_resp=$(curl -sS -w '\n%{http_code}' -X POST "$API_URL/columns/$todo_id/cards" \
	-H 'Content-Type: application/json' \
	-d '{"title":"Verify REST CRUD","description":"Initial description"}')
card_body=$(printf '%s\n' "$card_resp" | sed '$d')
card_code=$(printf '%s\n' "$card_resp" | tail -n1)
assert_status "$card_code" "201" "POST /columns/{columnId}/cards"
card_id=$(printf '%s' "$card_body" | json_field id)

get_board_code=$(curl -sS -o /dev/null -w '%{http_code}' "$API_URL/boards/$board_id")
assert_status "$get_board_code" "200" "GET /boards/{boardId}"

move_resp=$(curl -sS -w '\n%{http_code}' -X POST "$API_URL/cards/$card_id/move" \
	-H 'Content-Type: application/json' \
	-d "{\"targetColumnId\":\"$doing_id\",\"position\":0}")
move_body=$(printf '%s\n' "$move_resp" | sed '$d')
move_code=$(printf '%s\n' "$move_resp" | tail -n1)
assert_status "$move_code" "200" "POST /cards/{cardId}/move"
moved_col=$(printf '%s' "$move_body" | json_field columnId)
if [[ "$moved_col" != "$doing_id" ]]; then
	echo "FAIL [move verification]: expected columnId $doing_id, got $moved_col" >&2
	exit 1
fi

patch_card_code=$(curl -sS -o /dev/null -w '%{http_code}' -X PATCH "$API_URL/cards/$card_id" \
	-H 'Content-Type: application/json' \
	-d '{"title":"Verified REST CRUD","description":"Updated after move"}')
assert_status "$patch_card_code" "200" "PATCH /cards/{cardId}"

patch_col_code=$(curl -sS -o /dev/null -w '%{http_code}' -X PATCH "$API_URL/columns/$doing_id" \
	-H 'Content-Type: application/json' \
	-d '{"title":"Doing","position":0}')
assert_status "$patch_col_code" "200" "PATCH /columns/{columnId}"

patch_board_code=$(curl -sS -o /dev/null -w '%{http_code}' -X PATCH "$API_URL/boards/$board_id" \
	-H 'Content-Type: application/json' \
	-d '{"title":"CRUD Verification Board (Updated)"}')
assert_status "$patch_board_code" "200" "PATCH /boards/{boardId}"

bad_req_code=$(curl -sS -o /dev/null -w '%{http_code}' -X POST "$API_URL/boards" \
	-H 'Content-Type: application/json' \
	-d '{"title":"   "}')
assert_status "$bad_req_code" "400" "POST /boards blank title Problem Details"

not_found_code=$(curl -sS -o /dev/null -w '%{http_code}' "$API_URL/boards/non-existent-board")
assert_status "$not_found_code" "404" "GET /boards/{boardId} missing board Problem Details"

del_card_code=$(curl -sS -o /dev/null -w '%{http_code}' -X DELETE "$API_URL/cards/$card_id")
assert_status "$del_card_code" "204" "DELETE /cards/{cardId}"

del_col_code=$(curl -sS -o /dev/null -w '%{http_code}' -X DELETE "$API_URL/columns/$todo_id")
assert_status "$del_col_code" "204" "DELETE /columns/{columnId}"

del_board_code=$(curl -sS -o /dev/null -w '%{http_code}' -X DELETE "$API_URL/boards/$board_id")
assert_status "$del_board_code" "204" "DELETE /boards/{boardId}"

echo "All API verification checks passed."
