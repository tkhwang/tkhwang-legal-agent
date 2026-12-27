import { useSyncExternalStore } from 'react';

// styles.css에서 패널이 화면을 덮기 시작하는 너비와 같아야 한다.
const QUERY = '(max-width: 900px)';

function subscribe(onChange: () => void) {
  const media = window.matchMedia(QUERY);
  media.addEventListener('change', onChange);
  return () => media.removeEventListener('change', onChange);
}

export function useNarrowScreen(): boolean {
  return useSyncExternalStore(subscribe, () => window.matchMedia(QUERY).matches);
}
