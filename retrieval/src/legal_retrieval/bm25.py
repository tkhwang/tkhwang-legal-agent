"""글자 bigram을 쓰는 BM25 검색.

형태소 분석 없이도 "탄핵소추에는"과 "탄핵소추"가 만나도록 단어를 두 글자씩 겹쳐 자른다.
"""

import math
import re
from collections import Counter
from collections.abc import Sequence

K1 = 1.5
B = 0.75

_WORD = re.compile(r"[0-9a-z가-힣]+")


def tokenize(text: str) -> list[str]:
    tokens: list[str] = []
    for word in _WORD.findall(text.lower()):
        if len(word) == 1:
            tokens.append(word)
        else:
            tokens.extend(word[index : index + 2] for index in range(len(word) - 1))
    return tokens


class BM25:
    def __init__(self, documents: Sequence[str]) -> None:
        self._frequencies = [Counter(tokenize(document)) for document in documents]
        self._lengths = [counts.total() for counts in self._frequencies]
        self._average_length = sum(self._lengths) / len(documents) if documents else 0.0
        self._document_frequency = Counter(
            token for counts in self._frequencies for token in counts
        )

    def search(self, query: str, top_k: int) -> list[tuple[int, float]]:
        """일치하는 문서의 (순번, 점수)를 높은 점수부터 준다. 동점이면 앞선 문서가 먼저다."""
        tokens = set(tokenize(query))
        scores = [
            (index, score)
            for index in range(len(self._frequencies))
            if (score := self._score(tokens, index)) > 0
        ]
        return sorted(scores, key=lambda hit: (-hit[1], hit[0]))[:top_k]

    def _score(self, tokens: set[str], index: int) -> float:
        counts = self._frequencies[index]
        matched = [token for token in tokens if token in counts]
        if not matched:
            return 0.0
        length_factor = K1 * (1 - B + B * self._lengths[index] / self._average_length)
        return math.fsum(
            self._idf(token) * counts[token] * (K1 + 1) / (counts[token] + length_factor)
            for token in matched
        )

    def _idf(self, token: str) -> float:
        containing = self._document_frequency[token]
        return math.log(1 + (len(self._frequencies) - containing + 0.5) / (containing + 0.5))
