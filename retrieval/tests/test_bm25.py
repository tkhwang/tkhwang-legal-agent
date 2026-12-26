import math

import pytest

from legal_retrieval.bm25 import BM25, tokenize


def test_tokenize_splits_words_into_overlapping_pairs() -> None:
    assert tokenize("탄핵소추, 제65조ㆍ법 AI") == [
        "탄핵",
        "핵소",
        "소추",
        "제6",
        "65",
        "5조",
        "법",
        "ai",
    ]


def test_scores_match_the_formula() -> None:
    # 문서 3개, 평균 길이 (1 + 3 + 2) / 3 = 2. "국회"는 앞의 두 문서에 한 번씩 나온다.
    index = BM25(["국회", "국회 법원 정부", "정부 법원"])
    idf = math.log(1 + 1.5 / 2.5)

    hits = index.search("국회", 3)

    assert [position for position, _ in hits] == [0, 1]
    assert hits[0][1] == pytest.approx(idf * 2.5 / (1 + 1.5 * (0.25 + 0.75 * 1 / 2)))
    assert hits[1][1] == pytest.approx(idf * 2.5 / (1 + 1.5 * (0.25 + 0.75 * 3 / 2)))


def test_ties_keep_document_order_and_top_k_limits_results() -> None:
    index = BM25(["국회", "국회", "국회"])

    assert [position for position, _ in index.search("국회", 2)] == [0, 1]


@pytest.mark.parametrize("query", ["경제", "!?"])
def test_no_match_returns_nothing(query: str) -> None:
    assert BM25(["국회"]).search(query, 5) == []


def test_empty_index_returns_nothing() -> None:
    assert BM25([]).search("국회", 5) == []
