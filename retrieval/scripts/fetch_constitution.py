"""법제처 Open API에서 현행 헌법을 받아 정규화한 데이터 파일로 저장한다."""

import os
import sys

from legal_retrieval.law_api import LawApi, LawApiError
from legal_retrieval.provisions import CONSTITUTION_PATH, ProvisionError, parse_law


def main() -> int:
    try:
        api = LawApi(os.environ.get("LAW_API_OC", ""))
        root = api.get_current_law(api.find_current_law_id("대한민국헌법"))
        law = parse_law(root, "constitution")
    except (LawApiError, ProvisionError) as error:
        print(f"헌법 수집 실패: {error}", file=sys.stderr)
        return 1
    CONSTITUTION_PATH.parent.mkdir(exist_ok=True)
    CONSTITUTION_PATH.write_text(law.model_dump_json(indent=2) + "\n", encoding="utf-8")
    print(f"{law.title} {len(law.provisions)}개 저장 (시행 {law.effective_date})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
