// __dirname is provided by Jest's CommonJS environment at runtime but lacks type definitions
// without @types/node; declare it locally rather than pulling in the full @types/node package.
declare const __dirname: string;

// Use require() for Node built-ins so this file works under Jest's module resolver.
const { readdirSync, readFileSync } = require('fs');
const { join, relative, resolve } = require('path');

/**
 * Reachability guard for the domutils `audit.ignore` entries in
 * pnpm-workspace.yaml (GHSA-42h4-gpjh-8xhf, GHSA-67qx-9g9r-35qr and four
 * Moderate advisories; issue #734).
 *
 * domutils is only reached through css-select, which react-native-svg loads
 * only from its `react-native-svg/css` entry point (SvgCss and friends). The
 * ignores are safe while (a) the lockfile keeps that single dependency chain
 * and (b) no shipped first-party code imports the CSS entry point, css-select
 * or domutils. Tests may import it (see svg-css-selectors.test.tsx).
 * If this test fails, drop the ignores and fix the advisories instead.
 */
const REPO_ROOT: string = resolve(__dirname, '../../..');
const SCAN_ROOTS = ['apps/mobile', 'packages'];
const SKIP_DIRS = new Set([
  'node_modules',
  '__tests__',
  'dist',
  'coverage',
  '.expo',
  'ios',
  'android',
]);
const SOURCE_FILE = /\.(?:[cm]?[jt]s|[jt]sx)$/;
const TEST_FILE = /\.test\.(?:[cm]?[jt]s|[jt]sx)$/;
// Matches the public entry point and deep paths into it
// (react-native-svg/css, react-native-svg/lib/commonjs/css, .../src/css/...).
const FORBIDDEN =
  /['"`](?:react-native-svg(?:\/(?:lib\/[^'"`/]+|src))?\/css|css-select|domutils)(?:\/[^'"`]*)?['"`]/;

function listSourceFiles(dir: string): string[] {
  const out: string[] = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full: string = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) out.push(...listSourceFiles(full));
    } else if (SOURCE_FILE.test(entry.name) && !TEST_FILE.test(entry.name)) {
      out.push(full);
    }
  }
  return out;
}

/**
 * Names of the packages whose `snapshots:` entry in pnpm-lock.yaml depends on
 * `dep`, e.g. dependentsOf('domutils') -> ['css-select'].
 */
function dependentsOf(dep: string): string[] {
  const lines: string[] = readFileSync(resolve(REPO_ROOT, 'pnpm-lock.yaml'), 'utf8').split('\n');
  const start = lines.findIndex((line) => /^snapshots:\s*$/.test(line));
  const found = new Set<string>();
  let current = '';
  for (const line of lines.slice(start + 1)) {
    if (/^\S/.test(line)) break;
    const pkg = /^ {2}'?((?:@[^/@\s]+\/)?[^@\s']+)@/.exec(line);
    if (pkg) {
      current = pkg[1];
      continue;
    }
    if (new RegExp(`^ {6}'?${dep.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&')}'?:`).test(line)) {
      found.add(current);
    }
  }
  return [...found].sort();
}

describe('domutils audit ignores stay unreachable from shipped code', () => {
  it('the lockfile reaches domutils only via react-native-svg -> css-select', () => {
    expect(dependentsOf('domutils')).toEqual(['css-select']);
    expect(dependentsOf('css-select')).toEqual(['react-native-svg']);
  });

  it.each([
    "require('domutils')",
    'require("domutils")',
    'require(`domutils`)',
    'import(`domutils`)',
    "import('css-select')",
    'import(`css-select`)',
    'require(`react-native-svg/css`)',
    "import { SvgCss } from 'react-native-svg/css';",
  ])('the matcher flags %s', (snippet) => {
    expect(FORBIDDEN.test(snippet)).toBe(true);
  });

  it.each([
    "require('react-native-svg')",
    'require(`react-native-svg`)',
    'require(`domutils${x}`)',
  ])('the matcher ignores %s', (snippet) => {
    expect(FORBIDDEN.test(snippet)).toBe(false);
  });

  it('no non-test source imports react-native-svg/css, css-select or domutils', () => {
    const files = SCAN_ROOTS.flatMap((root) => listSourceFiles(resolve(REPO_ROOT, root)));
    expect(files.length).toBeGreaterThan(0);

    const offenders = files
      .filter((file) => FORBIDDEN.test(readFileSync(file, 'utf8')))
      .map((file) => relative(REPO_ROOT, file));
    expect(offenders).toEqual([]);
  });
});
