from typing import Annotated, Literal

from fastapi import FastAPI
from pydantic import BaseModel, Field, StringConstraints

from legal_retrieval.bm25 import BM25
from legal_retrieval.provisions import Provision, load_constitution

app = FastAPI(
    title="Legal Retrieval API",
    version="0.1.0",
    description="harness가 호출하는 검색 API",
)

_law = load_constitution()
_index = BM25([f"{item.label} {item.heading}\n{item.full_text()}" for item in _law.provisions])


class Health(BaseModel):
    status: Literal["ok"]


class SearchRequest(BaseModel):
    query: Annotated[str, StringConstraints(strip_whitespace=True, min_length=1, max_length=500)]
    top_k: Annotated[int, Field(ge=1, le=20)] = 5


class SearchHit(Provision):
    law_title: str
    source: str
    score: float


class SearchResponse(BaseModel):
    hits: list[SearchHit]


@app.get("/health", operation_id="getHealth", summary="서비스 상태 확인")
def get_health() -> Health:
    return Health(status="ok")


@app.post("/search", operation_id="searchProvisions", summary="관련 조문 검색")
def search_provisions(request: SearchRequest) -> SearchResponse:
    return SearchResponse(
        hits=[
            SearchHit(
                **_law.provisions[index].model_dump(),
                law_title=_law.title,
                source=_law.source,
                score=score,
            )
            for index, score in _index.search(request.query, request.top_k)
        ]
    )
