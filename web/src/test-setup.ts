import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';
import { stubScreen } from './test-screen';

// jsdom에는 matchMedia가 없다.
beforeEach(() => stubScreen({ narrow: false }));

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
