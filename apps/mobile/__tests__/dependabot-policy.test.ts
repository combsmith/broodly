// __dirname is provided by Jest's CommonJS environment at runtime but lacks type definitions
// without @types/node; declare it locally rather than pulling in the full @types/node package.
declare const __dirname: string;

// Use require() for Node built-ins so this file works under Jest's module resolver.
const { readFileSync } = require('fs');
const { resolve } = require('path');

const REPO_ROOT: string = resolve(__dirname, '../../..');

// Org standard: https://github.com/combsmith/.github/blob/main/standards/dependabot-policy.md#policy
// Application ecosystems are security-only: version-update PRs are suppressed with
// `open-pull-requests-limit: 0` (security updates bypass this limit).
const APPLICATION_ECOSYSTEMS = ['npm', 'gomod', 'pip', 'cargo', 'terraform'];

/** Map each `package-ecosystem` entry in dependabot.yml to its open-pull-requests-limit values. */
function parseEcosystemLimits(): Map<string, Array<number | undefined>> {
  const text: string = readFileSync(resolve(REPO_ROOT, '.github/dependabot.yml'), 'utf8');
  const limits = new Map<string, Array<number | undefined>>();
  const blocks = text.split(/^[ \t]*-[ \t]+package-ecosystem:/m).slice(1);
  for (const block of blocks) {
    const ecosystem = /^[ \t]*['"]?([^'"\s]+)['"]?/.exec(block)?.[1];
    if (ecosystem === undefined) continue;
    const limitMatch = /^[ \t]+open-pull-requests-limit:[ \t]*(\d+)/m.exec(block);
    const limit = limitMatch ? parseInt(limitMatch[1], 10) : undefined;
    limits.set(ecosystem, [...(limits.get(ecosystem) ?? []), limit]);
  }
  return limits;
}

describe('Dependabot security-only policy', () => {
  const limits = parseEcosystemLimits();

  it('parses at least one application ecosystem', () => {
    expect(APPLICATION_ECOSYSTEMS.some((e) => limits.has(e))).toBe(true);
  });

  for (const ecosystem of APPLICATION_ECOSYSTEMS) {
    it(`${ecosystem} entries (if present) set open-pull-requests-limit: 0`, () => {
      for (const limit of limits.get(ecosystem) ?? []) {
        expect(limit).toBe(0);
      }
    });
  }
});
