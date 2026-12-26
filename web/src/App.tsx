import { useRef, useState } from 'react';
import { flushSync } from 'react-dom';
import { Answer } from './Answer';
import { ask, AskError, type AskResponse } from './api';
import { ProvisionPanel } from './ProvisionPanel';
import { QuestionForm } from './QuestionForm';
import { useNarrowScreen } from './useNarrowScreen';

type Result =
  | { status: 'idle' }
  | { status: 'loading'; question: string }
  | { status: 'done'; question: string; response: AskResponse }
  | { status: 'error'; question: string; message: string };

export function App() {
  const [result, setResult] = useState<Result>({ status: 'idle' });
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const narrow = useNarrowScreen();
  const opener = useRef<HTMLButtonElement>(null);
  const cited = result.status === 'done' ? result.response.provisions : [];
  const selected = cited.find((provision) => provision.id === selectedId);

  async function submit(question: string) {
    setSelectedId(null);
    setResult({ status: 'loading', question });
    try {
      const response = await ask(question);
      setResult({ status: 'done', question, response });
    } catch (error) {
      if (!(error instanceof AskError)) throw error;
      setResult({ status: 'error', question, message: error.message });
    }
  }

  function openCitation(id: string, button: HTMLButtonElement) {
    opener.current = button;
    setSelectedId(id);
  }

  function closePanel() {
    // 가려져 있던 화면을 먼저 되살려야 초점을 받을 수 있다.
    flushSync(() => setSelectedId(null));
    opener.current?.focus();
  }

  return (
    <div className={selected ? 'app panel-open' : 'app'}>
      {/* 좁은 화면에서는 패널이 화면을 덮으므로 뒤쪽을 조작할 수 없게 한다. */}
      <div className="page" inert={narrow && selected !== undefined}>
        <header className="app-header">
          <h1>tkLegalAgent</h1>
        </header>
        <main className="conversation">
          {result.status === 'idle' ? (
            <p className="intro">헌법에 대해 물어보면 조문을 근거로 답해 드립니다.</p>
          ) : (
            <>
              <h2 className="question">{result.question}</h2>
              <div aria-live="polite">
                {result.status === 'loading' && (
                  <p className="notice">조문을 찾아 답변을 쓰고 있습니다…</p>
                )}
                {result.status === 'done' && result.response.status === 'answered' && (
                  <p className="visually-hidden">답변이 준비되었습니다.</p>
                )}
                {result.status === 'done' && result.response.status === 'no_evidence' && (
                  <p className="notice">헌법 조문에서 근거를 찾지 못했습니다.</p>
                )}
              </div>
              {result.status === 'error' && (
                <p className="error" role="alert">
                  {result.message}
                </p>
              )}
              {result.status === 'done' && result.response.status === 'answered' && (
                <Answer
                  sentences={result.response.sentences}
                  provisions={result.response.provisions}
                  selectedId={selectedId}
                  onSelect={openCitation}
                />
              )}
            </>
          )}
        </main>
        <QuestionForm disabled={result.status === 'loading'} onSubmit={submit} />
      </div>
      {selected && (
        <ProvisionPanel
          provisions={cited}
          selected={selected}
          overlay={narrow}
          onSelect={setSelectedId}
          onClose={closePanel}
        />
      )}
    </div>
  );
}
