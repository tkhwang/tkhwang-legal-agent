import xml.etree.ElementTree as ET
from collections.abc import Iterator
from pathlib import Path

import pytest

from legal_retrieval.provisions import (
    Provision,
    ProvisionError,
    Unit,
    load_constitution,
    parse_law,
    save_constitution,
)


def entry(number: str, kind: str, content: str, body: str = "") -> str:
    return (
        f"<조문단위><조문번호>{number}</조문번호><조문여부>{kind}</조문여부>"
        f"<조문시행일자>20260101</조문시행일자><조문내용>{content}</조문내용>{body}</조문단위>"
    )


def law(*entries: str) -> ET.Element:
    return ET.fromstring(
        "<법령><기본정보><법령명_한글>시험법</법령명_한글><시행일자>20260101</시행일자></기본정보>"
        f"<조문>{''.join(entries)}</조문>"
        "<부칙><부칙단위><부칙내용>제1조 공포한 날부터 시행한다.</부칙내용></부칙단위></부칙>"
        "</법령>"
    )


def units_of(node: Provision | Unit) -> Iterator[Unit]:
    for unit in node.units:
        yield unit
        yield from units_of(unit)


def test_constitution_has_the_preamble_and_every_article_once() -> None:
    constitution = load_constitution()

    assert [item.id for item in constitution.provisions] == [
        "constitution:preamble",
        *(f"constitution:{number}" for number in range(1, 131)),
    ]
    assert constitution.effective_date == "1988-02-25"
    assert {item.effective_date for item in constitution.provisions} == {"1988-02-25"}


def test_constitution_ids_are_unique_and_texts_are_not_empty() -> None:
    provisions = load_constitution().provisions
    units = [unit for item in provisions for unit in units_of(item)]
    ids = [item.id for item in provisions] + [unit.id for unit in units]

    assert len(ids) == len(set(ids))
    assert all(item.full_text() for item in provisions)
    assert all(unit.text for unit in units)


def test_constitution_keeps_paragraphs_and_items() -> None:
    by_id = {item.id: item for item in load_constitution().provisions}

    article_65 = by_id["constitution:65"]
    assert [unit.label for unit in article_65.units] == ["제1항", "제2항", "제3항", "제4항"]
    assert "국회재적의원 3분의 2 이상의 찬성" in article_65.units[1].text
    assert by_id["constitution:89"].units[16].id == "constitution:89:0:17"
    assert by_id["constitution:88"].heading == "제4장 정부 제2절 행정부 제2관 국무회의"
    assert by_id["constitution:101"].heading == "제5장 법원"


def test_supplementary_provisions_are_left_out() -> None:
    parsed = parse_law(law(entry("1", "조문", "제1조(목적) 이 법은 시험한다.")), "test")

    assert [item.full_text() for item in parsed.provisions] == ["이 법은 시험한다."]


def test_branch_articles_and_items_under_paragraphs_get_their_own_ids() -> None:
    body = (
        "<조문가지번호>8</조문가지번호><항><항번호>①</항번호><항내용>①다음과 같다.</항내용>"
        "<호><호번호>1.</호번호><호내용>1. 첫째</호내용></호></항>"
    )
    parsed = parse_law(law(entry("82", "조문", "제82조의8(딥페이크)", body)), "test")

    article = parsed.provisions[0]
    assert (article.id, article.label, article.text) == ("test:82-8", "제82조의8", "")
    assert article.units[0].id == "test:82-8:1"
    assert article.units[0].units[0].id == "test:82-8:1:1"


@pytest.mark.parametrize(
    "broken",
    [
        entry("1", "전문", "알 수 없는 제목"),
        entry("1", "조문", ""),
        "",
        entry("0", "전문", "전문만 있는 응답"),
        entry("1", "조문", "제1조", "<항><항내용>번호 없는 본문</항내용></항>"),
        entry("1", "조문", "제1조", "<항><항번호>가</항번호><항내용>내용</항내용></항>"),
        entry("0", "전문", "첫 번째 전문") + entry("0", "전문", "두 번째 전문"),
    ],
)
def test_unexpected_structure_is_an_error(broken: str) -> None:
    with pytest.raises(ProvisionError):
        parse_law(law(broken), "test")


def test_saved_constitution_can_be_loaded_again(tmp_path: Path) -> None:
    path = tmp_path / "constitution.json"
    constitution = load_constitution()

    save_constitution(constitution, path)

    assert load_constitution(path) == constitution
    assert list(tmp_path.iterdir()) == [path]


def test_incomplete_constitution_is_neither_saved_nor_loaded(tmp_path: Path) -> None:
    path = tmp_path / "constitution.json"
    path.write_text("기존 파일", encoding="utf-8")
    constitution = load_constitution()
    incomplete = constitution.model_copy(update={"provisions": constitution.provisions[:-1]})

    with pytest.raises(ProvisionError):
        save_constitution(incomplete, path)
    assert path.read_text(encoding="utf-8") == "기존 파일"

    path.write_text(incomplete.model_dump_json(), encoding="utf-8")
    with pytest.raises(ProvisionError):
        load_constitution(path)
