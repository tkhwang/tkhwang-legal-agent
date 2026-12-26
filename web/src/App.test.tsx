import { fireEvent, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { App } from './App';
import type { AskResponse, Provision } from './api';
import { stubScreen } from './test-screen';

const article65: Provision = {
  id: 'constitution:65',
  law_title: '대한민국헌법',
  label: '제65조',
  heading: '제3장 국회',
  effective_date: '1988-02-25',
  source: '법제처 국가법령정보센터',
  text: '',
  units: [
    { id: 'constitution:65:1', label: '제1항', text: '①첫째 항 원문', units: [] },
    {
      id: 'constitution:65:2',
      label: '제2항',
      text: '②둘째 항 원문',
      units: [{ id: 'constitution:65:2:1', label: '제1호', text: '1. 첫째 호 원문', units: [] }],
    },
  ],
};

const article111: Provision = {
  ...article65,
  id: 'constitution:111',
  label: '제111조',
  heading: '제6장 헌법재판소',
  text: '제111조 원문',
  units: [],
};

const answered: AskResponse = {
  status: 'answered',
  sentences: [
    { text: '3분의 2 이상이 찬성해야 합니다.', citations: ['constitution:65'] },
    { text: '심판은 헌법재판소가 합니다.', citations: ['constitution:111', 'constitution:65'] },
  ],
  provisions: [article65, article111],
};

const noEvidence: AskResponse = { status: 'no_evidence', sentences: [], provisions: [] };

function stubFetch(respond: () => Promise<Response>) {
  const fetchStub = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(respond);
  vi.stubGlobal('fetch', fetchStub);
  return fetchStub;
}

async function submit(question: string) {
  await userEvent.type(screen.getByRole('textbox', { name: '질문' }), `${question}{Enter}`);
}

test('답변의 인용 번호를 누르면 번호가 강조되고 원문과 출처가 패널에 열린다', async () => {
  const fetchStub = stubFetch(async () => Response.json(answered));
  render(<App />);

  await submit('탄핵소추');
  const [first, second] = await screen.findAllByRole('button', {
    name: '인용 1: 대한민국헌법 제65조',
  });
  expect(fetchStub.mock.calls[0]?.[0]).toBe('/api/ask');
  expect(fetchStub.mock.calls[0]?.[1].body).toBe('{"question":"탄핵소추"}');
  expect(screen.getByText(/3분의 2 이상이 찬성해야 합니다/)).toBeVisible();
  expect(first).toHaveTextContent('1');
  expect(second).toBeVisible();
  expect(screen.getByRole('button', { name: '인용 2: 대한민국헌법 제111조' })).toHaveTextContent(
    '2',
  );
  expect(screen.queryByRole('complementary')).not.toBeInTheDocument();

  await userEvent.click(first!);
  const panel = within(screen.getByRole('complementary', { name: '조문 원문' }));
  expect(first).toHaveAttribute('aria-pressed', 'true');
  expect(panel.getByRole('heading', { name: '대한민국헌법 제65조' })).toHaveFocus();
  expect(panel.getByText('①첫째 항 원문')).toBeVisible();
  expect(panel.getByText('②둘째 항 원문')).toBeVisible();
  expect(panel.getByText('1. 첫째 호 원문')).toBeVisible();
  expect(panel.getByText(/출처: 법제처 국가법령정보센터/)).toBeVisible();
});

test('패널의 인용 목록에서 다른 조문으로 바꿀 수 있다', async () => {
  stubFetch(async () => Response.json(answered));
  render(<App />);
  await submit('탄핵소추');
  await userEvent.click(
    await screen.findByRole('button', { name: '인용 2: 대한민국헌법 제111조' }),
  );

  const panel = within(screen.getByRole('complementary'));
  expect(panel.getByText('제111조 원문')).toBeVisible();
  await userEvent.click(panel.getByRole('button', { name: /제65조/ }));

  expect(panel.getByText('①첫째 항 원문')).toBeVisible();
  expect(panel.queryByText('제111조 원문')).not.toBeInTheDocument();
});

test('키보드로 인용을 열고, Escape로 닫으면 그 번호로 초점이 돌아간다', async () => {
  stubFetch(async () => Response.json(answered));
  render(<App />);
  await submit('탄핵소추');
  const citation = await screen.findByRole('button', { name: '인용 2: 대한민국헌법 제111조' });

  citation.focus();
  await userEvent.keyboard('{Enter}');
  expect(screen.getByRole('complementary')).toBeVisible();
  await userEvent.keyboard('{Escape}');

  expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  expect(citation).toHaveFocus();
});

test('좁은 화면에서는 패널 뒤를 막고, 초점이 패널 밖에 있어도 Escape로 닫는다', async () => {
  stubScreen({ narrow: true });
  stubFetch(async () => Response.json(answered));
  render(<App />);
  await submit('탄핵소추');
  const citation = await screen.findByRole('button', { name: '인용 2: 대한민국헌법 제111조' });
  const page = screen.getByRole('main').parentElement;
  expect(page).not.toHaveAttribute('inert');

  await userEvent.click(citation);
  expect(page).toHaveAttribute('inert');
  screen.getByRole('heading', { name: '대한민국헌법 제111조' }).blur();
  expect(document.body).toHaveFocus();
  await userEvent.keyboard('{Escape}');

  expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  expect(page).not.toHaveAttribute('inert');
  expect(citation).toHaveFocus();
});

test('넓은 화면에서는 패널을 연 채 질문할 수 있고, 입력 중 Escape는 패널을 닫지 않는다', async () => {
  stubFetch(async () => Response.json(answered));
  render(<App />);
  await submit('탄핵소추');
  await userEvent.click(
    await screen.findByRole('button', { name: '인용 2: 대한민국헌법 제111조' }),
  );

  expect(screen.getByRole('main').parentElement).not.toHaveAttribute('inert');
  await userEvent.type(screen.getByRole('textbox', { name: '질문' }), '다음{Escape}');

  expect(screen.getByRole('complementary')).toBeVisible();
});

test('답변이 준비되면 화면 낭독기에 알린다', async () => {
  stubFetch(async () => Response.json(answered));
  render(<App />);

  await submit('탄핵소추');

  const notice = await screen.findByText('답변이 준비되었습니다.');
  expect(notice.closest('[aria-live="polite"]')).not.toBeNull();
});

test('질문 길이는 서버처럼 공백을 뺀 글자 수로 세고, 넘으면 안내하고 막는다', async () => {
  const fetchStub = stubFetch(async () => Response.json(noEvidence));
  render(<App />);
  const input = screen.getByRole('textbox', { name: '질문' });
  const longest = '가'.repeat(499) + '😀';

  fireEvent.change(input, { target: { value: longest + '가' } });
  expect(screen.getByRole('alert')).toHaveTextContent('500자 이하');
  expect(screen.getByRole('button', { name: '질문하기' })).toBeDisabled();
  await userEvent.type(input, '{Enter}');
  expect(fetchStub).not.toHaveBeenCalled();

  fireEvent.change(input, { target: { value: ` ${longest} ` } });
  expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  await userEvent.type(input, '{Enter}');
  expect(fetchStub.mock.calls[0]?.[1].body).toBe(JSON.stringify({ question: longest }));
});

test('근거가 없으면 오류가 아닌 안내를 보여준다', async () => {
  stubFetch(async () => Response.json(noEvidence));
  render(<App />);

  await submit('대통령 월급');

  expect(await screen.findByText('헌법 조문에서 근거를 찾지 못했습니다.')).toBeVisible();
  expect(screen.queryByRole('alert')).not.toBeInTheDocument();
});

test.each([
  [
    '서버가 알려준 오류',
    async () =>
      Response.json({ error: { code: 'timeout', message: '시간 초과 안내' } }, { status: 504 }),
    '시간 초과 안내',
  ],
  ['JSON이 아닌 오류', async () => new Response('', { status: 500 }), /연결하지 못했습니다/],
  ['연결 실패', () => Promise.reject(new TypeError('failed')), /연결하지 못했습니다/],
  ['규격과 다른 응답', async () => Response.json({}), /연결하지 못했습니다/],
])('%s는 오류로 보여주고 다시 질문할 수 있다', async (_name, respond, message) => {
  stubFetch(respond);
  render(<App />);

  await submit('탄핵소추');

  expect(await screen.findByRole('alert')).toHaveTextContent(message);
  await userEvent.type(screen.getByRole('textbox', { name: '질문' }), '다시');
  expect(screen.getByRole('button', { name: '질문하기' })).toBeEnabled();
});

test('답을 기다리는 동안에는 다시 제출할 수 없다', async () => {
  const fetchStub = stubFetch(() => new Promise(() => {}));
  render(<App />);

  await submit('첫 질문');
  await submit('둘째 질문');

  expect(screen.getByRole('button', { name: '질문하기' })).toBeDisabled();
  expect(fetchStub).toHaveBeenCalledTimes(1);
});

test('빈 질문과 한글 조합 중의 Enter는 제출하지 않는다', async () => {
  const fetchStub = stubFetch(async () => Response.json(noEvidence));
  render(<App />);
  const input = screen.getByRole('textbox', { name: '질문' });

  await submit('   ');
  await userEvent.type(input, '탄핵');
  fireEvent.keyDown(input, { key: 'Enter', isComposing: true });

  expect(fetchStub).not.toHaveBeenCalled();
});

test('법률 자문이 아니라는 안내는 질문 전부터 보인다', () => {
  render(<App />);

  expect(screen.getByText(/법률 자문을 제공하지 않습니다/)).toBeVisible();
});
