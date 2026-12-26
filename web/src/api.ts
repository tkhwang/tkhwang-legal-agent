// contracts/harness.openapi.yaml의 타입과 호출. 규격을 바꾸면 함께 고친다.

export type Unit = {
  id: string;
  label: string;
  text: string;
  units: Unit[];
};

export type Provision = {
  id: string;
  law_title: string;
  label: string;
  heading: string;
  effective_date: string;
  source: string;
  text: string;
  units: Unit[];
};

export type Sentence = {
  text: string;
  /** AskResponse.provisions에 있는 조문의 id */
  citations: string[];
};

export type AskResponse = {
  status: 'answered' | 'no_evidence';
  sentences: Sentence[];
  /** 인용된 조문. 처음 인용된 순서다. */
  provisions: Provision[];
};

export const MAX_QUESTION_LENGTH = 500;

const CONNECTION_ERROR = '서버에 연결하지 못했습니다. 잠시 후 다시 시도해 주세요.';

/** 사용자에게 그대로 보여줄 수 있는 메시지를 담은 오류. */
export class AskError extends Error {}

export async function ask(question: string): Promise<AskResponse> {
  let response: Response;
  let body: unknown;
  try {
    response = await fetch('/api/ask', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ question }),
    });
    body = await response.json();
  } catch {
    throw new AskError(CONNECTION_ERROR);
  }
  if (!response.ok) throw new AskError(errorMessage(body));
  if (!isAskResponse(body)) throw new AskError(CONNECTION_ERROR);
  return body;
}

export function provisionName(provision: Provision): string {
  return `${provision.law_title} ${provision.label}`;
}

function errorMessage(body: unknown): string {
  if (typeof body === 'object' && body !== null && 'error' in body) {
    const { error } = body;
    if (typeof error === 'object' && error !== null && 'message' in error) {
      if (typeof error.message === 'string') return error.message;
    }
  }
  return CONNECTION_ERROR;
}

function isAskResponse(body: unknown): body is AskResponse {
  return (
    typeof body === 'object' &&
    body !== null &&
    'status' in body &&
    (body.status === 'answered' || body.status === 'no_evidence') &&
    'sentences' in body &&
    Array.isArray(body.sentences) &&
    'provisions' in body &&
    Array.isArray(body.provisions)
  );
}
