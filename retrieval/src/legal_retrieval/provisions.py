"""법령 조문 데이터 모델과 법제처 응답 정규화.

ID는 `법령:조:항:호` 순서다. 가지조문은 `82-8`(제82조의8), 항 없이 호만 있으면
항 자리에 0을 쓴다. 예: `constitution:65:2`(제65조 제2항), `constitution:89:0:1`(제89조 제1호)
"""

import re
import xml.etree.ElementTree as ET
from collections.abc import Iterator
from pathlib import Path

from pydantic import BaseModel

SOURCE = "법제처 국가법령정보센터"
CONSTITUTION_PATH = Path(__file__).parent / "data" / "constitution.json"
_CONSTITUTION_IDS = ["constitution:preamble", *(f"constitution:{n}" for n in range(1, 131))]

_CIRCLED_NUMBERS = {chr(ord("①") + index): index + 1 for index in range(20)}
_ARTICLE_HEAD = re.compile(r"^제\d+조(?:의\d+)?(?:\([^)]*\))?\s*")
_HEADING = re.compile(r"^제\d+(편|장|절|관)(?:의\d+)?\s")
_HEADING_LEVELS = "편장절관"


class ProvisionError(ValueError):
    """법제처 응답이 예상한 구조와 다르다."""


class Unit(BaseModel):
    """조 아래의 항 또는 호."""

    id: str
    label: str
    text: str
    units: list["Unit"] = []


class Provision(BaseModel):
    """검색과 인용의 단위인 조 하나 또는 전문."""

    id: str
    label: str
    heading: str
    effective_date: str
    text: str
    units: list[Unit] = []

    def full_text(self) -> str:
        """항과 호까지 포함한 원문."""
        return "\n".join(part for part in _texts(self) if part)


class Law(BaseModel):
    id: str
    title: str
    effective_date: str
    source: str
    provisions: list[Provision]


def load_constitution(path: Path = CONSTITUTION_PATH) -> Law:
    law = Law.model_validate_json(path.read_bytes())
    _check_constitution(law)
    return law


def save_constitution(law: Law, path: Path = CONSTITUTION_PATH) -> None:
    """검사를 통과한 헌법만 저장한다. 도중에 멈춰도 기존 파일은 온전히 남는다."""
    _check_constitution(law)
    path.parent.mkdir(exist_ok=True)
    temporary = path.with_suffix(".tmp")
    temporary.write_text(law.model_dump_json(indent=2) + "\n", encoding="utf-8")
    temporary.replace(path)


def _check_constitution(law: Law) -> None:
    ids = [item.id for item in law.provisions]
    if ids != _CONSTITUTION_IDS:
        raise ProvisionError(
            f"헌법은 전문과 제1조~제130조가 순서대로 하나씩 있어야 합니다: {len(ids)}개"
        )


def parse_law(root: ET.Element, law_id: str) -> Law:
    """법제처 현행법령 본문 응답을 정규화한다. 부칙은 포함하지 않는다."""
    provisions: list[Provision] = []
    preamble: list[ET.Element] = []
    headings: dict[int, str] = {}
    for element in root.iterfind("조문/조문단위"):
        content = _text(element, "조문내용")
        if _text(element, "조문여부") == "조문":
            provisions.append(_parse_article(element, law_id, " ".join(headings.values())))
        elif _text(element, "조문번호") == "0":
            preamble.append(element)
        elif match := _HEADING.match(content):
            level = _HEADING_LEVELS.index(match[1])
            headings = {key: text for key, text in headings.items() if key < level}
            headings[level] = content
        else:
            raise ProvisionError(f"알 수 없는 제목입니다: {content[:30]}")
    if not provisions:
        raise ProvisionError("응답에 조문이 없습니다")
    return Law(
        id=law_id,
        title=_required(root, "기본정보/법령명_한글"),
        effective_date=_date(_required(root, "기본정보/시행일자")),
        source=SOURCE,
        provisions=[*_parse_preamble(preamble, law_id), *provisions],
    )


def _parse_preamble(elements: list[ET.Element], law_id: str) -> list[Provision]:
    # 전문은 제목("전문"), 본문, 공포 연월일로 나뉘어 온다. 본문만 남긴다.
    bodies = [
        element
        for element in elements
        if (text := _text(element, "조문내용")) != "전문"
        and not re.fullmatch(r"\d+년 \d+월 \d+일", text)
    ]
    if not bodies:
        return []
    if len(bodies) > 1:
        raise ProvisionError(f"전문이 {len(bodies)}개입니다")
    return [
        Provision(
            id=f"{law_id}:preamble",
            label="전문",
            heading="",
            effective_date=_date(_required(bodies[0], "조문시행일자")),
            text=_required(bodies[0], "조문내용"),
        )
    ]


def _parse_article(element: ET.Element, law_id: str, heading: str) -> Provision:
    number = _required(element, "조문번호")
    branch = _text(element, "조문가지번호")
    article_id = f"{law_id}:{number}" + (f"-{branch}" if branch else "")
    units: list[Unit] = []
    for paragraph in element.iterfind("항"):
        marker = _text(paragraph, "항번호")
        if marker:
            index = _CIRCLED_NUMBERS.get(marker)
            if index is None:
                raise ProvisionError(f"{article_id}: 알 수 없는 항 번호입니다: {marker}")
            paragraph_id = f"{article_id}:{index}"
            units.append(
                Unit(
                    id=paragraph_id,
                    label=f"제{index}항",
                    text=_required(paragraph, "항내용"),
                    units=_parse_items(paragraph, paragraph_id),
                )
            )
        elif text := _text(paragraph, "항내용"):
            raise ProvisionError(f"{article_id}: 번호 없는 항에 내용이 있습니다: {text[:30]}")
        else:
            units.extend(_parse_items(paragraph, f"{article_id}:0"))
    return Provision(
        id=article_id,
        label=f"제{number}조" + (f"의{branch}" if branch else ""),
        heading=heading,
        effective_date=_date(_required(element, "조문시행일자")),
        text=_ARTICLE_HEAD.sub("", _required(element, "조문내용")),
        units=units,
    )


def _parse_items(paragraph: ET.Element, parent_id: str) -> list[Unit]:
    items = []
    for item in paragraph.iterfind("호"):
        number = _required(item, "호번호").rstrip(".")
        items.append(
            Unit(
                id=f"{parent_id}:{number}",
                label=f"제{number}호",
                text=_required(item, "호내용"),
            )
        )
    return items


def _texts(node: Provision | Unit) -> Iterator[str]:
    yield node.text
    for unit in node.units:
        yield from _texts(unit)


def _text(element: ET.Element, path: str) -> str:
    return (element.findtext(path) or "").strip()


def _required(element: ET.Element, path: str) -> str:
    text = _text(element, path)
    if not text:
        raise ProvisionError(f"응답에 {path} 값이 없습니다")
    return text


def _date(value: str) -> str:
    if not re.fullmatch(r"\d{8}", value):
        raise ProvisionError(f"날짜 형식이 아닙니다: {value}")
    return f"{value[:4]}-{value[4:6]}-{value[6:]}"
