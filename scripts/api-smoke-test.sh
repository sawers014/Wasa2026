#!/usr/bin/env bash
# Exercises the WASATextPlus API end to end against a running backend.
# Requires: curl, jq, a PostgreSQL-backed webapi with Garage configured.
# Usage: bash scripts/api-smoke-test.sh
set -euo pipefail

API=${API:-http://127.0.0.1:3000}

command -v curl >/dev/null || { echo "curl is required" >&2; exit 1; }
command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }

SUFFIX="$RANDOM$RANDOM"
ALICE_NAME="Alice$SUFFIX"
BOB_NAME="Bob$SUFFIX"
CAROL_NAME="Carol$SUFFIX"

login() {
	curl -sS -X POST "$API/session" -H 'Content-Type: application/json' \
		-d "{\"name\":\"$1\"}" | jq -e -r .identifier
}

fail() {
	echo "FAILED: $*" >&2
	exit 1
}

expect_code() {
	local want=$1 got=$2 what=$3
	[ "$got" = "$want" ] || fail "$what: expected HTTP $want, got $got"
}

# Usage: expect_jq [jq args...] <filter> <failure message> <json>
expect_jq() {
	local args=("$@")
	local n=$#
	local json=${args[$((n - 1))]}
	local what=${args[$((n - 2))]}
	local filter=${args[$((n - 3))]}
	echo "$json" | jq -e "${args[@]:0:$((n - 3))}" "$filter" >/dev/null || fail "$what"
}

ALICE=$(login "$ALICE_NAME")
BOB=$(login "$BOB_NAME")
CAROL=$(login "$CAROL_NAME")
[ -n "$ALICE" ] && [ -n "$BOB" ] && [ -n "$CAROL" ] || fail "login did not return identifiers"
echo "users: $ALICE_NAME / $BOB_NAME / $CAROL_NAME"

# Authentication is required.
code=$(curl -sS -o /dev/null -w '%{http_code}' "$API/users")
expect_code 401 "$code" "request without Authorization"

# Users list includes the three accounts.
users=$(curl -sS "$API/users" -H "Authorization: Bearer $ALICE")
echo "$users" | jq -e --arg a "$ALICE" 'any(.[]; .identifier == $a)' >/dev/null ||
	fail "users list is missing Alice"

# Renaming to a taken name is rejected; then rename and rename back.
code=$(curl -sS -o /dev/null -w '%{http_code}' -X PUT "$API/users/me/name" \
	-H "Authorization: Bearer $ALICE" -H 'Content-Type: application/json' \
	-d "{\"name\":\"$BOB_NAME\"}")
expect_code 409 "$code" "rename to a taken name"
new_name="Alice2$SUFFIX"
renamed=$(curl -sS -X PUT "$API/users/me/name" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' -d "{\"name\":\"$new_name\"}")
expect_jq --arg n "$new_name" '.name == $n' "rename did not apply" "$renamed"
curl -sS -o /dev/null -X PUT "$API/users/me/name" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' -d "{\"name\":\"$ALICE_NAME\"}"

# Direct conversation.
conversation=$(curl -sS -X POST "$API/conversations" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' -d "{\"otherUserIdentifier\":\"$BOB\"}")
CONV=$(echo "$conversation" | jq -r .id)
expect_jq --arg n "$BOB_NAME" '.type == "direct" and .name == $n' \
	"direct conversation is wrong" "$conversation"

# Presigned upload, then a file message.
upload=$(curl -sS -X POST "$API/uploads" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' \
	-d '{"fileName":"notes.txt","contentType":"text/plain","size":11}')
FILE_ID=$(echo "$upload" | jq -r .fileId)
URL=$(echo "$upload" | jq -r .uploadUrl)
code=$(printf 'hello world' | curl -sS -o /dev/null -w '%{http_code}' -X PUT "$URL" \
	-H 'Content-Type: text/plain' --data-binary @-)
expect_code 200 "$code" "presigned upload"

message=$(curl -sS -X POST "$API/conversations/$CONV/messages" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' \
	-d "{\"type\":\"file\",\"content\":\"see attached\",\"fileId\":\"$FILE_ID\"}")
MESSAGE=$(echo "$message" | jq -r .id)
expect_jq --arg f "$FILE_ID" '.status == "sent" and .file.fileId == $f and (.file.downloadUrl | startswith("http"))' \
	"file message is wrong" "$message"

# Bob opens the conversation: the message becomes read.
detail=$(curl -sS "$API/conversations/$CONV" -H "Authorization: Bearer $BOB")
expect_jq --arg m "$MESSAGE" '.messages[] | select(.id == $m) | .status == "read"' \
	"message was not marked read" "$detail"

# Bob replies; the reply is empty until Alice opens the conversation.
reply=$(curl -sS -X POST "$API/conversations/$CONV/messages" -H "Authorization: Bearer $BOB" \
	-H 'Content-Type: application/json' \
	-d "{\"type\":\"text\",\"content\":\"got it\",\"replyToMessageId\":\"$MESSAGE\"}")
REPLY=$(echo "$reply" | jq -r .id)
expect_jq --arg m "$MESSAGE" '.replyToMessageId == $m' "reply did not reference the message" "$reply"

# Alice opens the conversation, reacts, then removes the reaction.
curl -sS "$API/conversations/$CONV" -H "Authorization: Bearer $ALICE" >/dev/null
reaction=$(curl -sS -X POST "$API/messages/$REPLY/comments" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' -d '{"emoji":"👍"}')
REACTION=$(echo "$reaction" | jq -r .id)
expect_jq '.emoji == "👍"' "reaction was not created" "$reaction"

detail=$(curl -sS "$API/conversations/$CONV" -H "Authorization: Bearer $BOB")
expect_jq --arg m "$REPLY" --arg r "$REACTION" \
	'.messages[] | select(.id == $m) | .status == "read" and any(.reactions[]; .id == $r)' \
	"Bob cannot see the reply status/reaction" "$detail"

code=$(curl -sS -o /dev/null -w '%{http_code}' -X DELETE \
	"$API/messages/$REPLY/comments/$REACTION" -H "Authorization: Bearer $ALICE")
expect_code 204 "$code" "delete reaction"
detail=$(curl -sS "$API/conversations/$CONV" -H "Authorization: Bearer $BOB")
expect_jq --arg m "$REPLY" '.messages[] | select(.id == $m) | (.reactions | length) == 0' \
	"reaction was not deleted" "$detail"

# Carol sees neither the conversation nor its file; Bob can download it.
code=$(curl -sS -o /dev/null -w '%{http_code}' "$API/conversations/$CONV" \
	-H "Authorization: Bearer $CAROL")
expect_code 404 "$code" "Carol reading a foreign conversation"
code=$(curl -sS -o /dev/null -w '%{http_code}' "$API/files/$FILE_ID" -H "Authorization: Bearer $CAROL")
expect_code 404 "$code" "Carol reading a foreign file"
file_response=$(curl -sS "$API/files/$FILE_ID" -H "Authorization: Bearer $BOB")
expect_jq '.downloadUrl | startswith("http")' "getFile did not return a download URL" "$file_response"

# Group: create with Bob, then add Carol, rename, set a photo, forward, leave.
group=$(curl -sS -X POST "$API/groups" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' -d "{\"name\":\"Team$SUFFIX\",\"memberIdentifiers\":[\"$BOB\"]}")
GROUP=$(echo "$group" | jq -r .id)
expect_jq '(.members | length) == 2' "group was not created with two members" "$group"

code=$(curl -sS -o /dev/null -w '%{http_code}' -X POST "$API/groups/$GROUP/members" \
	-H "Authorization: Bearer $BOB" -H 'Content-Type: application/json' \
	-d "{\"identifier\":\"$CAROL\"}")
expect_code 204 "$code" "add group member"
group=$(curl -sS "$API/conversations/$GROUP" -H "Authorization: Bearer $CAROL")
expect_jq '.name == "Team'$SUFFIX'" and (.members | length) == 3' \
	"Carol cannot see the group after being added" "$group"

curl -sS -o /dev/null -X PUT "$API/groups/$GROUP/name" -H "Authorization: Bearer $BOB" \
	-H 'Content-Type: application/json' -d "{\"name\":\"Team2$SUFFIX\"}"
group=$(curl -sS "$API/conversations/$GROUP" -H "Authorization: Bearer $CAROL")
expect_jq '.name == "Team2'$SUFFIX'"' "group rename did not apply" "$group"

photo_upload=$(curl -sS -X POST "$API/uploads" -H "Authorization: Bearer $ALICE" \
	-H 'Content-Type: application/json' \
	-d '{"fileName":"group.png","contentType":"image/png","size":4}')
PHOTO_ID=$(echo "$photo_upload" | jq -r .fileId)
PHOTO_URL=$(echo "$photo_upload" | jq -r .uploadUrl)
printf 'PNG!' | curl -sS -o /dev/null -X PUT "$PHOTO_URL" -H 'Content-Type: image/png' --data-binary @-
code=$(curl -sS -o /dev/null -w '%{http_code}' -X PUT "$API/groups/$GROUP/photo" \
	-H "Authorization: Bearer $ALICE" -H 'Content-Type: application/json' \
	-d "{\"fileId\":\"$PHOTO_ID\"}")
expect_code 204 "$code" "set group photo"
code=$(curl -sS -o /dev/null -w '%{http_code}' -X PUT "$API/users/me/photo" \
	-H "Authorization: Bearer $ALICE" -H 'Content-Type: application/json' \
	-d "{\"fileId\":\"$PHOTO_ID\"}")
expect_code 204 "$code" "set profile photo"

forwarded=$(curl -sS -X POST "$API/messages/$MESSAGE/forward" \
	-H "Authorization: Bearer $ALICE" -H 'Content-Type: application/json' \
	-d "{\"targetConversationId\":\"$GROUP\"}")
expect_jq --arg f "$FILE_ID" --arg m "$MESSAGE" \
	'.file.fileId == $f and .forwardedFromMessageId == $m' "forwarding failed" "$forwarded"

code=$(curl -sS -o /dev/null -w '%{http_code}' -X DELETE "$API/groups/$GROUP/members/me" \
	-H "Authorization: Bearer $CAROL")
expect_code 204 "$code" "leave group"
code=$(curl -sS -o /dev/null -w '%{http_code}' "$API/conversations/$GROUP" -H "Authorization: Bearer $CAROL")
expect_code 404 "$code" "left group still visible"

# Only the sender can delete a message.
code=$(curl -sS -o /dev/null -w '%{http_code}' -X DELETE "$API/messages/$REPLY" \
	-H "Authorization: Bearer $ALICE")
expect_code 404 "$code" "deleting someone else's message"
code=$(curl -sS -o /dev/null -w '%{http_code}' -X DELETE "$API/messages/$REPLY" \
	-H "Authorization: Bearer $BOB")
expect_code 204 "$code" "deleting own message"

# Conversation list.
list=$(curl -sS "$API/conversations" -H "Authorization: Bearer $ALICE")
expect_jq 'length == 2' "Alice should have two conversations" "$list"
expect_jq 'any(.[]; .lastMessageAt != null)' "conversation list has no last message" "$list"

echo "ALL API CHECKS PASSED"
