// __dirname is provided by Jest's CommonJS environment at runtime but lacks type definitions
// without @types/node; declare it locally rather than pulling in the full @types/node package.
declare const __dirname: string;

// Use require() for Node built-ins so this file works under Jest's module resolver.
const { readFileSync } = require('fs');
const { resolve } = require('path');

// Repo root, resolved from apps/mobile/__tests__.
const REPO_ROOT: string = resolve(__dirname, '../../..');

/**
 * Extract the bare package name from a pnpm override key.
 * Override keys may carry a version selector, e.g.
 *   "@tootallnate/once@<3.0.1" -> "@tootallnate/once"
 *   "lodash@>=4.0.0 <=4.17.23" -> "lodash"
 *   "@babel/core"              -> "@babel/core"
 */
function overrideKeyToPackageName(rawKey: string): string {
  const key = rawKey.trim().replace(/^['"]|['"]$/g, '');
  // For scoped packages the separating '@' is the one after index 0.
  const searchFrom = key.startsWith('@') ? 1 : 0;
  const at = key.indexOf('@', searchFrom);
  return at === -1 ? key : key.slice(0, at);
}

/** Parse the `overrides:` block of pnpm-workspace.yaml into a set of package names. */
function parseOverridePackages(): Set<string> {
  const text = readFileSync(resolve(REPO_ROOT, 'pnpm-workspace.yaml'), 'utf8');
  const lines = text.split('\n');
  const packages = new Set<string>();

  let inOverrides = false;
  for (const line of lines) {
    if (/^overrides:\s*$/.test(line)) {
      inOverrides = true;
      continue;
    }
    if (inOverrides) {
      if (line.trim() === '') continue;

      const trimmed = line.trim();
      if (trimmed.startsWith('#')) continue;

      // Block ends at the next top-level (non-indented, non-empty) key.
      if (trimmed !== '' && !/^\s/.test(line)) break;

      let key: string;
      if (trimmed.startsWith("'") || trimmed.startsWith('"')) {
        const quote = trimmed[0];
        const endQuoteIndex = trimmed.indexOf(quote, 1);
        if (endQuoteIndex === -1) continue;
        key = trimmed.slice(1, endQuoteIndex);
      } else {
        const colonIndex = trimmed.indexOf(':');
        if (colonIndex === -1) continue;
        key = trimmed.slice(0, colonIndex);
      }
      packages.add(overrideKeyToPackageName(key));
    }
  }
  return packages;
}

/** Parse the npm ecosystem `ignore:` list of .github/dependabot.yml into a set of package names. */
function parseIgnoredPackages(): Set<string> {
  const text = readFileSync(resolve(REPO_ROOT, '.github/dependabot.yml'), 'utf8');
  const packages = new Set<string>();

  // Scope parsing to the npm ecosystem block to avoid false matches from
  // gomod, terraform, or other ecosystems that may have their own ignore lists.
  const npmIndex = text.indexOf('package-ecosystem: "npm"');
  if (npmIndex === -1) return packages;

  const nextEcosystemIndex = text.indexOf('- package-ecosystem:', npmIndex + 24);
  const npmBlock = nextEcosystemIndex === -1
    ? text.slice(npmIndex)
    : text.slice(npmIndex, nextEcosystemIndex);

  const re = /^[ \t]*-[ \t]+dependency-name:[ \t]*(['"]?)([^'"\n]+?)\1[ \t]*(?:#.*)?$/gm;
  let match: RegExpExecArray | null;
  while ((match = re.exec(npmBlock)) !== null) {
    packages.add(match[2].trim());
  }
  return packages;
}

/** Parse ignore entries that carry a `versions:` scope into name -> normalized ranges. */
function parseIgnoredVersionScopes(): Map<string, string[]> {
  const text = readFileSync(resolve(REPO_ROOT, '.github/dependabot.yml'), 'utf8');
  const scopes = new Map<string, string[]>();
  const re = /^[ \t]*-[ \t]+dependency-name:[ \t]*['"]?([^'"\n]+?)['"]?[ \t]*\n((?:[ \t]+(?:versions:|-[ \t]+['"][^\n]*)\n?)*)/gm;
  let match: RegExpExecArray | null;
  while ((match = re.exec(text)) !== null) {
    const ranges = [...match[2].matchAll(/-[ \t]+['"]([^'"\n]+)['"]/g)].map((m) => m[1]);
    if (ranges.length > 0) scopes.set(match[1].trim(), ranges);
  }
  return scopes;
}

/** Parse range-scoped overrides (e.g. "glob@>=9.0.0 <14.0.2": '>=14.0.2') into name -> override value. */
function parseOverrideTargets(): Map<string, string> {
  const text = readFileSync(resolve(REPO_ROOT, 'pnpm-workspace.yaml'), 'utf8');
  const ranges = new Map<string, string>();
  for (const m of text.matchAll(/^[ \t]+['"]([^'"\n]+)['"]:[ \t]*['"]([^'"\n]+)['"]/gm)) {
    const key = m[1];
    const at = key.indexOf('@', key.startsWith('@') ? 1 : 0);
    if (at !== -1) ranges.set(key.slice(0, at), m[2]);
  }
  return ranges;
}

describe('Dependabot ignore list stays in sync with pnpm overrides', () => {
  let overridePackages: Set<string>;
  let ignoredPackages: Set<string>;

  beforeAll(() => {
    overridePackages = parseOverridePackages();
    ignoredPackages = parseIgnoredPackages();
  });

  it('parses a non-empty override set', () => {
    expect(overridePackages.size).toBeGreaterThan(0);
  });

  it('ignores every override-remediated dependency in dependabot.yml', () => {
    // Dependabot cannot process pnpm overrides, so every override-pinned
    // dependency must be ignored or its security-update job fails
    // (security_update_not_possible / all_versions_ignored).
    // NOTE: This test compares package names only; version ranges are not validated.
    // Manually verify that override minimum versions stay at or above patched advisory thresholds.
    const missing = [...overridePackages].filter((p) => !ignoredPackages.has(p)).sort();
    expect(missing).toEqual([]);
  });

  it('has no stale ignore entries without a matching override', () => {
    const extra = [...ignoredPackages].filter((p) => !overridePackages.has(p)).sort();
    expect(extra).toEqual([]);
  });

  it('ignores glob and minimatch override targets as candidate versions', () => {
    // Dependabot applies `versions` to candidate target releases. The ignore must
    // therefore cover the override target (e.g. glob@14.0.2), while candidates
    // for versions the overrides do not cover (e.g. glob@7.2.3 and
    // minimatch@3.1.5 via test-exclude) stay eligible.
    const overrideTargets = parseOverrideTargets();
    const scopes = parseIgnoredVersionScopes();
    const parse = (v: string): number[] => v.split('.').map((n) => parseInt(n, 10));
    const gte = (a: string, b: string): boolean => {
      const [x, y] = [parse(a), parse(b)];
      for (let i = 0; i < 3; i++) {
        if (x[i] !== y[i]) return x[i] > y[i];
      }
      return true;
    };
    const ignores = (ranges: string[], candidate: string): boolean =>
      ranges.some((r) => {
        const m = /^>=\s*(\d+\.\d+\.\d+)$/.exec(r.trim());
        if (m === null) throw new Error(`Unsupported Dependabot version range: ${r}`);
        return gte(candidate, m[1]);
      });
    const cases: Record<string, string> = { glob: '7.2.3', minimatch: '3.1.5' };
    for (const [name, currentVersion] of Object.entries(cases)) {
      const value = overrideTargets.get(name);
      expect(value).toBeDefined();
      // Override value looks like ">=14.0.2"; that version is the target.
      const target = /^>=\s*(\d+\.\d+\.\d+)$/.exec((value as string).trim())?.[1];
      expect(target).toBeDefined();
      const ranges = scopes.get(name) ?? [];
      expect(ignores(ranges, target as string)).toBe(true);
      expect(ignores(ranges, currentVersion)).toBe(false);
    }
  });
});

/** Read the floor of an unscoped override such as `node-forge: '>=1.4.3'`. */
function parseOverrideFloor(name: string): string | undefined {
  const lines: string[] = readFileSync(resolve(REPO_ROOT, 'pnpm-workspace.yaml'), 'utf8').split('\n');
  const start = lines.findIndex((line) => /^overrides:\s*$/.test(line));
  if (start === -1) return undefined;
  const escaped = name.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&');
  // Anchored to end of value: prerelease/build suffixes (e.g. "1.4.3-rc.1") do not
  // match, so the floor is reported as undefined instead of being truncated to 1.4.3.
  const re = new RegExp(`^[ \\t]+['"]?${escaped}['"]?:[ \\t]*['"]?>=\\s*(\\d+\\.\\d+\\.\\d+)['"]?[ \\t]*(?:#.*)?$`);
  // Scan only the overrides: block; it ends at the next column-zero key.
  for (const line of lines.slice(start + 1)) {
    if (/^\S/.test(line) && !line.startsWith('#')) break;
    const match = re.exec(line);
    if (match) return match[1];
  }
  return undefined;
}

/** Collect every resolved version of `name` recorded in pnpm-lock.yaml. */
function parseLockfileVersions(name: string): string[] {
  const text = readFileSync(resolve(REPO_ROOT, 'pnpm-lock.yaml'), 'utf8');
  const escaped = name.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&');
  const re = new RegExp(`^[ \\t]+['"]?${escaped}@(\\d+\\.\\d+\\.\\d+(?:-[0-9A-Za-z.-]+)?)(?:\\([^'"\\n]*\\))*['"]?:`, 'gm');
  return [...new Set([...text.matchAll(re)].map((m) => m[1]))];
}

function semverGte(a: string, b: string): boolean {
  const [x, y] = [a, b].map((v) => v.split('-')[0].split('.').map((n) => parseInt(n, 10)));
  for (let i = 0; i < 3; i++) {
    if (x[i] !== y[i]) return x[i] > y[i];
  }
  // Same core version: a prerelease (e.g. 1.4.3-rc.1) sorts below the release.
  return !(a.includes('-') && !b.includes('-'));
}

describe('Override-remediated dependencies resolve to patched versions', () => {
  // These packages are in Dependabot's ignore list, so an open advisory whose
  // patch sits above the override floor makes the Dependabot security job fail
  // with `all_versions_ignored` (issue #659). The override floor and the
  // lockfile must both clear the first patched version.
  const patchedFloors: Record<string, string> = {
    // GHSA-6cv4-p8m7-4r25, GHSA-w4xr-hqv8-ch44, GHSA-6889-vf6x-f3g5, GHSA-j8rw-jp99-435v,
    // the 2026-12-27..30 batch (e.g. GHSA-9qhm-wq3j-j774, GHSA-6jp5-wpxx-g65c, fixed
    // in 1.5.0) and GHSA-v6p7-jm4p-3j8h, GHSA-j6v4-636h-2898 (fixed in 1.7.0)
    'node-forge': '1.7.0',
    // GHSA-rx28-c24h-x234, GHSA-w7p6-25gg-jppr, GHSA-8862-65x6-997w, GHSA-25qv-j4h4-x525
    ws: '8.23.4',
    // GHSA-6jwq-xf8q-xcwh (< 5.0.13); minimatch >= 11.0.22 also declares ^5.1.6
    'brace-expansion': '5.1.6',
    // GHSA-67xj-gfww-g738 (issue #734)
    'postcss-selector-parser': '7.1.8',
  };

  for (const [name, patched] of Object.entries(patchedFloors)) {
    it(`${name} override floor is at or above ${patched}`, () => {
      const floor = parseOverrideFloor(name);
      expect(floor).toBeDefined();
      if (floor !== undefined) {
        expect(semverGte(floor, patched)).toBe(true);
      }
    });

    it(`${name} lockfile resolves only versions at or above ${patched}`, () => {
      const versions = parseLockfileVersions(name);
      expect(versions.length).toBeGreaterThan(0);
      expect(versions.filter((v) => !semverGte(v, patched))).toEqual([]);
    });
  }

  // css-what is overridden with a version-scoped key ('css-what@<8.1.0'), which
  // parseOverrideFloor does not read, so only the lockfile resolution is checked.
  // GHSA-4x64-245j-54h4, GHSA-2xp8-p559-r942, GHSA-9j36-46c5-8qff (issue #711)
  it('css-what lockfile resolves only versions at or above 8.1.0', () => {
    const versions = parseLockfileVersions('css-what');
    expect(versions.length).toBeGreaterThan(0);
    expect(versions.filter((v) => !semverGte(v, '8.1.0'))).toEqual([]);
  });

  // parse5 is overridden with a version-scoped key ('parse5@>=7.0.0 <8.1.1'),
  // so only the lockfile resolution is checked. GHSA-wp8c-jm64-5g84
  it('parse5 lockfile resolves only versions at or above 8.1.1', () => {
    const versions = parseLockfileVersions('parse5');
    expect(versions.length).toBeGreaterThan(0);
    // The override targets versions in [7.0.0, 8.1.1); no such versions should
    // appear in the final lockfile (they're upgraded to >=8.1.1). Versions outside
    // that range are unaffected by this override.
    const inVulnerableRange = versions.filter((v) => {
      const gte7 = semverGte(v, '7.0.0');
      const lt8_1_1 = !semverGte(v, '8.1.1');
      return gte7 && lt8_1_1;
    });
    expect(inVulnerableRange).toEqual([]);
  });

  // @xmldom/xmldom is overridden per release line ('@xmldom/xmldom@<0.9.0' and
  // '@xmldom/xmldom@>=0.9.0'; issue #744), so only the lockfile resolution is checked.
  // Every advisory affecting 0.8 is fixed by 0.8.15 (e.g. GHSA-c7q8-3ch8-vqpv,
  // GHSA-27p8-2357-5qqv, GHSA-x4fp-j954-r2f4) and every advisory affecting 0.9
  // by 0.9.12 (e.g. GHSA-jxjr-3g7g-3944, GHSA-3px3-54cx-rmw9, GHSA-6mj3-qw4j-hgrw).
  it('@xmldom/xmldom lockfile resolves only versions at or above its line floor', () => {
    const versions = parseLockfileVersions('@xmldom/xmldom');
    expect(versions.length).toBeGreaterThan(0);
    const unpatched = versions.filter((v) =>
      semverGte(v, '0.9.0') ? !semverGte(v, '0.9.12') : !semverGte(v, '0.8.15'),
    );
    expect(unpatched).toEqual([]);
  });
});
