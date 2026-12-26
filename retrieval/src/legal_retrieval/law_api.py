"""법제처 국가법령정보 Open API 클라이언트.

가이드: https://open.law.go.kr/LSO/openApi/guideList.do
"""

import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET
from collections.abc import Callable

BASE_URL = "https://www.law.go.kr/DRF"
TIMEOUT_SECONDS = 30

type Fetch = Callable[[str], bytes]


class LawApiError(Exception):
    """Open API 호출 실패. 인증값이 드러나지 않도록 요청 URL은 담지 않는다."""


def _fetch(url: str) -> bytes:
    with urllib.request.urlopen(url, timeout=TIMEOUT_SECONDS) as response:
        return response.read()


class LawApi:
    def __init__(self, oc: str, fetch: Fetch = _fetch) -> None:
        if not oc.strip():
            raise LawApiError("LAW_API_OC가 비어 있습니다. .env.example을 참고해 설정하세요.")
        self._oc = oc.strip()
        self._fetch = fetch

    def find_current_law_id(self, name: str) -> str:
        """이름이 정확히 일치하는 현행 법령의 법령ID를 찾는다."""
        root = self._get("lawSearch.do", query=name, nw="3", display="100")
        ids = {
            law_id
            for law in root.iter("law")
            if (law.findtext("법령명한글") or "").strip() == name
            and (law_id := (law.findtext("법령ID") or "").strip())
        }
        if len(ids) != 1:
            raise LawApiError(f"현행 법령 '{name}'을 하나로 정할 수 없습니다: {len(ids)}건")
        return ids.pop()

    def get_current_law(self, law_id: str) -> ET.Element:
        """법령ID로 현행 법령의 본문 전체를 가져온다."""
        return self._get("lawService.do", ID=law_id)

    def _get(self, path: str, **params: str) -> ET.Element:
        query = urllib.parse.urlencode({"OC": self._oc, "target": "eflaw", "type": "XML", **params})
        try:
            body = self._fetch(f"{BASE_URL}/{path}?{query}")
        except urllib.error.HTTPError as error:
            raise LawApiError(f"{path}: HTTP {error.code}") from None
        except OSError as error:
            raise LawApiError(f"{path}: 연결 실패 ({type(error).__name__})") from None
        try:
            root = ET.fromstring(body)
        except ET.ParseError:
            raise LawApiError(f"{path}: 응답이 XML이 아닙니다") from None
        # 인증 실패도 HTTP 200으로 오고, 루트가 <Response>다.
        if root.tag == "Response":
            reason = " ".join(
                text.strip() for tag in ("result", "msg") if (text := root.findtext(tag))
            )
            raise LawApiError(f"{path}: {reason or '알 수 없는 오류'}")
        return root
