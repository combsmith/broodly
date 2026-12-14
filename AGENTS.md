# Broodly — Project Context

## Project Overview

Broodly is a field-first beekeeping decision-support app. Mobile-first on iOS, Android, and web via a single Expo + React Native codebase. Backend is Go (chi + gqlgen) on GCP.

Broodly is a field-first beekeeping decision-support app — a pnpm monorepo with an Expo React Native mobile frontend and a Go backend, helping beekeepers make data-driven hive management decisions.

> **Organization standards:** This repo inherits shared standards from [combsmith/.github/AGENTS.md](https://github.com/combsmith/.github/blob/main/AGENTS.md). The sections below are project-specific.
> See [combsmith/.github/copilot-instructions.md](https://github.com/combsmith/.github/blob/main/copilot-instructions.md) for org-wide Copilot instructions.

## Topic Docs — Read Before You Start

- Read [`docs/agents/figma-integration.md`](docs/agents/figma-integration.md) before implementing any Figma design or adding image/icon assets.
- Read [`docs/agents/design-system.md`](docs/agents/design-system.md) before writing or changing any UI component, styling, color, typography, spacing, status indicator, button or icon.
- Read [`docs/agents/component-organization.md`](docs/agents/component-organization.md) before creating a new component, screen or feature module.
- Read [`docs/agents/ux-patterns.md`](docs/agents/ux-patterns.md) before changing navigation, user-facing copy, accessibility behavior, or offline/sync behavior.

---

## Quick Reference

- **Figma Design File:** https://www.figma.com/design/pL2D8Cvu6XdrI9NBREr3nE/Broodly
- **Stack:** Expo + React Native + TypeScript + Gluestack UI v3 + NativeWind
- **Backend:** Go (chi + gqlgen) on GCP
- **Planning artifacts:** `_bmad-output/planning-artifacts/`
- **Figma plugin setup:** `.claude/settings.json` enables `figma@claude-plugins-official` but does not install it, and Claude.ai connectors are disabled. Install it once with `claude plugin install figma@claude-plugins-official --scope project`, then run `/reload-plugins` or start a new session.

## Coding Standards

### Organization Standards (Required)

All code in this repository MUST comply with the [combsmith organization coding standards](https://github.com/combsmith/.github/blob/main/AGENTS.md). That document defines mandatory practices for:

- **TDD** — tests before implementation, no `.skip()`, no coverage-ignore comments
- **Pre-commit quality checks** — format, lint, type-check, and test before every commit
- **SOLID, CLEAN, DRY, DDD, KISS, YAGNI** — software engineering principles
- **Defensive coding** — validate at system boundaries, trust internal code, fail fast
- **Separation of concerns** — layered architecture, inward dependencies, no framework bleed
- **CI quality gates** — CodeQL, SonarCloud, CodeRabbit, Copilot review, all required to pass
- **Multi-agent isolation** — git worktrees for concurrent agent work, one workspace per story
- **Security** — never commit secrets, use environment variables or secret managers
- **BMAD Method** — spec-driven development with planning artifacts before implementation

If a rule in this file conflicts with the org standards, this file takes precedence (as stated in the org AGENTS.md).

### Broodly-Specific Coding Guidelines

#### TypeScript (Expo + React Native)

- **Strict TypeScript** — `strict: true` in all tsconfig files. No `any` types unless interfacing with untyped third-party libraries, and even then prefer `unknown` with type guards.
- **GraphQL types** — Always use generated types from `packages/graphql-types/`. Never hand-write GraphQL response types.
- **Zustand stores** — One store per domain concern (e.g., `useInspectionStore`, `useAuthStore`). Use `immer` middleware for nested state updates. Keep stores thin — server state belongs in TanStack Query, not Zustand.
- **TanStack Query** — All server data fetching goes through TanStack Query with persistent cache. Use query key factories for consistency. Mutations must invalidate relevant queries on success.
- **Platform code** — Platform-specific logic goes in `src/platform/`. Use `.ios.ts`, `.android.ts`, `.web.ts` extensions only when platform behavior genuinely diverges. Prefer cross-platform solutions.
- **Imports** — Use path aliases (`@broodly/ui`, `@/features`, `@/services`) instead of deep relative paths. No barrel files except the explicit `packages/ui/src/index.ts` export.

#### Go (API Server)

- **Workspace structure** — The repo uses Go 1.24 workspace mode with `go.work` at the root. The root `go.mod` defines tooling support for workspace-wide scans (e.g., `govulncheck`); it is not an application module. The `apps/api` module contains the actual API service. Both modules are listed in `go.work`'s `use` directive to form the workspace.
- **Domain-first structure** — Business logic lives in `internal/domain/` with zero infrastructure imports. Services in `internal/service/` orchestrate domain logic. Repositories in `internal/repository/` implement persistence via sqlc.
- **sqlc for all queries** — No hand-written SQL in Go code. All queries defined in `.sql` files and generated via sqlc. Use transactions through the repository layer.
- **Error handling** — Return typed domain errors from services. Map to GraphQL errors in resolvers. Never expose internal error details to clients.
- **gqlgen resolvers** — Keep resolvers thin. Delegate to services immediately. Resolvers handle auth context extraction and response mapping only.
- **Context propagation** — Pass `context.Context` through all layers. Use it for request-scoped values (auth claims, trace IDs) and cancellation. Never store mutable state in context.

#### Monorepo

- **Package boundaries are hard boundaries.** `packages/ui` must not import from `apps/mobile`. `apps/mobile` must not import from `apps/api`. Shared types go in `packages/domain-types` or `packages/graphql-types`.
- **Dependency management** — Use workspace protocol (`workspace:*`) for internal package references. Keep root `package.json` for tooling only — app dependencies belong in their respective `apps/` or `packages/` package.json.

---

## Key Differentiator: Zero-Tap Beeyard

IMPORTANT: Broodly's core differentiator is a zero-tap beeyard experience. Once a beekeeper starts their inspection session, they should NEVER need to tap the phone while in the field.

- Entire multi-hive inspection flow is voice-driven as one continuous session
- User navigates between hives via voice: "next hive", "move to Hive 4", "done with this hive"
- All observations, actions, and photo triggers are voice-commanded
- System announces next hive context via TTS on transition
- UI tapping is available as fallback but NEVER required
- Post-session "Evening Review" provides tap-friendly UI for corrections after leaving the field
- This zero-tap approach is what distinguishes Broodly from every competitor

## Key Rules

1. **Figma MCP flow** — call `get_design_context` + `get_screenshot` before implementing any design, every time
2. **Gluestack UI v3** — use as component foundation, never build custom when a primitive exists
3. **Compound components** — always use full Gluestack patterns (e.g., `<Button><ButtonText>...</ButtonText></Button>`)
4. **Color tokens only** — never hardcode hex colors, use `bg-primary-500`, `text-error-600`, etc.
5. **WCAG 2.1 AA** — all pairings must meet contrast ratios, status is never color-only
6. **48px minimum touch targets** — for all interactive elements (gloved field use)
7. **Shared UI in `packages/ui/`** — feature components in `apps/mobile/src/features/`

---

## Tech Stack Quick Reference

| Layer | Technology |
|---|---|
| Mobile/Web | Expo + React Native + TypeScript |
| Design System | Gluestack UI v3 + NativeWind |
| Styling | Tailwind CSS (via NativeWind) |
| Routing | Expo Router |
| Server State | TanStack React Query (persistent cache) |
| UI State | Zustand |
| GraphQL Client | urql or Apollo Client |
| Backend | Go (chi + gqlgen) |
| Database | PostgreSQL 16 + pgvector |
| Auth | Firebase Authentication (Google + Apple Sign-In only, no passwords) |
| AI/ML | Vertex AI (Embedding 2.0, Gemini) |
| Hosting | Google Cloud Platform (Cloud Run) |
| IaC | Terraform |

### Versions

- **Runtime:** Node.js ≥ 20.19.4 (mobile/packages) · Go 1.24 / toolchain go1.26.6 (API)
- **Framework:** Expo SDK 55 · React Native 0.83 · React 19 · Gluestack UI v3 · NativeWind v4
- **Testing:** Jest with jest-expo preset (mobile) · React Testing Library for Native · `go test ./...` (API)
- **Linting:** ESLint ^10 + Prettier ^3 (root workspace) · `golangci-lint` (Go)
- **Key libraries:** `@gluestack-ui/core` ^3, `nativewind` ^4, `react-native-reanimated` ^4, `go-chi/chi` v5, TypeScript ~5.9.3

### Current Project Structure

```text
apps/
  mobile/              # Expo React Native app (Expo SDK 55, jest-expo)
  api/                 # Go backend (go.mod: github.com/broodly/api, chi router)
packages/
  config/              # Shared ESLint / TypeScript config
  domain-types/        # Shared TypeScript domain types
  graphql-types/       # @graphql-codegen generated types (never edit directly)
  test-utils/          # Shared test helpers
  ui/                  # Shared UI components (note: Gluestack-generated components currently
                       #   live in apps/mobile/components/ui — add react/react-native/gluestack
                       #   deps to this package before moving components here)
```

---

## Local Dev Commands

- Install: `pnpm install`
- Test (JS/TS): `pnpm test`
- Test (Go API): `cd apps/api && go test ./...`
- Lint (JS/TS): `pnpm lint`
- Lint (Go API): `cd apps/api && golangci-lint run`
- Typecheck: `pnpm typecheck`
- Mobile dev: `pnpm --filter mobile start`
- API dev: `cd apps/api && go run ./cmd/server`

### Environment Variables (API server)

These are required when running the Go API server locally; they are not needed for JS/TS
package development or mobile-only work:

- `FIREBASE_PROJECT_ID`: GCP Firebase project ID
- `DATABASE_URL`: PostgreSQL connection string (Cloud SQL proxy for local dev; matches the Cloud Run secret binding)

### Testing Framework

- Mobile runner: Jest with jest-expo preset; React Testing Library (`@testing-library/react-native`)
- API runner: `cd apps/api && go test ./...` with `golangci-lint run`
- Coverage thresholds: defined per-package (see each package's `jest.config.js`; mobile config is in `apps/mobile/package.json`)
- Mutation testing: not configured

### Repo-Specific Overrides

**pnpm workspace** — always run commands from the monorepo root using `pnpm -r` or `pnpm --filter <package>`. Do not `cd` into packages and run `npm` directly.

**Cross-package imports** — use workspace package names (`@broodly/domain-types`, `@broodly/ui`) declared in `package.json` workspaces; never use relative paths across package boundaries.

**Go module** — the API module is `github.com/broodly/api` with toolchain pinned to go1.26.6 for crypto/tls, crypto/x509, net, net/textproto, and encoding/asn1 stdlib security fixes; the `go` directive stays at 1.24.

### Language-Specific Instructions

Applied automatically by Copilot when you open matching file types; other agents should read the matching file before editing that language:

- [TypeScript / TSX](.github/instructions/typescript.instructions.md) — strict config, branded types, DDD/CQRS patterns, React Native (`testID`)
- [JavaScript](.github/instructions/javascript.instructions.md) — style, JSDoc type annotations, error handling
- [Go](.github/instructions/go.instructions.md) — naming, gofmt, slog logging, error wrapping, concurrency, testing

---

## Planning Artifacts

Comprehensive planning documents are in `_bmad-output/planning-artifacts/`:

- `prd.md` — Product Requirements Document (60 FRs, 27 NFRs) — Updated 2026-03-24: added FR12b2, FR21a, FR29a, FR31a, FR46a; updated FR16, FR19a, FR40; removed FR40a
- `ux-design-specification.md` — Full UX spec with design system, user flows, accessibility
- `architecture.md` — Technical architecture with all decisions
- `product-brief-bmad-method-2026-03-15.md` — Vision and target users
- `research/` — Domain and market research documents
