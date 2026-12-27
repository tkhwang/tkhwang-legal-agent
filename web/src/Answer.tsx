import { provisionName, type Provision, type Sentence } from './api';

type Props = {
  sentences: Sentence[];
  provisions: Provision[];
  selectedId: string | null;
  onSelect: (id: string, button: HTMLButtonElement) => void;
};

export function Answer({ sentences, provisions, selectedId, onSelect }: Props) {
  return (
    <p className="answer">
      {sentences.map((sentence, index) => (
        <span key={index}>
          {sentence.text}
          {sentence.citations.map((id) => {
            const position = provisions.findIndex((provision) => provision.id === id);
            const provision = provisions[position];
            if (!provision) return null;
            return (
              <button
                key={id}
                type="button"
                className="citation"
                aria-label={`인용 ${position + 1}: ${provisionName(provision)}`}
                aria-pressed={selectedId === id}
                onClick={(event) => onSelect(id, event.currentTarget)}
              >
                {position + 1}
              </button>
            );
          })}{' '}
        </span>
      ))}
    </p>
  );
}
