# WASATextPlus web frontend — design

## Intent

Give WASATextPlus a usable Vue 3 single-page app built on the existing Fantastic Coffee webui template, so the
backend can be exercised and demoed by a person, not only by curl. Scope chosen by the user: the **core chat UI**
(option 2), not the full PDF feature set and not an endpoint console.

Success means a user can log in with a username, find people, chat one-to-one and in groups, send text/photos/files,
and see new messages appear without refreshing.

## Goals

- Login by username; session survives a page reload; logout.
- Recover the signed-in user's name and profile photo on startup (there is no `GET /users/me`; see below).
- Conversation list sorted by the backend, with name, avatar, last-message time and preview/type icon.
- Search all users, start a direct conversation with any of them.
- Create a group with a name and selected members.
- Basic group management: rename, change photo, add a member, leave.
- Chat view with sender names (groups), timestamps, text, inline photos, and file cards (name, size, type icon,
  download link).
- Send text; upload a photo or file through a presigned URL and send it with an optional caption.
- Profile: change display name and profile photo.
- Real-time updates by polling the authoritative endpoints (the PDF explicitly allows polling).
- Responsive Bootstrap layout, light/dark mode, loading/empty/error states.

## Non-goals

- Reactions, replies, forwarding and deleting messages (deliberately skipped in the chosen scope). The backend still
  records delivery/read as a side effect of the list/detail requests.
- Notifications, offline support, message search, push, typing indicators.
- Rebuilding the template from scratch or adding a component/state/test framework.
- Embedding the SPA in the Go binary (the existing optional `webui` build tag stays as is).

## Constraints

- The backend and `doc/api.yaml` are frozen: this work is frontend-only. No new endpoint is added, and the frontend
  follows the parameter names in `doc/api.yaml` (`GET /users?username=...`).
- Vue 3 + Vue Router + axios + Bootstrap 5, all already in `webui/package.json`. No new runtime dependencies.
- API base URL comes from the existing build-time `__API_URL__` constant, which reads `CFG_API_URL`
  (default `http://localhost:3000`).
- Every request except login and liveness carries `Authorization: Bearer <identifier>`.
- File bytes go browser → object storage via the presigned `uploadUrl`; they must never pass through the backend.
- The bucket CORS rule must allow the web UI origin (`*` in development) for `GET`/`PUT` and `content-type`.
- Session token and display name in `localStorage`; no credentials beyond that.
- Hash history, because the app can be served from a static directory without server rewrites.

## Approaches considered

1. **Full PDF-compliant SPA** — all features incl. reactions/reply/forward/delete/status. Largest; not chosen.
2. **Core chat UI** — login, users, conversations, chat with text/photo/file, basic groups, profile. **Chosen.**
3. **API test console** — a form per endpoint. Fastest to test the backend, but not a usable app.

Option 2 covers every primary user journey and most endpoints, while keeping the frontend small enough to finish and
verify in this session.

## Backend and API assumptions

The backend is the existing Go implementation on PostgreSQL plus Garage, configured by `demo/config.yml`. Before the
frontend acceptance flow, bring it up and prove it works:

```shell
cd demo && docker compose up -d
cd .. && go run ./cmd/webapi/ --config-path demo/config.yml
```

The design adds one checked-in smoke script, `scripts/api-smoke-test.sh` (curl + jq), that exercises login, users,
direct conversations, presigned uploads, messages, groups, photos and permission checks against the running backend.
It is the repeatable backend check; the frontend flow below is the UI check. This also replaces the non-existent
"existing integration script" the first draft mentioned.

## How it works

### Session and API layer

`src/services/session.js` owns the token/name in `localStorage`. `src/services/axios.js` adds the bearer header and
emits a `session-expired` event on `401`; the root component clears the session and routes to `/login`.

There is no `GET /users/me`, so at startup and after a profile change the app calls `GET /users` and matches
`identifier === token` to recover its own `photoUrl`. Until that resolves (and if the photo URL expires or fails to
load) the avatar falls back to initials from the stored display name. No backend change is needed.

`src/services/api.js` groups typed helpers by resource (`login`, `users`, `uploads`, `conversations`, `messages`,
`groups`) and is the only place that knows endpoint paths. `uploadFile(file)` performs the two-step flow:
`POST /uploads` → `PUT uploadUrl` with the same `Content-Type` and exact bytes → return `fileId`.

### Routes and screens

| Route | Screen |
|---|---|
| `/login` | `LoginView`: username form, calls `POST /session`, stores the identifier |
| `/` | chat shell with conversation list and an empty state |
| `/c/:id` | same shell with `ChatView` for that conversation |
| `/profile` | same shell with `ProfileView` |

The shell (`App.vue`) keeps the existing sidebar/topbar/theme toggle and adds: avatar + name, "New chat", "New group",
profile link, logout.

### Components

- `Avatar.vue` — photo URL or initials.
- `ConversationList.vue` — polls `GET /conversations`; preview text or icon for photo/file; relative time;
  highlights the open conversation.
- `ChatView.vue` — `GET /conversations/{id}` on open (which also marks messages read server-side) and every 2 s
  while visible; header with name/photo and group settings; message list scrolled to newest.
- `MessageItem.vue` — text, inline photo, file card with download URL; sender name and timestamp; own vs other
  alignment; delivery status on your own messages (single check: sent, double check: delivered, highlighted double
  check: read).
- `MessageComposer.vue` — textarea; attach button opens a file picker; selected file shows name/size and an optional
  caption; sends `type: text|photo|file` via `POST /conversations/{id}/messages`.
- `NewChatModal.vue` — debounced `GET /users?username=` plus the unfiltered list; starts `POST /conversations`.
- `NewGroupModal.vue` — group name + multi-select members; `POST /groups`.
- `GroupSettingsModal.vue` — rename (`PUT /groups/{id}/name`), photo (`PUT /groups/{id}/photo`), add member
  (`POST /groups/{id}/members`), leave (`DELETE /groups/{id}/members/me`).
- `ProfileView.vue` — rename (`PUT /users/me/name`) and photo (`PUT /users/me/photo`).

### Polling and refresh rules

- Conversation list: every 3 s; open conversation: every 2 s; both paused when `document.hidden`.
- After any mutation (send, create, rename, photo, add, leave) refresh the affected view immediately instead of
  waiting for the next poll.
- Polling failures show a non-blocking banner and retry on the next tick; a `401` logs out.

### UI rules

- Bootstrap utilities and existing theme CSS; no custom design system.
- Photos `object-fit: cover` in square avatars; chat photos constrained to `max-width: 320px`.
- File size formatted with B/KB/MB; type icon from the MIME type (`image`, `pdf`, `audio`, `video`, generic).
- Timestamps via `Intl.DateTimeFormat` (time for today, date + time otherwise).
- Forms disable while submitting and show the backend error message from `{"error": "..."}`.

## Verification

- Backend bring-up as above; `bash scripts/api-smoke-test.sh` passes.
- `yarn build-prod` must pass; `yarn dev` serves the app.
- Manual flow against the running backend: login → search user → direct chat → text → photo upload → file upload →
  other user sees them via polling → sent/delivered/read ticks update → group create → rename/photo/add/leave →
  profile rename/photo → reload keeps session → logout.

## Left to the builder

Exact markup/CSS inside each component, icon choices, modal vs page presentation for group settings, and the
debounce/interval constants are implementation details.
