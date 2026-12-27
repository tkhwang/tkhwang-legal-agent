"""평가 질문으로 검색 API를 호출해 Recall@5와 MRR을 기록한다. LLM은 쓰지 않는다."""

import argparse
import json
import os
import sys
import urllib.request
from datetime import datetime
from pathlib import Path
from typing import TypedDict

ROOT = Path(__file__).resolve().parent
DATASET = ROOT / "constitution.json"
RECALL_K = 5
# 순위는 검색 API가 허용하는 최대 개수까지 본다.
SEARCH_DEPTH = 20


class Question(TypedDict):
    type: str
    question: str
    expected: list[str]


class Result(Question):
    recall_at_5: float
    reciprocal_rank: float
    found: list[str]
    missed: list[str]
    ranks: dict[str, int | None]
    top_5: list[str]


def evaluate(question: Question, retrieved: list[str]) -> Result:
    """정답 ID와 검색된 ID(순위순)를 비교한다."""
    expected = question["expected"]
    top = retrieved[:RECALL_K]
    ranks = {item: retrieved.index(item) + 1 if item in retrieved else None for item in expected}
    first = min((rank for rank in ranks.values() if rank is not None), default=None)
    found = [item for item in expected if item in top]
    return {
        **question,
        "recall_at_5": len(found) / len(expected),
        "reciprocal_rank": 1 / first if first else 0.0,
        "found": found,
        "missed": [item for item in expected if item not in top],
        "ranks": ranks,
        "top_5": top,
    }


def average(results: list[Result]) -> dict[str, float]:
    return {
        "recall_at_5": round(sum(item["recall_at_5"] for item in results) / len(results), 4),
        "mrr": round(sum(item["reciprocal_rank"] for item in results) / len(results), 4),
    }


def search(base_url: str, query: str) -> list[str]:
    request = urllib.request.Request(
        f"{base_url}/search",
        json.dumps({"query": query, "top_k": SEARCH_DEPTH}).encode(),
        {"Content-Type": "application/json"},
    )
    with urllib.request.urlopen(request, timeout=10) as response:
        return [hit["id"] for hit in json.load(response)["hits"]]


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("name", help="결과 파일 이름. 예: bm25-bigram")
    name = parser.parse_args().name
    base_url = os.environ.get("RETRIEVAL_URL", "http://127.0.0.1:8000")

    questions: list[Question] = json.loads(DATASET.read_text(encoding="utf-8"))
    try:
        results = [evaluate(item, search(base_url, item["question"])) for item in questions]
    except OSError as error:
        print(f"검색 서버({base_url}) 호출 실패: {error}", file=sys.stderr)
        return 1

    scores = average(results)
    report = {
        "name": name,
        "run_at": datetime.now().astimezone().isoformat(timespec="seconds"),
        "dataset": DATASET.name,
        "scores": scores,
        "questions": results,
    }
    output = ROOT / "results" / f"{name}.json"
    output.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    for item in results:
        print(f"{item['recall_at_5']:.1f}  {item['question']}  {item['ranks']}")
    print(f"Recall@5 {scores['recall_at_5']:.2f} · MRR {scores['mrr']:.2f} → {output}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
