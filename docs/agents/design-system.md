# Design System

## Design System Foundation: Gluestack UI v3

- IMPORTANT: Use Gluestack UI v3 as the component foundation for all standard UI elements
- Gluestack is built on NativeWind and Tailwind CSS primitives
- Components are installed via `npx gluestack-ui add <component>` into `components/ui/`
- Styling uses `tva()` (Tailwind Variant Authority) with `data-*` attribute state styling
- Parent-child variant inheritance via `withStyleContext()` / `useStyleContext()`
- Only build custom components where no Gluestack primitive satisfies a domain-specific need

### Gluestack Component Compound Pattern

IMPORTANT: Gluestack uses compound components. Always use the full pattern:
- `<Button><ButtonText>Label</ButtonText><ButtonIcon as={Icon} /></Button>`
- `<Alert><AlertIcon as={Icon} /><AlertText>Message</AlertText></Alert>`
- `<Badge><BadgeText>Label</BadgeText><BadgeIcon as={Icon} /></Badge>`
- `<Input><InputSlot><InputIcon as={Icon} /></InputSlot><InputField placeholder="..." /></Input>`
- `<Accordion><AccordionItem><AccordionHeader><AccordionTrigger><AccordionTitleText>...</AccordionTitleText><AccordionIcon /></AccordionTrigger></AccordionHeader><AccordionContent>...</AccordionContent></AccordionItem></Accordion>`

### Variant Dimensions (tva)

- **action**: `primary | secondary | positive | negative | default` (Button); `error | warning | success | info | muted` (Alert, Badge, Toast)
- **variant**: `solid | outline | link` (Button); `solid | outline` (Alert, Badge); `elevated | outline | ghost | filled` (Card)
- **size**: Component-specific scales (Button: `xs|sm|md|lg|xl`, Input: `sm|md|lg|xl`, Modal: `xs|sm|md|lg|full`)


## Color Token System (Gluestack v3 Convention)

IMPORTANT: Never hardcode hex colors. Always use Gluestack design tokens.

Token format: `--color-{category}-{shade}` with shades `0, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950`.
Stored as RGB triplets in `config.ts` via NativeWind `vars()`. Usage in NativeWind: `bg-primary-500`, `text-error-600`.

### Color Categories (10 semantic scales)

| Category | Role | 500 Value (Key) | Tailwind Usage |
|---|---|---|---|
| `primary` | Honey Amber | `#D4880F` | `bg-primary-500`, `text-primary-600` |
| `secondary` | Pollen Gold | `#E8B931` | `bg-secondary-500`, milestone celebrations |
| `success` | Leaf Green | `#2D7A3A` | `bg-success-500`, healthy state |
| `warning` | Dark Amber | `#B8720A` | `bg-warning-500`, risk indicators |
| `error` | Deep Rust Red | `#A63D2F` | `bg-error-500`, critical alerts |
| `info` | Sky Blue | `#4A90C4` | `bg-info-500`, offline banners |
| `typography` | Text | `#6B7280` (500) `#2C2C2C` (800) | `text-typography-800` (primary), `text-typography-500` (muted) |
| `background` | Warm Wax | `#FDF6E8` (50) `#FAFAF7` (100) | `bg-background-50` (surface), `bg-background-0` (white) |
| `outline` | Borders | `#E5E7EB` (200) | `border-outline-200`, `border-outline-300` |

### Semantic Background Tokens

- `bg-background-error` (#FEE2E2) — error state backgrounds
- `bg-background-warning` (#FFF3E0) — warning state backgrounds
- `bg-background-success` (#E8F5E9) — success state backgrounds
- `bg-background-info` (#E3F2FD) — info state backgrounds
- `bg-background-muted` (#F3F4F6) — muted/disabled backgrounds

### Contrast Requirements

- IMPORTANT: All pairings must meet WCAG 2.1 AA contrast ratios (4.5:1 normal text, 3:1 large text)
- High-risk pairings to validate: primary-500 on background-50, typography-500 on background-50, secondary-500 on background-100
- Status is NEVER color-only; always pair with icons, labels, and text


## Typography — Gluestack Heading & Text

System fonts only. Use Gluestack `<Heading>` and `<Text>` components with `size` prop.

| Component | Size Prop | Rendered Size | Weight | Semantic | Usage |
|---|---|---|---|---|---|
| `<Heading>` | `5xl` | 48px | 800 | h1 | Hero, splash |
| `<Heading>` | `3xl` | 30px | 700 | h1 | Screen titles |
| `<Heading>` | `2xl` | 24px | 700 | h2 | Section headers |
| `<Heading>` | `xl` | 20px | 600 | h3 | Card titles |
| `<Heading>` | `lg` | 18px | 600 | h4 | Subsections, modal titles |
| `<Text>` | `md` | 16px | 400 | — | Body copy, guidance (field default) |
| `<Text>` | `sm` | 14px | 400 | — | Secondary descriptions, labels |
| `<Text>` | `xs` | 12px | 500 | — | Metadata, timestamps (minimum size) |
| Custom | `font-mono text-xl` | 20px mono | 500 | — | Telemetry KPIs, numeric displays |

- IMPORTANT: Minimum body text is 16px (`<Text size="md">`). No text smaller than 12px (`<Text size="xs">`).
- Field-use screens default to `size="md"` or larger
- Typeface: system sans-serif (San Francisco / Roboto). Monospace for data displays.


## Spacing & Layout

- IMPORTANT: Use 8px base spacing system with consistent token increments (8, 16, 24, 32, 40, 48, 56...)
- Minimum touch target: 48x48px for all interactive elements (gloved field use)
- Primary actions during inspection: 56x48px minimum
- Minimum spacing between adjacent touch targets: 8px
- Voice microphone button: 56x56px minimum

### Layout Principles

- Context before controls: hive status and recommendation appear before secondary actions
- One decision at a time during inspection flow
- Progressive reveal: advanced details appear on demand, not by default
- Summary-before-detail at all interaction points

### Shape Language

- Rounded rectangles for primary interaction surfaces
- Hex-derived micro-shapes in badges, confidence chips, and section headers (subtle, premium, not playful)


## Responsive Breakpoints

- Mobile (primary): 320px–767px — single-column, sticky primary actions, bottom navigation
- Tablet (secondary): 768px–1023px — split-pane layouts, expanded accordions
- Desktop (secondary): 1024px+ — multi-column dashboards, persistent side navigation


## Status Semantics → Gluestack Action Mapping

IMPORTANT: Standardize these four status levels across ALL cards and indicators:

| Broodly Status | Gluestack Action | Color Token | Badge | Alert |
|---|---|---|---|---|
| `healthy` | `success` | `success-500` | `<Badge action="success">` | `<Alert action="success">` |
| `attention` | `warning` (outline) | `warning-300` | `<Badge action="warning" variant="outline">` | `<Alert action="warning">` |
| `warning` | `warning` (solid) | `warning-500` | `<Badge action="warning">` | `<Alert action="warning">` |
| `critical` | `error` | `error-500` | `<Badge action="error">` | `<Alert action="error">` |

- Warnings are ALWAYS non-blocking inline indicators (use `<Alert>` not `<AlertDialog>`)
- Status ALWAYS includes icon + text + color (never color alone)
- Offline state uses `<Alert action="info">`


## Custom Domain Components → Gluestack Base Mapping

Each custom component is built on Gluestack v3 primitives using `tva()` for variants.

| Broodly Component | Gluestack Base | tva() Variants | Key Sub-components |
|---|---|---|---|
| **RecommendationCard** | `Card` (elevated) | confidence: high\|medium\|low | Heading, Text, Progress, Button, Badge, Alert |
| **HiveHealthCard** | `Card` (elevated) | status: healthy\|attention\|warning\|critical | Heading, Text, Badge, Progress, HStack |
| **ApiaryHealthCard** | `Card` (elevated) | status: healthy\|attention\|warning\|critical | Heading, Text, Badge, HStack |
| **HomepageContextCard** | `Card` (filled) | type: weather\|bloom\|seasonal | Heading, Text, Icon |
| **VoiceLogCapture** | `Box` + `Fab` | state: idle\|listening\|processing\|confirm | Fab (mic icon), Text, Button, Input |
| **InspectionImageCapture** | `Box` + `Pressable` | — | Image, Spinner, Text |
| **ImageAnalysisResultCard** | `Card` (elevated) | confidence: high\|medium\|low | Heading, Text, Badge, Progress, Alert |
| **SkillProgressionCard** | `Card` (outline) | level: newbie\|amateur\|sideliner | Heading, Text, Progress, Badge |
| **ActionableNotificationCard** | `Card` (outline) | action: success\|warning\|error\|info | Heading, Text, Badge, Button |
| **ApiaryAccordionQueue** | `Accordion` | — | AccordionItem, AccordionTrigger, Badge |
| **ScopeConfirmationSheet** | `Actionsheet` | — | ActionsheetContent, Heading, Text, Button |
| **HiveWarningIndicator** | `Alert` (outline) | action: warning\|error | AlertIcon, AlertText |
| **OnDemandActionPlanPanel** | `Accordion` (single) | — | AccordionTrigger, AccordionContent, Card |
| **NotificationCenter** | `Drawer` | — | DrawerContent, VStack, Heading, Divider |
| **SeasonalPlanningCalendar** | `Box` + `Grid` | — | Pressable, Text, Badge |
| **MilestoneAchievementToast** | `Toast` (accent) | — | ToastTitle, ToastDescription |

### Key Rules

- IMPORTANT: Every recommendation must include: action + rationale + confidence + fallback
- Visual hierarchy on RecommendationCard: action (Heading xl) → rationale (Text sm) → confidence (Progress) → fallback (Alert warning)
- ColonyImprovementSignal uses `<Progress>` with `success-500` fill
- Homepage cards are `<Card variant="filled">` with semantic background colors
- Health cards use shared `HealthStatusCardBase` tva() with status variant

IMPORTANT: Distinguish actionable cards from informational cards:
- Actionable cards (tappable, navigate somewhere): primary-500 left border + chevron + hover state. Use Card variant='outline' with left border override.
- Informational cards (display only): no left border, no chevron, no hover. Use Card variant='filled'.
- This distinction is critical for field usability — users must instantly know what requires action vs what is context.


## Button Hierarchy (Gluestack tva)

- **Primary:** `<Button action="primary" variant="solid" size="xl">` — single most important action per viewport section (Start Inspection, Start Today's Plan). IMPORTANT: the default `ButtonText` on solid primary is white (`text-typography-0`) on primary-500 (#D4880F), about 2.7:1 — below WCAG AA. Override with a dark label (e.g. `<ButtonText className="text-typography-950">`) and verify the pairing reaches 4.5:1 before shipping.
- **Secondary:** `<Button action="primary" variant="outline">` — supportive options (View My Apiaries, Show Details)
- **Tertiary:** `<Button action="secondary" variant="link">` — low-risk utility (Ignore, Not now, Collapse)
- **Positive:** `<Button action="positive" variant="solid">` — confirmations (Did It, Confirm)
- **Negative:** `<Button action="negative" variant="solid">` — destructive/alert actions (Report Issue)
- Voice capture: `<Fab size="lg">` with `<FabIcon>` — 56px mic button on inspection/logging screens
- Field use: `size="xl"` (48px height) for primary actions. Voice Fab: 56px.


## Icon Conventions

- **Edit actions:** ALWAYS use a pencil icon instead of the word "Edit". Apply consistently across all edit triggers (inline edits, edit buttons, record editing, transcript correction). Pair with accessible label "Edit [item name]" for screen readers.
- **Live Mode:** Use an EQ Gradient icon (5 vertical equalizer bars in amber gradient — Pollen Gold edges, Primary Amber center, Deep Amber outer) for all Live Mode entry points. Bars animate when active; static when idle. Respects `prefers-reduced-motion`.
