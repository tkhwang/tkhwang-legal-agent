import { useState, type FormEvent, type KeyboardEvent } from 'react';
import { MAX_QUESTION_LENGTH } from './api';

type Props = { disabled: boolean; onSubmit: (question: string) => void };

export function QuestionForm({ disabled, onSubmit }: Props) {
  const [text, setText] = useState('');
  const question = text.trim();

  function submit(event: FormEvent) {
    event.preventDefault();
    if (disabled || !question) return;
    onSubmit(question);
    setText('');
  }

  function submitOnEnter(event: KeyboardEvent<HTMLTextAreaElement>) {
    // 한글 조합을 끝내는 Enter는 제출로 보지 않는다.
    if (event.key !== 'Enter' || event.shiftKey || event.nativeEvent.isComposing) return;
    event.preventDefault();
    event.currentTarget.form?.requestSubmit();
  }

  return (
    <form className="question-form" onSubmit={submit}>
      <div className="question-box">
        <textarea
          aria-label="질문"
          placeholder="헌법에 대해 물어보세요"
          rows={1}
          maxLength={MAX_QUESTION_LENGTH}
          value={text}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={submitOnEnter}
        />
        <button type="submit" aria-label="질문하기" disabled={disabled || !question}>
          ↑
        </button>
      </div>
      <p className="disclaimer">학습용 서비스이며 법률 자문을 제공하지 않습니다.</p>
    </form>
  );
}
