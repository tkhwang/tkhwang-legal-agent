import { useState, type FormEvent, type KeyboardEvent } from 'react';
import { MAX_QUESTION_LENGTH } from './api';

type Props = { disabled: boolean; onSubmit: (question: string) => void };

export function QuestionForm({ disabled, onSubmit }: Props) {
  const [text, setText] = useState('');
  const question = text.trim();
  // 서버와 같이 앞뒤 공백을 뺀 글자(코드 포인트) 수로 센다.
  const tooLong = [...question].length > MAX_QUESTION_LENGTH;
  const blocked = disabled || !question || tooLong;

  function submit(event: FormEvent) {
    event.preventDefault();
    if (blocked) return;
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
          aria-invalid={tooLong}
          aria-describedby={tooLong ? 'question-error' : undefined}
          value={text}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={submitOnEnter}
        />
        <button type="submit" aria-label="질문하기" disabled={blocked}>
          ↑
        </button>
      </div>
      {tooLong && (
        <p id="question-error" className="form-error" role="alert">
          질문은 {MAX_QUESTION_LENGTH}자 이하로 입력해 주세요.
        </p>
      )}
      <p className="disclaimer">학습용 서비스이며 법률 자문을 제공하지 않습니다.</p>
    </form>
  );
}
