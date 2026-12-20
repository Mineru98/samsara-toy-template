import { describe, expect, it } from 'vitest';
import {
  BOARD_SPOTLIGHT_STEPS,
  SPOTLIGHT_STORAGE_KEY,
  computePopoverPosition,
  hasSeenSpotlight,
  markSpotlightSeen,
} from './spotlight';

function createMemoryStorage() {
  const store = new Map<string, string>();
  return {
    getItem(key: string): string | null {
      return store.get(key) ?? null;
    },
    setItem(key: string, value: string): void {
      store.set(key, value);
    },
  };
}

describe('spotlight storage helpers', () => {
  it('tracks first-visit completion state in storage', () => {
    const storage = createMemoryStorage();
    expect(hasSeenSpotlight(storage)).toBe(false);

    markSpotlightSeen(storage);
    expect(storage.getItem(SPOTLIGHT_STORAGE_KEY)).toBe('1');
    expect(hasSeenSpotlight(storage)).toBe(true);
  });

  it('handles storage errors gracefully without throwing', () => {
    const brokenStorage = {
      getItem(): string | null {
        throw new Error('blocked');
      },
      setItem(): void {
        throw new Error('blocked');
      },
    };
    expect(hasSeenSpotlight(brokenStorage)).toBe(false);
    expect(() => markSpotlightSeen(brokenStorage)).not.toThrow();
  });
});

describe('computePopoverPosition', () => {
  const popover = { width: 320, height: 180 };
  const viewport = { width: 1280, height: 800 };

  it('keeps preferred placement when enough space is available', () => {
    const pos = computePopoverPosition(
      { top: 100, left: 400, width: 200, height: 40 },
      popover,
      viewport,
      'bottom',
    );

    expect(pos.placement).toBe('bottom');
    expect(pos.top).toBe(154);
    expect(pos.left).toBe(340);
  });

  it('flips placement to opposite side when preferred side overflows', () => {
    const pos = computePopoverPosition(
      { top: 200, left: 1020, width: 240, height: 120 },
      popover,
      viewport,
      'right',
    );

    expect(pos.placement).toBe('left');
    expect(pos.left).toBe(686);
  });

  it('clamps popover horizontally within viewport margin near right edge', () => {
    const pos = computePopoverPosition(
      { top: 12, left: 1080, width: 180, height: 36 },
      popover,
      viewport,
      'bottom',
    );

    expect(pos.placement).toBe('bottom');
    expect(pos.left).toBe(1280 - 320 - 16);
    expect(pos.arrowOffset).toBeGreaterThanOrEqual(22);
    expect(pos.arrowOffset).toBeLessThanOrEqual(320 - 22);
  });

  it('prefers vertical placement on narrow mobile viewports', () => {
    const pos = computePopoverPosition(
      { top: 120, left: 20, width: 280, height: 140 },
      { width: 320, height: 180 },
      { width: 375, height: 812 },
      'right',
    );

    expect(pos.placement).toBe('bottom');
    expect(pos.left).toBe(16);
  });

  it('defines non-empty Korean steps', () => {
    expect(BOARD_SPOTLIGHT_STEPS.length).toBeGreaterThanOrEqual(4);
    for (const step of BOARD_SPOTLIGHT_STEPS) {
      expect(step.selector).toMatch(/^\[data-spotlight=".+"\]$/);
      expect(step.title.length).toBeGreaterThan(0);
      expect(step.description.length).toBeGreaterThan(0);
    }
  });
});
