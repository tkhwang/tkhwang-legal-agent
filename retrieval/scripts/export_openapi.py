"""FastAPI 코드에서 contracts/retrieval.openapi.yaml을 생성한다."""

import argparse
import sys
from pathlib import Path

import yaml

from legal_retrieval.app import app

CONTRACT = Path(__file__).parents[2] / "contracts" / "retrieval.openapi.yaml"
HEADER = "# 자동 생성 파일. 직접 고치지 말고 `mise run contracts`를 실행한다.\n"


def render() -> str:
    return HEADER + yaml.safe_dump(app.openapi(), sort_keys=False, allow_unicode=True)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="파일을 쓰지 않고 최신인지 검사")
    args = parser.parse_args()

    if not args.check:
        CONTRACT.write_text(render(), encoding="utf-8")
        return 0
    if not CONTRACT.exists() or CONTRACT.read_text(encoding="utf-8") != render():
        print(
            f"{CONTRACT.name}이 코드와 다릅니다. `mise run contracts`를 실행하세요.",
            file=sys.stderr,
        )
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
