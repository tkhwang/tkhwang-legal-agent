"""법제처 Open API 인증값과 IP 등록이 올바른지 헌법 조회로 확인한다."""

import os
import sys

from legal_retrieval.law_api import LawApi, LawApiError


def main() -> int:
    try:
        api = LawApi(os.environ.get("LAW_API_OC", ""))
        law_id = api.find_current_law_id("대한민국헌법")
        law = api.get_current_law(law_id)
    except LawApiError as error:
        print(f"Open API 확인 실패: {error}", file=sys.stderr)
        return 1
    effective_date = next(law.iter("시행일자"), None)
    if effective_date is None or not effective_date.text:
        print("Open API 확인 실패: 본문 응답에 시행일자가 없습니다", file=sys.stderr)
        return 1
    print(f"Open API 확인 성공: 대한민국헌법 (법령ID {law_id}, 시행일 {effective_date.text})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
