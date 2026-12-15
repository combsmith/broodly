# UX Patterns

## Navigation Patterns

- All sessions start on the **Happy Context Homepage**
- Two primary CTAs: "View My Apiaries" and "Start Today's Plan"
- Navigation hierarchy: Organization → Apiary → Hive with persistent context labeling
- **App header (right side):** sync status indicator (when applicable), Live Mode EQ icon, notification bell icon with badge — visible on every authenticated screen
- Bottom navigation bar for top-level destinations (including Settings)
- Bottom sheets for quick confirmations; full modals only for irreversible operations
- Planning uses per-apiary accordion patterns


## Emotional Design & Tone

- Tone is calm, supportive, recovery-oriented — never punitive
- Language: "Nice work" not "Task complete"; "Here's what matters now" not "You missed inspections"
- Reduce fear before introducing complexity
- Warnings are constructive, recovery-oriented, with clear next steps
- Error messages always include a recovery path
- Progress signals (ColonyImprovementSignal) reinforce user competence


## Accessibility Requirements

- IMPORTANT: WCAG 2.1 AA compliance baseline
- All custom components must expose appropriate ARIA roles and labels
- Health cards announce: hive name, status level, next action date as single accessible description
- Recommendation cards announce: action, confidence, rationale in reading order
- Voice button announces state: "Voice input. Double tap to start recording"
- Warning indicators announce content when focused (no tap required)
- Did It / Ignore buttons include context: "Mark 'Add super to Hive 3' as done" not just "Did It"
- Respect `prefers-reduced-motion`: disable pulsing/waveform animations, use static alternatives
- Visible focus indicators on all interactive elements


## Offline & Sync Patterns

- Cache-first reads via TanStack Query persistent cache
- No offline writes in MVP — mutations require connectivity
- Offline indicator: Sky Blue banner with cloud-offline icon
- Staleness escalation: <24h subtle badge → 24-72h amber warning → >72h red banner with conservative defaults
- Image upload failure: queue locally with "will upload when online" label
- Session interruption: auto-save locally, offer "Resume inspection?" on relaunch
