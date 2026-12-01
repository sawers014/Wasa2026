# WASATextPlus Core Chat Frontend Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the core WASAText chat UI in `webui/` on top of the existing Go API, plus a repeatable backend smoke test.

**Architecture:** A Vue 3 SPA shell with hash routes, a small session/API service layer, and focused components for the conversation list, chat, composer, modals and profile. Server state is refreshed by polling; mutations refresh immediately.

**Tech Stack:** Vue 3, Vue Router, axios, Bootstrap 5, Vite, existing Go backend (PostgreSQL + Garage).

**Spec:** `docs/superpowers/specs/2026-11-30-wasatext-frontend-design.md`

## Global Constraints

- Frontend-only: do not change `service/`, `cmd/`, `doc/api.yaml` or the database.
- No new runtime dependencies: only Vue, Vue Router, axios, Bootstrap, Bootstrap Icons already in `webui/package.json`.
- API base URL is the existing `__API_URL__` define (from `CFG_API_URL`, default `http://localhost:3000`).
- Send `Authorization: Bearer <identifier>` on every request except `POST /session` and `GET /liveness`.
- Follow `doc/api.yaml` names exactly: `GET /users?username=`, `identifier`, `fileId`, `uploadUrl`, `downloadUrl`, `lastMessagePreview`, `lastMessageType`.
- Files go browser → object storage via the presigned `uploadUrl`; never through the backend.
- Do not implement reactions, replies, forwarding, message deletion, or read/delivery checkmarks.
- Skip and remove the template's `/name` example code, links and route.
- Use hash history.

## Review Focus

- A reload with a valid token must not show the login screen and must restore the user's name/photo (via `GET /users`).
- An expired/invalid token on any request must clear the session and return to `/login`, not loop or show a blank page.
- A file upload must use the exact `Content-Type` and bytes declared in `createUpload`; a mismatch is rejected by S3 and must surface an error.
- Polling must not stack timers when switching conversations, and must pause when the tab is hidden.
- Photo/file messages must render with a working `downloadUrl`; a missing file must not break the whole message list.

---

### Task 1: Session, API layer and login

**Files:**
- Create: `webui/src/services/session.js`
- Create: `webui/src/services/api.js`
- Modify: `webui/src/services/axios.js`
- Create: `webui/src/views/LoginView.vue`
- Modify: `webui/src/router/index.js`
- Modify: `webui/src/App.vue` (logout/login routing only; full shell in Task 2)

**Interfaces:**
- Produces: `getToken()`, `getName()`, `setSession(identifier, name)`, `setName(name)`, `clearSession()` from `session.js`.
- Produces: `api.login(name)`, `api.searchUsers(username = "")`, `api.createConversation(otherUserIdentifier)`, `api.getConversations()`, `api.getConversation(id)`, `api.sendMessage(conversationId, { type, content, fileId })`, `api.createGroup(name, memberIdentifiers)`, `api.setGroupName(id, name)`, `api.setGroupPhoto(id, fileId)`, `api.addToGroup(id, identifier)`, `api.leaveGroup(id)`, `api.setMyName(name)`, `api.setMyPhoto(fileId)`, `api.uploadFile(file)` from `api.js`.
- Consumes: existing axios instance and `__API_URL__`.

- [ ] **Step 1: Add the session module**

`session.js` reads/writes `wasatext.token` and `wasatext.name` in `localStorage`; `setSession` stores both, `clearSession` removes both. Export plain functions, no Vue dependency.

- [ ] **Step 2: Add the API module**

`api.js` exports one object `api` whose methods call the paths from `doc/api.yaml` and return `response.data`. `uploadFile(file)` must:
1. `POST /uploads` with `{ fileName: file.name, contentType: file.type || "application/octet-stream", size: file.size }`;
2. `PUT uploadUrl` using the bare axios (not the shared instance, to avoid sending the bearer header to S3) with `{ headers: { "Content-Type": contentType } }` and `file` as the body;
3. return the `fileId`.

`searchUsers` must send the `username` query parameter. `setGroupName`/`setGroupPhoto`/add/leave return nothing (204).

- [ ] **Step 3: Wire auth and 401 handling in the shared axios instance**

Request interceptor: if `getToken()` is set, set `Authorization: Bearer <token>`. Response interceptor: on `401`, call `clearSession()` and `window.dispatchEvent(new Event("session-expired"))`; rethrow the error. Keep the existing 5 s timeout.

- [ ] **Step 4: Build `LoginView.vue`**

Bootstrap card with a username input (`minlength=3`, `maxlength=16`, pattern hint), submit button disabled while saving or fewer than 3 characters, inline error for failed login. On success call `setSession(data.identifier, name)`, fetch users to find self (tolerate failure), then `router.push("/")`.

- [ ] **Step 5: Route and guard**

Replace the template routes with:
- `/login` → `LoginView`
- `/` → shell empty state
- `/c/:id` → shell chat

(`/profile` is added in Task 5 together with its component.)

Add a `beforeEach` guard: no token + route not `/login` → `/login`; token + `/login` → `/`. In `App.vue`, listen for `session-expired` and push `/login`.

- [ ] **Step 6: Verify the login path**

Run the backend (`go run ./cmd/webapi/ --config-path demo/config.yml`) and `yarn dev` in `webui/`. Expected: `/` redirects to `/#/login`; logging in with a new name lands on `/#/`; reload stays logged in; an invalid token in localStorage lands back on login after the first request.

- [ ] **Step 7: Commit**

```bash
git add webui/src/services webui/src/views/LoginView.vue webui/src/router/index.js webui/src/App.vue
git commit -m "feat(webui): add session, API layer and login"
```

---

### Task 2: Application shell and conversation list

**Files:**
- Create: `webui/src/components/Avatar.vue`
- Create: `webui/src/components/ConversationList.vue`
- Modify: `webui/src/App.vue`
- Modify: `webui/src/assets/dashboard.css`

**Interfaces:**
- Consumes: `api.getConversations()`, `api.searchUsers()`, `api.createConversation()`, `getToken()`, `getName()`.
- Produces: `Avatar` props `{ name: String, photoUrl: String, size: Number }`; `ConversationList` emits `new-chat` and `new-group`.

- [ ] **Step 1: Add `Avatar.vue`**

Show `<img>` when `photoUrl` is non-empty and fails over to initials (first letter, uppercased) on load error; otherwise a colored circle with initials. Sizes: 32 (list), 40 (header), 72 (profile).

- [ ] **Step 2: Add `ConversationList.vue`**

Render the API list: `Avatar`, `name`, relative `lastMessageAt`, and a preview: text uses `lastMessagePreview`, `photo`/`file` show an icon (`bi-image`/`bi-paperclip`) plus "Photo"/"File". Active item gets the Bootstrap active style and links to `/c/<id>`. Empty state when there are no conversations. Two buttons emit `new-chat` / `new-group`.

- [ ] **Step 3: Poll the list**

Refresh on mount and every 3 s; skip while `document.hidden`; clear the timer on unmount. On failure show a slim alert, keep the last good data, and stop polling on 401 (the interceptor handles logout).

- [ ] **Step 4: Rebuild the shell in `App.vue`**

Sidebar: brand "WASATextPlus", `Avatar`+name of the signed-in user, `ConversationList`, logout. Topbar: mobile sidebar toggle and theme toggle (keep the existing behavior). Main area: `RouterView`. Remove example links and the "Fantastic Coffee" branding. Add CSS for a 300 px sidebar and a full-height chat column. The profile link is added in Task 5.

- [ ] **Step 5: Load self profile**

On mount (and after profile changes via a `profile-updated` window event), call `api.searchUsers()` and find `identifier === getToken()`; store its `photoUrl` in component state. Never block the shell on this call.

- [ ] **Step 6: Verify shell**

Expected: conversation list is empty initially; after creating a conversation through the API the entry appears within 3 s without reload; the active conversation is highlighted; theme toggle still works; mobile width uses the offcanvas sidebar.

- [ ] **Step 7: Commit**

```bash
git add webui/src/components/Avatar.vue webui/src/components/ConversationList.vue webui/src/App.vue webui/src/assets/dashboard.css
git commit -m "feat(webui): add app shell and conversation list"
```

---

### Task 3: Chat view and messages

**Files:**
- Create: `webui/src/views/ChatView.vue`
- Create: `webui/src/components/MessageItem.vue`
- Modify: `webui/src/assets/dashboard.css`

**Interfaces:**
- Consumes: `api.getConversation(id)`, `getToken()`.
- Produces: `MessageItem` props `{ message: Object, own: Boolean, showSender: Boolean }`. `ChatView` is extended by Tasks 4 and 5.

- [ ] **Step 1: Add `MessageItem.vue`**

Render own/other alignment, sender name for received group messages, time. Text uses `content`. Photo renders `<img :src="file.downloadUrl">` constrained to 320 px with the caption below. File renders an icon chosen from `contentType`, `fileName`, formatted size, and a download `<a>` to `downloadUrl`; show "Unavailable" when `downloadUrl` is absent. Ignore reply/forward/status/reaction fields.

- [ ] **Step 2: Add `ChatView.vue`**

Load `GET /conversations/:id` on mount and when `$route.params.id` changes. Header: `Avatar`, name, member count for groups, group-settings button for groups. Body: messages reversed so oldest is at the top, newest at the bottom. Empty state "No messages yet". Scroll to the bottom after each refresh. On 404 show "Conversation not found" and a link home; a 401 is handled globally.

- [ ] **Step 3: Poll the open conversation**

Refresh every 2 s while visible; clear on unmount and before starting a new timer when the id changes. Replace the list wholesale (do not append) to avoid duplicate keys.

- [ ] **Step 4: Format time and size helpers**

One small helper module is acceptable inside `MessageItem.vue`: `formatTime` uses `Intl.DateTimeFormat` (time for today, date+time otherwise); `formatSize` uses B/KB/MB with one decimal above KB.

- [ ] **Step 5: Verify**

Expected: messages appear oldest→newest; opening the conversation marks received messages read server-side (visible in the other user's two-blue-check state, even though this UI does not draw checkmarks); a photo displays inline; a file shows name/size/icon and downloads; a message sent by the other user appears within 2 s; switching conversations cancels the old timer.

- [ ] **Step 6: Commit**

```bash
git add webui/src/views/ChatView.vue webui/src/components/MessageItem.vue webui/src/assets/dashboard.css
git commit -m "feat(webui): add chat view and message rendering"
```

---

### Task 4: Message composer and presigned uploads

**Files:**
- Create: `webui/src/components/MessageComposer.vue`
- Modify: `webui/src/views/ChatView.vue`

**Interfaces:**
- Consumes: `api.uploadFile(file)`, `api.sendMessage(conversationId, { type, content, fileId })`.
- Produces: `MessageComposer` props `{ conversationId: String }`, emits `sent`.

- [ ] **Step 1: Build the composer UI**

Textarea with Enter-to-send / Shift+Enter newline, send button, paperclip button backed by a hidden `<input type="file">`. A selected file shows its name and formatted size with a remove button. Disable send while empty (text mode) or while uploading/sending. Show the backend error message on failure.

- [ ] **Step 2: Send text**

Trim the text; call `api.sendMessage(conversationId, { type: "text", content, fileId: "" })`; clear the input; emit `sent`.

- [ ] **Step 3: Upload then send a file or photo**

On submit with a selected file: `fileId = await api.uploadFile(file)`; choose `type: "photo"` when `file.type` starts with `image/`, else `"file"`; call `api.sendMessage(conversationId, { type, content: text, fileId })`; clear both; emit `sent`. On upload failure show "Upload failed" plus the status and keep the file selected so it can be retried.

- [ ] **Step 4: Wire it into `ChatView.vue`**

Render the composer under the message list; on `sent` refresh the conversation immediately.

- [ ] **Step 5: Verify**

Expected: text sends and appears immediately; choosing a PNG then sending shows it inline and keeps the caption; choosing a PDF shows a file card with a working download; a file over 100 MB or a wrong content type is rejected with a visible error; file bytes never appear in the web API network tab (only S3).

- [ ] **Step 6: Commit**

```bash
git add webui/src/components/MessageComposer.vue webui/src/views/ChatView.vue
git commit -m "feat(webui): add composer and presigned uploads"
```

---

### Task 5: New chat, new group, group settings, profile

**Files:**
- Create: `webui/src/components/NewChatModal.vue`
- Create: `webui/src/components/NewGroupModal.vue`
- Create: `webui/src/components/GroupSettingsModal.vue`
- Create: `webui/src/views/ProfileView.vue`
- Modify: `webui/src/App.vue`
- Modify: `webui/src/views/ChatView.vue`
- Modify: `webui/src/router/index.js`

**Interfaces:**
- Consumes: `api.searchUsers`, `api.createConversation`, `api.createGroup`, `api.setGroupName`, `api.setGroupPhoto`, `api.addToGroup`, `api.leaveGroup`, `api.uploadFile`, `api.setMyName`, `api.setMyPhoto`, `getName`, `setName`.
- Produces: modals emit `done`; profile dispatches `window.dispatchEvent(new Event("profile-updated"))`.

- [ ] **Step 1: `NewChatModal.vue`**

Bootstrap modal (use the existing Bootstrap JS? If importing `bootstrap/js/dist/modal` is too much, implement a simple overlay with conditional rendering — choose the overlay, since only offcanvas is currently imported). Search input calls `api.searchUsers(username)` debounced ~250 ms and lists all users on open; clicking a user calls `createConversation(identifier)` and navigates to `/c/<id>`.

- [ ] **Step 2: `NewGroupModal.vue`**

Group name + checkbox list of users (all users, with search). Create calls `api.createGroup(name, identifiers)` and navigates to the new group. At least 2 members total (creator + 1) and a 1–64 character name; disable otherwise.

- [ ] **Step 3: `GroupSettingsModal.vue`**

Props `{ conversation: Object }`. Rename calls `setGroupName`; photo uses the same file picker + `uploadFile` + `setGroupPhoto`; add member searches users and calls `addToGroup`; leave confirms and calls `leaveGroup`, then navigates home. Emit `done` after each successful mutation and show errors inline.

- [ ] **Step 4: `ProfileView.vue`**

Show own `Avatar` (from `/users`), rename form (`setMyName`; update stored name with `setName`; dispatch `profile-updated`), photo upload (`uploadFile` → `setMyPhoto` → dispatch `profile-updated`). Handle "name taken" with the backend error.

- [ ] **Step 5: Wire the new pieces**

`App.vue`: render the two creation modals, open them from `ConversationList` events, and refresh the list after success. `ChatView.vue`: render group settings for group conversations. Router: `/profile` → `ProfileView`.

- [ ] **Step 6: Verify**

Expected: search filters users; starting a chat opens it; creating a group opens it with the right members; rename/add/leave update the UI immediately; leaving removes the group from the list; profile rename survives reload; profile photo appears in the sidebar without reload.

- [ ] **Step 7: Commit**

```bash
git add webui/src/components/NewChatModal.vue webui/src/components/NewGroupModal.vue webui/src/components/GroupSettingsModal.vue webui/src/views/ProfileView.vue webui/src/App.vue webui/src/views/ChatView.vue webui/src/router/index.js
git commit -m "feat(webui): add chat/group creation, settings and profile"
```

---

### Task 6: Backend smoke script

**Files:**
- Create: `scripts/api-smoke-test.sh`
- Modify: `README.md` (brief run/test section for the frontend and script)

**Interfaces:**
- Consumes: the running API at `http://127.0.0.1:3000`, `curl`, `jq`.

- [ ] **Step 1: Write the script**

From the earlier working smoke test, port it to Bash with `set -euo pipefail`, login three users, check 401, list users, rename conflict, direct conversation, presigned upload + send file, delivery/read after opening, reply, reaction, group create/rename/photo/add/leave, file permission checks, and message deletion. Use a unique username suffix (e.g. `$(date +%s)`) so it can run repeatedly. Print `ALL API CHECKS PASSED` at the end.

- [ ] **Step 2: Run it against PostgreSQL + Garage**

`cd demo && docker compose up -d`, then `go run ./cmd/webapi/ --config-path demo/config.yml`, then `bash scripts/api-smoke-test.sh`. Expected: last line `ALL API CHECKS PASSED`.

- [ ] **Step 3: Document run/test**

README section: start services, start backend, `bash scripts/api-smoke-test.sh`, `cd webui && yarn dev` (or `./open-node.sh` then `yarn dev`), open `http://localhost:5173`, `CFG_API_URL` override, and the manual UI checklist from the design. Mention the bucket CORS rule.

- [ ] **Step 4: Commit**

```bash
git add scripts/api-smoke-test.sh README.md
git commit -m "test: add API smoke test and frontend run instructions"
```

---

### Task 7: Final verification

**Files:**
- No source changes unless a check fails.

- [ ] **Step 1: Backend checks**

`gofmt -l cmd service`, `go build ./...`, `go vet ./...`, `go test ./...` — all clean/pass.

- [ ] **Step 2: Frontend build**

`cd webui && yarn build-prod` (inside `./open-node.sh` if yarn is unavailable on the host). Expected: Vite build succeeds with no errors.

- [ ] **Step 3: Smoke test**

`bash scripts/api-smoke-test.sh` against the running backend — `ALL API CHECKS PASSED`.

- [ ] **Step 4: Manual UI walkthrough**

Login → search user → direct chat → text → photo → file → second browser (or private window) sees messages within 2 s → group create/rename/photo/add/leave → profile rename/photo → reload keeps session → logout. Stop when every line passes.

- [ ] **Step 5: Final commit**

```bash
git status --short
git add -A
git commit -m "feat: complete WASAText core chat frontend"
```
