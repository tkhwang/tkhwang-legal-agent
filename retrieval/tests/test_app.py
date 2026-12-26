import pytest
from fastapi.testclient import TestClient

from legal_retrieval.app import app

client = TestClient(app)


def test_health() -> None:
    response = client.get("/health")

    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


@pytest.mark.parametrize(
    ("query", "expected"),
    [
        ("탄핵소추", "constitution:65"),
        ("제65조", "constitution:65"),
        ("3ㆍ1운동", "constitution:preamble"),
    ],
)
def test_search_finds_the_provision_in_the_top_five(query: str, expected: str) -> None:
    response = client.post("/search", json={"query": query})

    assert response.status_code == 200
    hits = response.json()["hits"]
    assert len(hits) <= 5
    assert expected in [hit["id"] for hit in hits]
    scores = [hit["score"] for hit in hits]
    assert scores == sorted(scores, reverse=True)


def test_search_returns_the_original_text_and_its_source() -> None:
    hits = client.post("/search", json={"query": "탄핵소추"}).json()["hits"]

    hit = next(hit for hit in hits if hit["id"] == "constitution:65")
    assert hit["label"] == "제65조"
    assert hit["law_title"] == "대한민국헌법"
    assert hit["source"] == "법제처 국가법령정보센터"
    assert "국회재적의원 3분의 2 이상의 찬성" in hit["units"][1]["text"]


def test_search_without_a_match_is_empty() -> None:
    response = client.post("/search", json={"query": "xyz"})

    assert response.status_code == 200
    assert response.json() == {"hits": []}


@pytest.mark.parametrize(
    "body", [{"query": "  "}, {"query": "가" * 501}, {"query": "국회", "top_k": 0}, {}]
)
def test_search_rejects_invalid_requests(body: dict[str, object]) -> None:
    assert client.post("/search", json=body).status_code == 422
