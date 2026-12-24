from typing import Literal

from fastapi import FastAPI
from pydantic import BaseModel

app = FastAPI(
    title="Legal Retrieval API",
    version="0.1.0",
    description="harness가 호출하는 검색 API",
)


class Health(BaseModel):
    status: Literal["ok"]


@app.get("/health", operation_id="getHealth", summary="서비스 상태 확인")
def get_health() -> Health:
    return Health(status="ok")
