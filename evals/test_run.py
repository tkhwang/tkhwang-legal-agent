import json

import pytest
from run import DATASET, ROOT, Question, average, evaluate

DATA = ROOT.parent / "retrieval/src/legal_retrieval/data/constitution.json"


def question(*expected: str) -> Question:
    return {"type": "일상어", "question": "질문", "expected": list(expected)}


def test_two_answers_with_one_in_the_top_five() -> None:
    result = evaluate(question("a", "b"), ["x", "a", "y", "z", "w", "b"])

    assert result["recall_at_5"] == 0.5
    assert result["reciprocal_rank"] == 0.5
    assert (result["found"], result["missed"]) == (["a"], ["b"])
    assert result["ranks"] == {"a": 2, "b": 6}
    assert result["top_5"] == ["x", "a", "y", "z", "w"]


def test_rank_below_five_counts_for_mrr_only() -> None:
    result = evaluate(question("a"), ["1", "2", "3", "4", "5", "6", "7", "a"])

    assert (result["recall_at_5"], result["reciprocal_rank"]) == (0, 1 / 8)


@pytest.mark.parametrize("retrieved", [[], ["x"]])
def test_answer_not_retrieved_scores_zero(retrieved: list[str]) -> None:
    result = evaluate(question("a"), retrieved)

    assert (result["recall_at_5"], result["reciprocal_rank"]) == (0, 0)
    assert (result["missed"], result["ranks"]) == (["a"], {"a": None})


def test_average_over_questions() -> None:
    results = [
        evaluate(question("a"), ["a"]),
        evaluate(question("a"), ["x", "a"]),
        evaluate(question("a"), ["x"]),
        evaluate(question("a", "b"), ["a"]),
    ]

    # Recall (1 + 1 + 0 + 0.5) / 4, MRR (1 + 1/2 + 0 + 1) / 4
    assert average(results) == {"recall_at_5": 0.625, "mrr": 0.625}


def test_dataset_has_ten_questions_with_existing_answers() -> None:
    questions = json.loads(DATASET.read_text(encoding="utf-8"))
    ids = {item["id"] for item in json.loads(DATA.read_text(encoding="utf-8"))["provisions"]}

    assert len({item["question"] for item in questions}) == 10
    assert {item["type"] for item in questions} == {"일상어", "법률 용어", "전문"}
    assert all(item["expected"] and set(item["expected"]) <= ids for item in questions)
