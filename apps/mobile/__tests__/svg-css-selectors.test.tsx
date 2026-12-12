import React from 'react';
import { render } from '@testing-library/react-native';
import { SvgCss } from 'react-native-svg/css';

/**
 * Regression guard for the `css-what@<8.1.0` pnpm override (issue #711).
 *
 * react-native-svg's CSS support uses css-select 5, which pins css-what ^6.
 * The override forces css-what 8 (ESM-only), so this renders a styled SVG
 * through the real css-select -> css-what path. It checks that selector
 * parsing (combinators, classes, attribute operators) still resolves styles.
 */
type JsonNode = {
  type: string;
  props: Record<string, unknown>;
  children: (JsonNode | string)[] | null;
};

function findByType(node: JsonNode | string | null, type: string): JsonNode | undefined {
  if (node === null || typeof node === 'string') return undefined;
  if (node.type === type) return node;
  for (const child of node.children ?? []) {
    const found = findByType(child, type);
    if (found !== undefined) return found;
  }
  return undefined;
}

describe('SvgCss selector resolution (css-select + css-what)', () => {
  it('applies child, class, and attribute-prefix selectors from <style>', () => {
    const xml = [
      '<svg width="10" height="10">',
      '<style>g > rect.x { fill: red; } [id^=r] { stroke: blue; }</style>',
      '<g><rect id="r1" class="x" width="5" height="5"/></g>',
      '</svg>',
    ].join('');

    const tree = render(<SvgCss xml={xml} />).toJSON() as JsonNode | null;
    const rect = findByType(tree, 'RNSVGRect');

    expect(rect).toBeDefined();
    expect(rect?.props.propList).toEqual(expect.arrayContaining(['fill', 'stroke']));
    // Processed colors are ARGB integers: red = 0xFFFF0000, blue = 0xFF0000FF.
    expect(rect?.props.fill).toEqual({ type: 0, payload: 0xffff0000 });
    expect(rect?.props.stroke).toEqual({ type: 0, payload: 0xff0000ff });
  });
});
