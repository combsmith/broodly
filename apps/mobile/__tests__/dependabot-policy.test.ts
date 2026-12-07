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

/**
 * Map each `updates` entry's `package-ecosystem` to its open-pull-requests-limit values.
 * Entries are split at the top-level list items under `updates:`, so the result does not
 * depend on the order of keys inside an entry.
 */
function parseEcosystemLimits(): Map<string, Array<number | undefined>> {
  const text: string = readFileSync(resolve(REPO_ROOT, '.github/dependabot.yml'), 'utf8');
  const lines: string[] = text.split(/\r?\n/);
  const start = lines.findIndex((l) => /^updates:\s*$/.test(l));
  const limits = new Map<string, Array<number | undefined>>();
  if (start === -1) return limits;

  const entries: string[][] = [];
  let itemIndent: number | undefined;
  for (const line of lines.slice(start + 1)) {
    if (/^\S/.test(line)) break; // next top-level key ends `updates`
    const item = /^([ \t]*)-[ \t]+/.exec(line);
    if (item && (itemIndent === undefined || item[1].length === itemIndent)) {
      itemIndent = item[1].length;
      entries.push([line.replace(/^([ \t]*)-/, '$1 ')]);
    } else if (entries.length > 0) {
      entries[entries.length - 1].push(line);
    }
  }

  const keyIndent = (itemIndent ?? 0) + 2;
  const keyRe = (name: string): RegExp =>
    new RegExp(`^ {${keyIndent}}${name}:[ \\t]*['"]?([^'"\\s#]+)`);
  for (const entry of entries) {
    const ecosystem = entry.map((l) => keyRe('package-ecosystem').exec(l)?.[1]).find(Boolean);
    if (ecosystem === undefined) continue;
    const raw = entry.map((l) => keyRe('open-pull-requests-limit').exec(l)?.[1]).find(Boolean);
    const limit = raw === undefined ? undefined : parseInt(raw, 10);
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
