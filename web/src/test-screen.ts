import { vi } from 'vitest';

export function stubScreen({ narrow }: { narrow: boolean }) {
  vi.stubGlobal('matchMedia', () => ({
    matches: narrow,
    addEventListener: () => {},
    removeEventListener: () => {},
  }));
}
