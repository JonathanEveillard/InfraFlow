# InfraFlow Web

React + Vite frontend for InfraFlow.

## Running

```sh
npm install
npm run dev      # dev server
npm run build    # production build to dist/
npm run lint     # oxlint
```

## Layout

```
src/main.tsx               # entry point, router, global stylesheet
src/App.tsx                # routes (/login, /dashboard)
src/index.css              # base styles and color tokens only
components/auth/           # login form
components/dashboard/      # dashboard shell
```

## Auth status

Login is not wired to the backend yet. `isAuth` in `App.tsx` is local state and
`onLoginSuccess()` is called without a request, so any credentials get through.

When wiring it up, the backend contract is:

- `POST /api/auth/login` with `{ "email", "password" }` returns `{ "token", ... }`
- `GET /api/auth/me` returns the current user

Auth state should come from the token (and `/api/auth/me` on page load), not from
the in-memory `useState(false)`.
