import { describe, it, expect } from 'bun:test';
import { formatDigestCount, formatDigestConversion } from '../src/lib/weekly-digest';

describe('formatDigestCount', () => {
  it('defaults to 0 when value is null or undefined', () => {
    expect(formatDigestCount(undefined)).toBe('0');
    expect(formatDigestCount(null)).toBe('0');
  });

  it('formats numeric values with locale separators', () => {
    expect(formatDigestCount(0)).toBe('0');
    expect(formatDigestCount(1234)).toBe((1234).toLocaleString());
  });
});

describe('formatDigestConversion', () => {
  it('returns N/A when rate is null, undefined, or 0', () => {
    expect(formatDigestConversion(undefined)).toBe('N/A');
    expect(formatDigestConversion(null)).toBe('N/A');
    expect(formatDigestConversion(0)).toBe('N/A');
  });

  it('formats positive conversion rates as a percentage', () => {
    expect(formatDigestConversion(42.5)).toBe('42.5%');
  });
});
