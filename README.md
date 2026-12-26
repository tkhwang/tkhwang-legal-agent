# tkhwang-legal-agent

한국 법령과 판례를 근거로 답하는 법률 에이전트. RAG와 agent의 원리를 직접 구현하며 배우는 프로젝트입니다.

> 학습용 프로젝트이며 법률 자문을 제공하지 않습니다.

[개발 로드맵](docs/roadmap.md)에서 단계별 작업과 진행 상황을 확인할 수 있습니다.

## 구조

```text
web (TypeScript) ──▶ harness (Go) ──▶ retrieval (Python)
```

| 폴더 | 역할 | 상태 |
|---|---|---|
| `contracts/` | 서비스 사이의 OpenAPI 규격 (서버 코드에서 생성) | 골격 |
| `retrieval/` | 법령·판례 수집, 색인, 검색 | 골격 |
| `harness/` | 에이전트 루프, 도구 실행, 검증 | 골격 |
| `web/` | 채팅, 인용 원문, 문서 편집 | 예정 |
| `evals/` | 질문·정답 평가셋 | 예정 |

- 폴더끼리 코드를 직접 가져다 쓰지 않고 `contracts/`의 규격으로만 통신합니다.
- `retrieval`은 검색만 제공합니다. LLM 호출과 재검색 판단은 `harness`가 맡습니다.
- RAG는 두 폴더가 함께 만듭니다. `retrieval`이 근거를 찾고, `harness`가 그 근거로 답을 생성합니다.

## 오픈소스 활용

핵심 원리(에이전트 루프, 검색 결합, 인용 검증)는 직접 구현하고, 나머지는 오픈소스를 적극 활용합니다.

| 형태 | 두는 곳 | 버전 고정 |
|---|---|---|
| 라이브러리 | 쓰는 폴더의 `pyproject.toml`, `go.mod`, `package.json` | lock 파일 |
| 서버 (DB, 검색 엔진, 추적 도구) | 루트 `compose.yaml` | 이미지 태그 |
| 모델 (임베딩, reranker) | `retrieval/` 설정 | 모델 ID와 revision |
| 복사하거나 고친 코드 | `third_party/<이름>/` | `UPSTREAM.md`에 원본 주소와 커밋 |

- 해당 파일과 폴더는 처음 필요할 때 만듭니다.
- 검색 엔진, 임베딩, reranker, LLM은 교체하며 비교할 수 있도록 우리 인터페이스 뒤에 둡니다. 외부 라이브러리의 타입을 `contracts/`에 노출하지 않습니다.
- 복사한 코드에는 원본 `LICENSE`를 함께 두고 루트 `NOTICE`에 기록합니다.
- 추가하기 전에 라이선스를 확인합니다. AGPL이나 상업적 이용 제한이 있으면 먼저 검토합니다.

## 시작하기

[mise](https://mise.jdx.dev/)가 uv, Go 등 도구의 버전과 명령을 관리합니다. Python은 uv가 설치합니다.

```bash
mise trust && mise install   # 처음 한 번 (worktree마다)
mise run setup               # 의존성 설치
mise run check               # 전체 lint, 타입 검사, 테스트

mise run dev:retrieval       # 터미널 1: 검색 서버
mise run run:harness         # 터미널 2: 연결 확인
```

`mise tasks`로 전체 명령을 볼 수 있습니다. 포트를 바꾸려면 서버는 `RETRIEVAL_PORT`, 하네스는 `RETRIEVAL_URL`을 설정합니다.

API를 바꾸면 `mise run contracts`로 `contracts/`를 다시 생성해 함께 커밋합니다. 최신이 아니면 CI가 실패합니다.
