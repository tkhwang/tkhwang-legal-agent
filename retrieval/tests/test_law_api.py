import urllib.error
import urllib.parse
from email.message import Message

import pytest

from legal_retrieval.law_api import Fetch, LawApi, LawApiError

OC = "secret-oc"

# 2026-12-26에 등록되지 않은 인증값으로 호출해 받은 실제 응답 (msg는 앞부분만 줄임)
UNAUTHORIZED = """<?xml version="1.0" encoding="UTF-8"?>
<Response>
    <result>사용자 정보 검증에 실패하였습니다.</result>
    <msg>정확한 서버장비의 IP주소 및 도메인주소를 등록해 주세요.</msg>
</Response>"""


def respond(body: str, calls: list[str] | None = None) -> Fetch:
    def fetch(url: str) -> bytes:
        if calls is not None:
            calls.append(url)
        return body.encode()

    return fetch


def search_result(*laws: tuple[str, str]) -> str:
    items = "".join(
        f"<law><법령명한글>{name}</법령명한글><법령ID>{law_id}</법령ID></law>"
        for name, law_id in laws
    )
    return f"<LawSearch>{items}</LawSearch>"


def test_finds_only_the_exact_name() -> None:
    calls: list[str] = []
    body = search_result(("헌법재판소법", "000001"), ("대한민국헌법", "001444"))

    assert LawApi(OC, respond(body, calls)).find_current_law_id("대한민국헌법") == "001444"

    url = urllib.parse.urlsplit(calls[0])
    assert url.scheme == "https"
    assert url.path == "/DRF/lawSearch.do"
    query = urllib.parse.parse_qs(url.query)
    assert query["OC"] == [OC]
    assert query["target"] == ["eflaw"]
    assert query["nw"] == ["3"]
    assert query["query"] == ["대한민국헌법"]


@pytest.mark.parametrize("laws", [(), (("대한민국헌법", "1"), ("대한민국헌법", "2"))])
def test_rejects_missing_or_ambiguous_law(laws: tuple[tuple[str, str], ...]) -> None:
    with pytest.raises(LawApiError, match="하나로 정할 수 없습니다"):
        LawApi(OC, respond(search_result(*laws))).find_current_law_id("대한민국헌법")


def test_gets_the_current_law_by_id() -> None:
    calls: list[str] = []

    root = LawApi(OC, respond("<법령><조문/></법령>", calls)).get_current_law("001444")

    assert root.tag == "법령"
    assert "/DRF/lawService.do?" in calls[0]
    assert urllib.parse.parse_qs(urllib.parse.urlsplit(calls[0]).query)["ID"] == ["001444"]


def test_reports_unregistered_caller() -> None:
    with pytest.raises(LawApiError, match="IP주소 및 도메인주소를 등록"):
        LawApi(OC, respond(UNAUTHORIZED)).get_current_law("001444")


def test_rejects_non_xml_response() -> None:
    with pytest.raises(LawApiError, match="XML이 아닙니다"):
        LawApi(OC, respond("점검 중")).get_current_law("001444")


def test_requires_a_key() -> None:
    with pytest.raises(LawApiError, match="LAW_API_OC"):
        LawApi(" ")


@pytest.mark.parametrize("kind", ["http", "timeout"])
def test_network_errors_do_not_leak_the_key(kind: str) -> None:
    def fetch(url: str) -> bytes:
        if kind == "http":
            raise urllib.error.HTTPError(url, 500, url, Message(), None)
        raise TimeoutError(url)

    with pytest.raises(LawApiError) as caught:
        LawApi(OC, fetch).get_current_law("001444")

    assert OC not in str(caught.value)
    assert caught.value.__suppress_context__
