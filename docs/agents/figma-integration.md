# Figma Integration

**Figma Design File:** https://www.figma.com/design/pL2D8Cvu6XdrI9NBREr3nE/Broodly

## Figma MCP Integration Rules

These rules define how to translate Figma inputs into code for this project and must be followed for every Figma-driven change.

### Required Flow (do not skip)

1. Run `get_design_context` first to fetch the structured representation for the exact node(s)
2. If the response is too large or truncated, run `get_metadata` to get the high-level node map, then re-fetch only the required node(s) with `get_design_context`
3. Run `get_screenshot` for a visual reference of the node variant being implemented
4. Only after you have both `get_design_context` and `get_screenshot`, download any assets needed and start implementation
5. Translate the output (usually React + Tailwind) into Broodly's conventions: Expo + React Native + Gluestack UI v3 + NativeWind
6. Validate against Figma for 1:1 look and behavior before marking complete

### Implementation Rules

- Treat Figma MCP output (React + Tailwind) as a representation of design and behavior, not as final code style
- Translate Tailwind utility classes into NativeWind classes using the Broodly design token system
- Reuse existing components from `packages/ui/` and Gluestack UI v3 instead of duplicating functionality
- Use the project's color tokens, typography scale, and spacing tokens consistently
- Respect existing routing (Expo Router), state management (Zustand + TanStack Query), and data-fetch patterns
- Strive for 1:1 visual parity with the Figma design
- Validate the final UI against the Figma screenshot for both look and behavior


## Asset Handling

- IMPORTANT: If the Figma MCP server returns a localhost source for an image or SVG, use that source directly
- IMPORTANT: DO NOT import/add new icon packages — all assets should be in the Figma payload
- IMPORTANT: DO NOT use or create placeholders if a localhost source is provided
- Store downloaded assets in `apps/mobile/assets/`
- Inspection media uploads go to Google Cloud Storage (`broodly-media-{env}`)
- Compress before upload: HEIC/WebP for images, opus for audio
