# Plan · 헌법 질문에 조문을 인용해 답한다

## Summary

헌법 질문을 웹에서 받아 하네스가 조문을 검색하고, LLM이 그 조문만 근거로 답한다. 검색을 웹까지 먼저 연결하고, 검색 품질을 기록한 뒤, 답변 생성을 붙인다.

## Design direction

- current: 검색 서비스와 하네스에 상태 확인만 있다. 하네스는 한 번 실행하고 끝나는 CLI이고, 웹과 평가는 없다.
- target: 웹(TypeScript) → 하네스(Go HTTP 서버) → 검색(Python). LLM은 하네스만 호출하고, 폴더 사이는 `contracts/` 규격으로만 통신한다 — ref: `README.md` 구조 절

## Architecture decisions

- 헌법 원문은 법제처 Open API에서 한 번 받아 정규화한 JSON을 저장소에 커밋한다 — 실행과 테스트가 외부 서비스에 의존하지 않는다 — ref: https://open.law.go.kr/LSO/openApi/guideResult.do?htmlName=lsEfYdInfoGuide
- Open API는 `lawSearch.do`로 헌법의 법령ID를 찾고 `lawService.do`로 현행 본문을 받는다(`target=eflaw`, XML). 인증값은 `.env`의 `LAW_API_OC`로만 받고, `mise run law:check`로 설정을 확인한다 — ref: https://open.law.go.kr/LSO/openApi/guideResult.do?htmlName=lsEfYdListGuide
- 데이터와 웹 조문 패널에 출처(법제처 국가법령정보센터)를 표시한다 — 이용안내가 출처 표기를 요구한다 — ref: https://open.law.go.kr/LSO/information/guide.do
- ID는 `constitution:preamble`, `constitution:65`, `constitution:65:2`(제2항) 형식이고, 호는 그 뒤에 붙인다. 가지조문은 `82-8`로 표현한다 — 법제처 API도 조번호와 조가지번호를 구분한다 — ref: 위와 같음
- 조 단위로 색인하고 상위 5개를 돌려준다. 항·호 구분은 데이터에 보존한다 — 단서와 앞 문장이 함께 전달된다
- BM25는 직접 구현하고 글자 bigram으로 시작한다 — 핵심 원리를 직접 구현한다는 원칙을 따르고, 형태소 분석기(Kiwi) 비교는 로드맵 2번에 남긴다 — ref: `README.md` 오픈소스 활용 절, `docs/roadmap.md`
- LLM은 인터페이스 뒤에 두고 OpenAI `gpt-6-luna`로 시작한다. `OPENAI_MODEL`로 바꾼다 — ref: https://developers.openai.com/api/docs/models/gpt-6-luna
- LLM 응답은 답변 가능 여부, 답변, 인용 ID를 담은 정해진 JSON 형식으로 받는다 — ref: https://developers.openai.com/api/docs/guides/structured-outputs
- 웹은 Vite + React + TypeScript 한 화면이다 — ref: https://vite.dev/guide/
- 화면은 MENTAT 채팅의 답변·인용 구조를 참고한다. 왼쪽은 질문과 답변, 오른쪽은 조문 패널이고, 입력창은 아래에 고정한다 — 답변과 근거를 나란히 비교할 수 있다 — ref: MENTAT 채팅 화면 (2026-12-26 확인)
  - 답변 문장 끝에 작은 인용 번호를 붙이고, 누르면 오른쪽 패널에 조문 제목과 항별 원문을 연다. 선택한 번호는 강조한다.
  - 패널에는 이번 답변의 인용 목록이 있고, 접을 수 있다. 좁은 화면에서는 답변 위에 겹쳐 연다.
  - 왼쪽 메뉴, 채팅 내역, 파일, 로그인은 만들지 않는다(intent의 Non-goals). 이름, 로고, 문구는 가져오지 않는다.
- 검색 전에 LLM이 질문을 법률 용어로 바꾼 검색어를 만들고, 원래 질문과 함께 BM25로 검색한다 — "2번 할 수 있어"처럼 조문과 겹치는 글자가 없는 일상어를 찾는다. 질문마다 LLM을 두 번 부른다

## Quality bar

- structure: HTTP 클라이언트는 `harness/internal/retrieval/client.go`처럼 context를 받고 오류를 `%w`로 감싼다. 검색 규격은 `retrieval/scripts/export_openapi.py`로 생성한다. 외부 라이브러리의 타입은 `contracts/`에 노출하지 않는다.
- behaviour R1: 전문과 제1조~제130조가 하나씩 있고, 부칙은 없으며, 같은 입력을 다시 정규화하면 결과가 같다.
- behaviour R2: 공백뿐인 질문은 422로 거부하고, 일치가 없으면 빈 목록을 준다. 동점이면 순서가 항상 같다.
- behaviour R3~R5: 검색 결과에 없는 인용 ID는 제거한다. 남은 인용이 없거나 LLM이 답할 수 없다고 하면 근거 없음으로 응답하고, 답변 문장을 내보내지 않는다. 검색 결과가 비면 답변용 LLM을 호출하지 않는다.
- behaviour R6: 인용을 선택하면 하네스가 전달한 저장 원문을 오른쪽 패널에 그대로 보여준다. 인용 번호는 조문 이름을 읽을 수 있는 버튼이고 키보드로도 열린다.
- behaviour R7: 검색 실패, LLM 실패, 시간 초과는 근거 없음과 다른 응답과 안내로 표시한다. 처리 중에는 중복 제출을 막는다.
- behaviour R8: 평가 실행은 LLM을 호출하지 않는다. 점수를 맞추려고 질문을 바꾸지 않는다.
- behaviour R9: 안내 문구는 질문 전부터 항상 보인다.
- tests: 자동 테스트는 외부 API를 호출하지 않는다. LLM과 HTTP 상대만 가짜로 둔다. BM25 점수와 Recall@5, MRR은 손으로 계산한 작은 예시와 비교한다.
- security: API 키는 환경 변수로만 받고 로그, 웹 응답, 저장소에 남기지 않는다.
- hygiene: 디버그 출력, 주석 처리된 코드, 쓰지 않는 코드, 추적되지 않는 TODO가 없다.

## Scope

- modules: DOC, RET, AGENT, API, WEB, EVAL
- new files:
  - `.env.example`
  - `retrieval/src/legal_retrieval/law_api.py`, `retrieval/scripts/check_law_api.py`
  - `retrieval/scripts/fetch_constitution.py`
  - `retrieval/src/legal_retrieval/provisions.py`, `retrieval/src/legal_retrieval/bm25.py`
  - `retrieval/src/legal_retrieval/data/constitution.json`
  - `harness/internal/ask/`, `harness/internal/llm/`, `harness/internal/server/`
  - `contracts/harness.openapi.yaml`
  - `web/`
  - `evals/constitution.json`, `evals/run.py`, `evals/results/`

## Slices

1. 질문하면 관련 조문이 웹에 보인다 (LLM 없음)
2. 검색 품질을 기록한다
3. 조문을 인용해 답하거나 근거가 없다고 알린다

## Verification plan

| package | typecheck | lint | format | test |
|---|---|---|---|---|
| retrieval | `ty check --error-on-warning` | `ruff check .` | `ruff format --check .` | `pytest` |
| harness | — | `go vet ./...` | `gofmt -l .` | `go test -race ./...` |
| web | `npm run typecheck` | `npm run lint` | `npm run format:check` | `npm test` |

전체 검사는 `mise run check`로 한다.

Behaviour checks: R1·R2·R4는 자동 테스트, R3·R5는 실제 모델과 자동 테스트, R6·R7·R9는 브라우저, R8은 평가 실행 결과 파일로 확인한다.

## Risks

| risk | impact | mitigation |
|---|---|---|
| BM25가 일상어 질문을 놓침 | 근거 없음 응답이 늘어남 | 결과를 그대로 기록하고 로드맵 2·3번에서 개선한다 |
| 저렴한 모델이 근거 없음을 잘못 판단함 | R3·R5 실패 | 프롬프트를 고치고, 그래도 부족하면 `OPENAI_MODEL`을 바꾼다 |

준비물: 법제처 Open API 인증키(슬라이스 1), OpenAI API 키(슬라이스 3)

## Coverage

| R-id | slice / task | notes |
|---|---|---|
| R1 | 1 / T1.0, T1.1 | |
| R2 | 1 / T1.2 | |
| R3 | 3 / T3.1, T3.3, T3.4 | |
| R4 | 3 / T3.2 | |
| R5 | 3 / T3.2, T3.3, T3.4 | |
| R6 | 1 / T1.4, T1.5 · 3 / T3.3 | 1에서 원문 보기, 3에서 인용 선택 |
| R7 | 1 / T1.3, T1.4 · 3 / T3.1, T3.3 | |
| R8 | 2 / T2.1, T2.2 | |
| R9 | 1 / T1.4 | |

## Decision Log

- 2026-12-26 · 계획 검토 [1] 설계 결정 6가지(원문 보관, ID, 검색 단위, BM25, LLM, 웹)와 슬라이스 순서 → 추천안대로 승인 · 사용자가 계획 초안을 보고 승인
- 2026-12-26 · 사용자 요청 [1] 웹 화면 구성 → MENTAT처럼 답변과 조문 패널을 나란히 둔다 · 왼쪽 메뉴와 채팅 내역은 이번 범위 밖이라 뺀다
- 2026-12-26 · 사용자 결정 [1] 헌법 원문 수집 경로 → 공개 페이지 대신 법제처 Open API를 가이드대로 설정해 쓴다 · 로드맵 3번의 공직선거법에도 같은 방식을 쓴다

- 2026-12-26 · 사용자 결정 [2] 슬라이스 순서 → 슬라이스 3(LLM 답변)을 슬라이스 2(평가)보다 먼저 한다 · 두 슬라이스는 서로 의존하지 않는다
- 2026-12-26 · 사용자 요청 [1] 일상어 질문에 답하지 못함 → LLM이 만든 검색어를 더해 검색한다 · "대통령은 2번 할 수 있어?"의 제70조가 19위여서 LLM에 전달되지 않았다
- 2026-12-26 · 최종 검증 [2] 답변 가능 여부를 판정하는 순서 → 문장을 쓴 뒤에 판정한다 · 먼저 판정하면 대통령 월급 질문에 20번 중 6번 "규정되어 있지 않다"고 답했고, 바꾼 뒤에는 0번이다

## Discovered

- 슬라이스 2의 평가는 LLM 없이 검색 API만 재므로 LLM 검색어의 효과는 점수에 나타나지 않는다 · `evals/` · 로드맵 3번에서 함께 비교한다

## Verification
run: 2026-12-26 20:29 · mode: fix · stale: no · audit: self
fixes: 감사에서 나온 A1, A2를 고치고 다시 확인함

| package | check | command | result |
|---|---|---|---|
| retrieval | lint, format, type, test | `mise run check:retrieval` | pass (34) |
| evals | lint, format, type, test | `mise run check:evals` | pass (6) |
| harness | format, vet, test, build | `mise run check:harness` | pass |
| web | type, lint, format, test, build | `mise run check:web` | pass (11) |
| contracts, CI 파일 | 규격, actionlint | `mise run check:contracts`, `check:ci` | pass |

| R-id | 확인 방법 | result | evidence |
|---|---|---|---|
| R1 | 헌법 다시 수집 | pass | 131개, 저장된 파일과 완전히 같음 |
| R2 | 자동 테스트 | pass | `retrieval/tests/test_app.py`, `test_bm25.py` |
| R3 | 실제 모델 | pass | 탄핵소추 질문 → 3분의 2 이상, 제65조 |
| R4 | 자동 테스트 | pass | `harness/internal/ask/ask_test.go` 거짓 인용 제거 |
| R5 | 실제 모델 | pass | 대통령 월급 20번 중 20번 근거 없음, 답이 있는 질문 29번은 모두 답함 |
| R6 | 브라우저 | pass | 인용 1 → 제65조 원문 (이후 웹 코드 변경 없음) |
| R7 | 브라우저, HTTP | pass | 검색 중단, 키 없음, 잘못된 키(502 llm_unavailable), 시간 초과 테스트 |
| R8 | 평가 실행 | pass | Recall@5 0.80, MRR 0.75, 두 번 실행해 같음 |
| R9 | 브라우저 | pass | 질문 전부터 안내 문구가 보임 |

### Audit
tasks 12/12 done · R-ids 9/9 complete · Quality bar met

| # | kind | R-id | where | finding | result |
|---|---|---|---|---|---|
| A1 | requirement | R5 | `harness/internal/llm/openai.go` | 답이 없는 질문에 가끔 "규정되어 있지 않다"는 문장으로 답함 | fail → 고침 |
| A2 | hygiene | — | `harness/internal/retrieval/client.go` | 쓰지 않는 `Health` | fail → 삭제함 |
| A3 | note | R4 | `harness/internal/ask/ask.go` | 인용이 모두 지워진 문장도 다른 문장에 인용이 있으면 번호 없이 보인다 | 로드맵 2번의 인용 검증에서 다룸 |

CI는 push하기 전이라 아직 실행되지 않았다.
