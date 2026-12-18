# Threads 타래 원고 (`@golang.korea`)

- **발행 방식**: 5개 연속 스레드(타래), 각 글에 아래 추천 카드 첨부
- **원문 링크**: 마지막 타래(5/5)에 배치

---

## [1/5] 훅 + Go 새소식 (`01_cover.png`, `02_go_official.png`)

Golang News 2026년 11월호 핵심 소식 16편을 정리했습니다.

Go 공식 진영의 핵심 소식부터 굵직합니다.
- Go 오픈소스 17주년: 2027년 SIMD 정식 졸업·메모리 절감·proposal 프로세스 개편 예고
- encoding/json/v2 공식 가이드: 최대 10배 빨라진 언마샬링 성능과 안전한 기본값, v1↔v2 점진 전환 안내
- 제네릭 Set·Map(x/exp/collection) 제안 승인 및 11월 24일 Go 1.28 개발 동결(SIMD 기본 활성화)

---

## [2/5] 주요 릴리스 ① (`03_new_projects_1.png`)

핵심 오픈소스 생태계에서도 반가운 메이저 릴리스가 이어졌습니다.

- go-yaml v4.0.0: 아카이브된 yaml.v3의 공식 후속작으로 Load/Dump 옵션, 플러그인, 디버깅 CLI를 추가했습니다.
- Yaegi v2: go/types와 SSA 기반으로 전면 재작성해 Go 표준 테스트 통과 개수를 641개에서 1,044개(1,066개 중)로 끌어올렸습니다.
- Ekuma: Ebitengine 제작자가 공개한 순수 Go ES2026 자바스크립트 엔진으로 test262 99.99% 통과와 goja 대비 약 8배 속도를 기록했습니다.

---

## [3/5] 주요 릴리스 ② (`04_new_projects_2.png`)

개발 도구와 런타임 실험도 흥미롭습니다.

- GoLand 2026.3 출시: JetBrains Air 워크트리 에이전트 통합과 함께, VS Code·Cursor에서도 GoLand 코드 인텔리전스를 써볼 수 있는 무료 프리뷰가 공개되었습니다.
- tabc: 헤드리스 Chromium 내부의 Wasm 리눅스 커널 위에서 별도 VM 없이 컨테이너를 띄우는 Go OCI 런타임 실험도 주목받았습니다.

---

## [4/5] 튜토리얼 & 기술 회고 (`05_tutorials.png`, `06_deep_dives.png`)

실무 엔지니어링을 다룬 글도 알찹니다.

- Alex Edwards의 2026 Go 툴링 총정리 & //go:embed 컴파일러·링커 내부 동작 추적
- 100만 개 문자열을 16KB로 집계하는 확률적 자료구조(Bloom Filter·HyperLogLog 등)
- Resend의 Node.js → Go 이메일 API 마이그레이션 경험기
- Fyne·Cogent Core·Wails·templ+htmx·Qt GUI 5종 비교, Go 컴파일러 PGO 내부, Go 1.28 return {}, err 분석

---

## [5/5] 아카이브 링크 & 질문 (`07_outro.png`)

11월호에 실린 16편의 전체 요약과 원문 링크는 웹 아카이브와 GitHub에서 바로 확인하실 수 있습니다.

11월 소식 중 가장 기대되는 변화(json/v2, 제네릭 Set/Map, return {}, err 등)는 무엇인가요?

웹 아카이브: https://golangkorea.github.io/social-posts/news/2026-11/
GitHub 원문: https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md
