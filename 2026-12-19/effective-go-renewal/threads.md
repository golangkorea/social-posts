# Threads 타래 원고 (`@golang.korea`)

- **발행 방식**: 4개 연속 스레드(타래), 각 글에 아래 추천 카드 + 원문/코드 하이라이트(`highlights/`) 페어링 첨부
- **원문 링크**: 마지막 타래(4/4)에 배치

---

## [1/4] 리뉴얼 안내 + 번역 최신화 (`images/01_cover.png`, `images/02_translation_update.png`, `highlights/01_code_loopvar_card.png`, `highlights/02_excerpt_concurrency_dark.png`)

「Effective Go (효과적인 Go 프로그래밍)」 한국어판이 전면 리뉴얼되었습니다.

이번 정비에서는 Go 1.26 기준으로 19개 전체 문서를 점검해 오탈자와 어색한 문장을 교정하고, 오래된 golang.org 링크를 공식 go.dev 경로로 전수 교체했습니다. Go 1.22 이후 변경된 for 루프 변수 스코프 설명도 최신 기준에 맞춰 반영했습니다.

---

## [2/4] Go 1.26 신규 웹 뷰어 오픈 (`images/03_new_viewer.png`)

보기 불편했던 레거시 GitBook 대신, Go 1.26으로 직접 만든 정적 문서 생성기(cmd/sitegen) 기반의 새 웹 뷰어(golangkorea.github.io/effective-go/)를 열었습니다.

Goldmark 마크다운 엔진과 Chroma 코드 하이라이팅을 적용했고, 저장소 main 브랜치가 업데이트되면 GitHub Actions로 즉시 자동 배포됩니다.

---

## [3/4] 읽기 경험과 16개 핵심 장 (`images/04_reading_ux.png`, `images/05_chapters.png`)

문서 읽는 흐름을 방해하지 않는 실용적인 기능도 담았습니다.

- ⌘K 또는 / 단축키로 즉시 문서 검색
- 라이트·다크 테마 전환 & 상단 읽기 진행률 바
- 한 번에 정주행하는 전체 보기(/all/) & 용어집(/glossary/)

포맷팅·명칭·제어구조부터 데이터·인터페이스·임베딩·동시성·에러 처리까지 Go다운 코드의 16개 핵심 장을 한층 쾌적하게 읽을 수 있습니다.

---

## [4/4] 링크 & 커뮤니티 질문 (`images/06_outro.png`)

Go를 막 시작하신 분도, 오랜만에 Go다운 관용구를 복습하고 싶은 분도 새 웹 뷰어에서 편하게 읽어보세요. 오탈자 제보와 번역 개선 PR도 언제든 열려 있습니다.

Effective Go에서 가장 기억에 남았거나 다시 읽고 싶은 챕터는 무엇인가요?

새 웹 문서: https://golangkorea.github.io/effective-go/
GitHub 저장소: https://github.com/golangkorea/effective-go
