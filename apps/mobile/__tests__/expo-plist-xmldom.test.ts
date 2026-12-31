// __dirname is provided by Jest's CommonJS environment at runtime but lacks type definitions
// without @types/node; declare it locally rather than pulling in the full @types/node package.
declare const __dirname: string;

// Use require() for Node built-ins so this file works under Jest's module resolver.
const { readFileSync } = require('fs');
const { dirname, resolve } = require('path');

// Jest's NodeRequire typing (without @types/node) omits require.resolve; type the part used here.
const resolveModule = (
  require as unknown as { resolve: (id: string, options?: { paths?: string[] }) => string }
).resolve;

/**
 * Guards `expo prebuild` against the @xmldom/xmldom override (issue #744).
 *
 * Every @xmldom/xmldom consumer in the tree (@expo/plist, all releases through
 * 0.11.x, and plist 3.x via xcode -> simple-plist) declares ^0.8 and calls
 * `parseFromString(xml)` without a mimeType. xmldom 0.9 rejects that call, so
 * forcing 0.9 onto them breaks prebuild at `withIosInfoPlistBaseMod`.
 * pnpm-workspace.yaml therefore keeps ^0.8 consumers on the patched 0.8 line.
 * The patched-floor check lives in dependabot-overrides-sync.test.ts.
 */
const REPO_ROOT: string = resolve(__dirname, '../../..');

/** Resolve `chain` one package at a time, starting from expo (a direct dependency). */
function resolveVia(chain: string[], request: string): string {
  let dir: string = dirname(resolveModule('expo/package.json'));
  for (const pkg of chain) {
    dir = dirname(resolveModule(`${pkg}/package.json`, { paths: [dir] }));
  }
  return resolveModule(request, { paths: [dir] });
}

// The paths expo prebuild takes: @expo/plist for Info.plist and entitlements,
// xcode -> simple-plist -> plist for the pbxproj and plist files it writes.
const EXPO_PLIST_CHAIN = ['@expo/config-plugins'];
const PLIST_CHAIN = ['@expo/config-plugins', 'xcode', 'simple-plist'];

const INFO_PLIST = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>mobile</string>
  <key>UIRequiresFullScreen</key>
  <false/>
</dict>
</plist>`;
const PARSED = { CFBundleName: 'mobile', UIRequiresFullScreen: false };

describe('@expo/plist parses plists with the resolved @xmldom/xmldom (issue #744)', () => {
  const plist = () => require(resolveVia(EXPO_PLIST_CHAIN, '@expo/plist')).default;

  it('parses an Info.plist as withIosInfoPlistBaseMod does', () => {
    expect(plist().parse(INFO_PLIST)).toEqual(PARSED);
  });

  // @expo/config-plugins' ENTITLEMENTS_TEMPLATE (build/ios/Entitlements.js)
  // starts with a newline before `<?xml`, which xmldom 0.9 also rejects.
  it('parses a plist with a newline before the XML declaration', () => {
    expect(plist().parse(`\n${INFO_PLIST}`)).toEqual(PARSED);
  });

  it('round-trips through build and parse', () => {
    const value = {
      CFBundleName: 'mobile',
      CFBundleVersion: '1',
      ITSAppUsesNonExemptEncryption: false,
    };
    expect(plist().parse(plist().build(value))).toEqual(value);
  });
});

describe('plist (via xcode -> simple-plist) parses plists with the resolved @xmldom/xmldom', () => {
  it('parses an Info.plist', () => {
    const plist = require(resolveVia(PLIST_CHAIN, 'plist'));
    expect(plist.parse(INFO_PLIST)).toEqual(PARSED);
  });
});

/** Versions of `dep` that the `snapshots:` entries of pnpm-lock.yaml depend on. */
function lockedDependencyVersions(dep: string): string[] {
  const lines: string[] = readFileSync(resolve(REPO_ROOT, 'pnpm-lock.yaml'), 'utf8').split(/\r?\n/);
  const start = lines.findIndex((line) => /^snapshots:\s*$/.test(line));
  if (start === -1) {
    throw new Error('Could not find "snapshots:" block in pnpm-lock.yaml');
  }
  const escaped = dep.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&');
  const re = new RegExp(`^ {6}'?${escaped}'?: (\\S+)$`);
  const found = new Set<string>();
  for (const line of lines.slice(start + 1)) {
    if (/^\S/.test(line)) break;
    const m = re.exec(line);
    if (m) found.add(m[1]);
  }
  return [...found].sort();
}

describe('@xmldom/xmldom consumers stay on the 0.8 line they support', () => {
  it('every locked consumer resolves @xmldom/xmldom 0.8.x', () => {
    const versions = lockedDependencyVersions('@xmldom/xmldom');
    expect(versions.length).toBeGreaterThan(0);
    // A 0.9 consumer appearing here means the override comment and this guard need revisiting.
    expect(versions.filter((v) => !/^0\.8\.\d+$/.test(v))).toEqual([]);
  });

  it('the prebuild path loads @xmldom/xmldom 0.8.x at runtime', () => {
    for (const [chain, pkg] of [
      [EXPO_PLIST_CHAIN, '@expo/plist'],
      [PLIST_CHAIN, 'plist'],
    ] as const) {
      const xmldomPkg: string = resolveModule('@xmldom/xmldom/package.json', {
        paths: [dirname(resolveVia([...chain], `${pkg}/package.json`))],
      });
      expect(JSON.parse(readFileSync(xmldomPkg, 'utf8')).version).toMatch(/^0\.8\.\d+$/);
    }
  });
});
