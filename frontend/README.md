# Frontend

React + Vite + TypeScript frontend of the Nurse Training App ("Kraamafdeling Oefenen").

## Stack

- React 19, Vite, TypeScript 7, pnpm
- Mantine (components, forms, modals, notifications, Tiptap rich text) and Tailwind CSS
- TanStack Query for server state, zustand for client state, zod for validation
- oxlint and oxfmt for linting and formatting

## Getting started

```sh
cp .env.example .env
pnpm install
pnpm dev
```

The dev server proxies `/api` and `/cdn` to `BACKEND_URL` (default `https://localhost`, the HAProxy of `docker compose`).

| Variable                  | Purpose                                                                           |
| ------------------------- | --------------------------------------------------------------------------------- |
| `BACKEND_URL`             | Where the dev server sends `/api` and `/cdn` requests                             |
| `VITE_TURNSTILE_SITE_KEY` | Cloudflare Turnstile site key. `1x00000000000000000000AA` always passes (testing) |

Links in emails (verify email, reset password) point to the request's `Origin`, but only when it is listed in
`WEBAUTHN_RP_ORIGINS` of the auth service. Add `http://localhost:5173` there to test those flows against `pnpm dev`.

The session is a `Secure`, HttpOnly cookie. Use `localhost` (or https): on `http://<ip>:5173` the browser drops the cookie
and logging in has no effect.

Logos and question images are loaded from `CDN_PUBLIC_URL` of the backend, `https://localhost/cdn` by default. If the
browser refuses the self-signed certificate there, start the backend with `CDN_PUBLIC_URL=http://localhost:5173/cdn`.

## Scripts

| Script           | Does                                  |
| ---------------- | ------------------------------------- |
| `pnpm dev`       | Dev server with hot reload            |
| `pnpm typecheck` | Type checks with `tsc`                |
| `pnpm lint`      | Lints with oxlint (`lint:fix` fixes)  |
| `pnpm fmt`       | Formats with oxfmt (`fmt:check` only checks) |
| `pnpm build`     | Type checks and builds into `dist/`   |

## Structure

```
src/
  api/          API calls per service (auth, cms, courses) on one axios instance
  assets/       Images and icons from the Figma design
  elements/     Reusable components (buttons, cards, layout, inputs, rich text, feedback)
  lib/          Types, theme, formatting, permissions, query keys, schemas
  pages/        Screens: auth, courses (trainee), account, admin
  providers/    AuthProvider (current user, login, logout)
  routers/      Area routers (authentication, courses, admin) and guards
  stores/       zustand stores (reading settings, header title)
```

- **Trainee:** modules → module (cases, theory, final test) → case intro → situation → questions → result.
  A wrong answer ends the case with its explanation, a right one shows its feedback; progress is kept, so a case can be paused and resumed.
- **Admin** (`/admin`, for admins and users with a role): dashboard, modules, the case editor (flow overview with
  introduction, glossary, situation and question/answer editors), accounts with progress, departments, roles,
  branding, course reminders, companies (general admins) and the audit log. New content starts as a draft (`CONCEPT`). Pages show only what the user's permissions allow.
