import { useEffect, useRef } from 'react';
import { provisionName, type Provision, type Unit } from './api';

type Props = {
  /** 이번 답변에 인용된 조문 */
  provisions: Provision[];
  selected: Provision;
  onSelect: (id: string) => void;
  onClose: () => void;
};

export function ProvisionPanel({ provisions, selected, onSelect, onClose }: Props) {
  const title = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    title.current?.focus();
  }, [selected.id]);

  return (
    <aside
      className="panel"
      aria-label="조문 원문"
      onKeyDown={(event) => event.key === 'Escape' && onClose()}
    >
      <header className="panel-header">
        <span>조문 원문</span>
        <button type="button" onClick={onClose} aria-label="패널 닫기">
          ✕
        </button>
      </header>
      <ol className="citation-list" aria-label="인용 목록">
        {provisions.map((provision, index) => (
          <li key={provision.id}>
            <button
              type="button"
              aria-pressed={provision.id === selected.id}
              onClick={() => onSelect(provision.id)}
            >
              <span className="number">{index + 1}</span>
              {provisionName(provision)}
            </button>
          </li>
        ))}
      </ol>
      <article className="provision">
        <h2 ref={title} tabIndex={-1}>
          {provisionName(selected)}
        </h2>
        {selected.heading && <p className="heading">{selected.heading}</p>}
        {selected.text && <p>{selected.text}</p>}
        <Units units={selected.units} />
        <footer>
          출처: {selected.source} · 시행 {selected.effective_date}
        </footer>
      </article>
    </aside>
  );
}

function Units({ units }: { units: Unit[] }) {
  if (units.length === 0) return null;
  return (
    <ul className="units">
      {units.map((unit) => (
        <li key={unit.id}>
          <p>{unit.text}</p>
          <Units units={unit.units} />
        </li>
      ))}
    </ul>
  );
}
