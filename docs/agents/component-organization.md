# Component Organization

## Directory Structure (Planned)

```
broodly/
├── apps/
│   ├── mobile/                     # Expo app (iOS, Android, Web)
│   │   ├── app/                    # Expo Router screens
│   │   ├── src/features/           # Feature modules (inspection, recommendations, planning)
│   │   ├── src/services/           # GraphQL client, media upload
│   │   ├── src/store/              # Zustand stores, TanStack Query cache
│   │   └── src/platform/           # Platform-aware components
│   └── api/                        # Go GraphQL API service
│       ├── graph/schema/           # GraphQL schema files (.graphql)
│       ├── internal/domain/        # Domain types and business logic
│       ├── internal/service/       # Application services
│       └── internal/repository/    # sqlc queries
├── packages/
│   ├── ui/                         # Shared UI component library
│   ├── graphql-types/              # Generated TypeScript types
│   ├── domain-types/               # Shared constants
│   └── config/                     # Shared configuration
└── infra/
    └── terraform/                  # IaC for GCP resources
```

## Component Rules

- IMPORTANT: All shared UI components go in `packages/ui/`
- Feature-specific components go in `apps/mobile/src/features/<feature>/components/`
- Screen components go in `apps/mobile/app/` (Expo Router file-based routing)
- Build all custom components on top of Gluestack UI v3 tokens and primitives
- Component file structure: `ComponentName/index.tsx`, `ComponentName.test.tsx`
- Export all shared components from `packages/ui/src/index.ts`
- Use PascalCase for component names and files
