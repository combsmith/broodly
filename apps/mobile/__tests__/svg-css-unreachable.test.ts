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
 * ignores are safe while no shipped code imports that entry point or
 * css-select itself. Tests may import it (see svg-css-selectors.test.tsx).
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
const SOURCE_FILE = /\.(?:[cm]?js|jsx|ts|tsx)$/;
const TEST_FILE = /\.test\.(?:[cm]?js|jsx|ts|tsx)$/;
const FORBIDDEN = /['"](?:react-native-svg\/css|css-select|domutils)(?:\/[^'"]*)?['"]/;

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

describe('domutils audit ignores stay unreachable from shipped code', () => {
  it('no non-test source imports react-native-svg/css, css-select or domutils', () => {
    const files = SCAN_ROOTS.flatMap((root) => listSourceFiles(resolve(REPO_ROOT, root)));
    expect(files.length).toBeGreaterThan(0);

    const offenders = files
      .filter((file) => FORBIDDEN.test(readFileSync(file, 'utf8')))
      .map((file) => relative(REPO_ROOT, file));
    expect(offenders).toEqual([]);
  });
});
