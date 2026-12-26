# Todo · 헌법 질문에 조문을 인용해 답한다
mode: slice
base: 4d15484541a7e94f8bcdde190a5560c60388154b
baseline: clean · format not recorded · 2026-12-26 14:30

## Slice 1: 질문하면 관련 조문이 웹에 보인다
checkpoint: ruff·vet·oxlint ✓ · ty·tsc ✓ · format ✓ · pytest·go test·vitest ✓ · 2026-12-26 14:47
audit: ✓ · R1·R2 자동 테스트 ✓ · R6·R7·R9 브라우저 ✓ · 인증값 노출 없음 ✓ · 2026-12-26 14:47

### Backend
cleanup: main.go의 불필요한 오류 분기 제거, 절·관 제목 처리 통합 · 2026-12-26 14:47
checkpoint: ruff·vet·oxlint ✓ · ty·tsc ✓ · format ✓ · pytest·go test·vitest ✓ · 2026-12-26 14:47

- [x] T1.0 법제처 Open API 클라이언트와 인증 확인 명령을 만든다 · covers: R1 · files: `.env.example`, `mise.toml`, `README.md`, `retrieval/src/legal_retrieval/law_api.py`, `retrieval/scripts/check_law_api.py`, `retrieval/tests/test_law_api.py` · verify: `mise run check:retrieval && mise run law:check` · accept: 인증 실패, 연결 실패, 잘못된 응답을 구분해 알리고, 오류에 인증값이 드러나지 않으며, 실제 인증값으로 확인에 성공한다 · evidence: `mise run check` → 통과, `mise run law:check` → 대한민국헌법 (법령ID 001444, 시행일 19880225)
- [x] T1.1 헌법을 받아 정규화하고 데이터 파일을 만든다 · covers: R1 · files: `retrieval/scripts/fetch_constitution.py`, `retrieval/src/legal_retrieval/provisions.py`, `retrieval/src/legal_retrieval/data/constitution.json`, `retrieval/tests/` · verify: `mise run check:retrieval` · accept: 전문과 제1조~제130조가 하나씩 있고, 부칙은 없으며, 시행일과 고정 ID가 있고, 다시 정규화해도 같다 · evidence: `mise run law:fetch` 두 번 → 전문과 제1조~제130조 131개, 체크섬 동일 · pytest 34개 통과
- [x] T1.2 BM25 검색과 `POST /search`를 만들고 규격을 다시 생성한다 · covers: R2 · files: `retrieval/src/legal_retrieval/bm25.py`, `retrieval/src/legal_retrieval/app.py`, `retrieval/tests/`, `contracts/retrieval.openapi.yaml` · verify: `mise run check:retrieval && mise run check:contracts` · accept: "탄핵소추"의 상위 5개에 제65조가 있고, 공백 질문은 422, 일치가 없으면 빈 목록이다 · evidence: `mise run check` → pytest 34개, 규격 검사 통과 · "탄핵소추" 상위 5개에 제65조
- [x] T1.3 하네스를 HTTP 서버로 바꾸고 `POST /api/ask`가 검색된 조문을 돌려준다 · covers: R7 · files: `contracts/harness.openapi.yaml`, `harness/cmd/legal-agent/main.go`, `harness/internal/retrieval/`, `harness/internal/server/` · verify: `mise run check:harness` · accept: 검색 서비스가 꺼졌거나 시간이 초과되면 빈 결과가 아니라 구분된 오류를 준다 · evidence: `mise run check` → go test 통과 · 검색 서비스를 끄면 실제 서버에서 502 retrieval_unavailable

### Frontend
cleanup: 패널 열림 상태 중복 제거 · 2026-12-26 14:47
checkpoint: ruff·vet·oxlint ✓ · ty·tsc ✓ · format ✓ · pytest·go test·vitest ✓ · 2026-12-26 14:47

- [x] T1.4 하단 입력창, 왼쪽 결과 영역, 오른쪽 조문 패널로 된 화면을 만들고 오류와 법률 자문이 아니라는 안내를 보여준다 · covers: R6, R7, R9 · files: `web/` · verify: 브라우저 확인 · accept: 탄핵소추를 물으면 제65조를 선택해 오른쪽 패널에서 항별 원문을 볼 수 있고, 좁은 화면에서도 패널을 열고 닫을 수 있으며, 검색 서비스를 끄면 오류 안내가 나오며, 안내 문구는 항상 보이고, 패널에 출처가 보인다 · evidence: 브라우저 → 제65조 원문·출처, 390px 화면, Escape 닫기, 검색 중단 안내, 결과 없음 확인 · vitest 10개 통과
- [x] T1.5 웹의 타입, lint, 포맷, 테스트, 빌드 검사를 전체 검사와 CI에 넣는다 · covers: R6 · files: `mise.toml`, `mise.lock`, `.github/workflows/ci.yml`, `docs/agents/tk-workflow.md` · verify: `mise run check` · accept: 전체 검사가 웹을 포함해 통과한다 · evidence: `mise run check` → 웹을 포함해 통과

## Slice 2: 검색 품질을 기록한다
checkpoint: ruff ✓ · ty ✓ · format ✓ · pytest ✓ · 2026-12-26 20:26
audit: ✓ · R8 평가 실행 ✓ · 2026-12-26 20:26

### Backend
cleanup: 정리할 것 없음 · 2026-12-26 20:26
checkpoint: ruff ✓ · ty ✓ · format ✓ · pytest ✓ · 2026-12-26 20:26

- [x] T2.1 정답 조문을 표시한 질문 10개를 만든다 · covers: R8 · files: `evals/constitution.json` · verify: `mise run check` · accept: 일상어, 법률 용어, 전문에 관한 질문이 섞여 있고, 모든 정답 ID가 데이터에 있다 · evidence: `mise run check` → 통과, 정답 ID가 모두 데이터에 있음 (일상어 5, 법률 용어 4, 전문 1)
- [x] T2.2 검색 API로 평가를 실행하고 결과를 파일로 남긴다 · covers: R8 · files: `evals/run.py`, `evals/results/`, `mise.toml` · verify: 평가 실행 · accept: Recall@5, MRR, 문항별로 찾은 조문과 놓친 조문이 남고, LLM 키 없이 실행된다 · evidence: `mise run eval bm25-bigram` → Recall@5 0.80, MRR 0.75, 다시 실행해도 같음

## Slice 3: 조문을 인용해 답하거나 근거가 없다고 알린다
checkpoint: ruff·vet·oxlint ✓ · ty·tsc ✓ · format ✓ · pytest·go test·vitest ✓ · 2026-12-26 19:54
audit: ✓ · R3·R5 실제 모델 ✓ · R4 자동 테스트 ✓ · R6·R7 브라우저 ✓ · 키 노출 없음 ✓ · 2026-12-26 19:54

### Backend
cleanup: 정리할 것 없음 · 2026-12-26 19:45
checkpoint: vet ✓ · gofmt ✓ · go test ✓ · 규격 검사 ✓ · 2026-12-26 19:45

- [x] T3.1 LLM 인터페이스와 OpenAI 구현을 만든다 · covers: R3, R7 · files: `harness/internal/llm/`, `harness/go.mod`, `harness/go.sum` · verify: `mise run check:harness` · accept: 모델을 환경 변수로 바꿀 수 있고, 키 없음, 시간 초과, 거부, 잘못된 응답을 오류로 구분하며, 키가 로그에 남지 않는다 · evidence: `mise run check:harness` → 통과 (가짜 OpenAI 서버로 키 없음, 시간 초과, 거부, 잘못된 응답, 키 노출 확인)
- [x] T3.2 문장별 인용이 있는 답변을 만들고 인용을 검증한다 · covers: R4, R5 · files: `harness/internal/ask/`, `harness/internal/server/`, `contracts/harness.openapi.yaml` · verify: `mise run check:harness` · accept: 검색되지 않은 인용은 제거되고, 유효한 인용이 없으면 답변 문장 없이 근거 없음으로 응답하며, 검색 결과가 비면 LLM을 호출하지 않는다 · evidence: `mise run check:harness` → 통과 (거짓 인용 제거, 근거 없음 4가지, 검색 결과가 없으면 LLM 호출 0회)

### Frontend
cleanup: 쓰지 않게 된 조문 목록 화면과 스타일 제거 · 2026-12-26 19:54
checkpoint: ruff·vet·oxlint ✓ · ty·tsc ✓ · format ✓ · pytest·go test·vitest ✓ · 2026-12-26 19:54

- [x] T3.3 답변 문장에 인용 번호를 붙이고, 근거 없음과 LLM 오류를 구분해 보여준다 · covers: R3, R5, R6, R7 · files: `web/` · verify: `mise run check`와 브라우저 확인 · accept: 인용 번호를 마우스나 키보드로 선택하면 번호가 강조되고 오른쪽 패널에 원문이 열리며, 근거 없음과 오류의 안내가 다르다 · evidence: `mise run check` → vitest 11개 통과 · 브라우저(가짜 OpenAI 서버) → 인용 강조와 원문 패널, 근거 없음 안내, 키 없음 오류 안내 확인
- [x] T3.4 실제 모델로 확인하고 README를 갱신한다 · covers: R3, R5 · files: `README.md` · verify: 브라우저 확인 · accept: 탄핵소추 질문은 3분의 2 이상과 제65조로 답하고, 대통령 월급 질문은 근거 없음이 나오며, README대로 실행할 수 있다 · evidence: 실제 `gpt-6-luna` → 탄핵소추 3번 모두 3분의 2 이상과 제65조, 대통령 월급 4번 모두 근거 없음 (검색어 추가 뒤에는 10번 중 8번, 2번은 "규정되어 있지 않다"고 답함) · 브라우저에서 답변, 원문 패널, 근거 없음 확인

## Fixes

### Fixes
cleanup: 정리할 것 없음 · 2026-12-26 20:29
checkpoint: 전체 검사 ✓ · 2026-12-26 20:29

- [x] F1 답변 문장을 쓴 뒤에 답변 가능 여부를 판정한다 · covers: R5 · evidence: 실제 모델 → 대통령 월급 20번 모두 근거 없음, 답이 있는 질문 29번 모두 답함
- [x] F2 쓰지 않는 `retrieval.Client.Health`를 지운다 · evidence: `mise run check` → 통과

cleanup (final): 쓰지 않는 코드 삭제 · 2026-12-26 20:29
