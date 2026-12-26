# tk-workflow config

## Layout
- kind: multi-package
- docs home: .
- packages:
  - retrieval → retrieval
  - harness → harness
  - web → web

## Docs
- intents: docs/intents/
- specs: docs/specs/{module}/
- tasks_root: docs/tasks/
- backlog: docs/backlog.md

## Modules
| code | name | code locations |
|---|---|---|
| DOC | 법령·판례 수집, 파싱, 정규화, 청킹 | retrieval |
| RET | 색인, 키워드·벡터 검색, 재정렬 | retrieval |
| EVAL | 검색 및 답변 품질 평가 | evals (예정) |
| AGENT | 에이전트 루프, 근거 기반 답변 생성, 인용 검증 | harness |
| API | OpenAPI 규격 | contracts |
| WEB | 채팅 및 근거 원문 확인 | web |

## Verify
| package | typecheck | lint | format | test | build | fix | related tests |
|---|---|---|---|---|---|---|---|
| retrieval | cd retrieval && uv run --locked ty check --error-on-warning | cd retrieval && uv run --locked ruff check . | cd retrieval && uv run --locked ruff format --check . · enforce | cd retrieval && uv run --locked pytest | — | cd retrieval && uv run --locked ruff check --fix · cd retrieval && uv run --locked ruff format | — |
| harness | — | cd harness && go vet ./... | cd harness && files=$(gofmt -l .) && test -z "$files" · enforce | cd harness && go test -race ./... | cd harness && go build ./... | cd harness && gofmt -w | — |
| web | cd web && npm run typecheck | cd web && npm run lint | cd web && npm run format:check · enforce | cd web && npm test | cd web && npm run build | cd web && npx oxlint --fix · cd web && npx prettier --write | cd web && npx vitest related --run |

- 각 명령은 repo 루트에서 독립 실행한다. fix에는 패키지 기준 변경 파일 경로를 붙인다.
- 전체 검사: `mise run check`
- API 규격 검사: `mise run check:contracts`
- CI 검사: `mise run check:ci`

## Language
- conversation: ko
- documents: ko

## Peers
| name | kind | role | command |
|---|---|---|---|
| claude | claude | any | |
| grok | grok | any | |
| codex | codex | debate | |
