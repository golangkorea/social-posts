# 2026-12-19 · Go 언어 명세(golang-spec) 한국어판 Go 1.27 전면 리뉴얼

## 메타데이터

- **정리일**: 2026-12-19
- **원문 제목**: Go 프로그래밍 언어 명세 (한국어판 · Go 1.27)
- **원문 작성**: GDG Golang Korea (2026-12-18)
- **원문 URL**: https://github.com/golangkorea/golang-spec
- **웹 뷰어**: https://golangkorea.github.io/golang-spec/
- **배포 대상 채널**: Instagram (`@golang.korea`), Threads (`@golang.korea`), X (`@GolangKorea`), Facebook (`facebook.com/gdggo`), LinkedIn (`company/gdg-golang-korea`, `groups/14515625`)

---

## 핵심 요약

### 1. Go 1.27 공식 명세 19개 장 · 127개 섹션 100% 완역 & 교정
- 공식 [The Go Programming Language Specification](https://go.dev/ref/spec) (`go1.27`, May 26, 2026 기준)의 **19개 장 · 127개 전체 섹션**을 한국어(`ko/`)로 100% 번역 및 전수 재교정했습니다.
- 공식 영문 원문(`en/`) 역시 `go.dev/ref/spec`과 100% 동기화되어 한국어와 영문을 정확히 대조하며 읽을 수 있습니다.

### 2. Go 1.9 → Go 1.27 언어 진화 전수 반영
- **Go 1.13–1.17**: `0b`·`0o` 정수 리터럴, 16진 부동 소수점, 숫자 밑줄 구분자(`_`), 부호 있는 시프트 횟수, 슬라이스→배열 포인터 변환, `unsafe.Add` / `Slice`
- **Go 1.18–1.20**: 제네릭(타입 매개변수, 일반 인터페이스, `~T` 근사 요소, 합집합 요소, 타입 집합, 인스턴스화, 타입 추론), `any` / `comparable`, 슬라이스→배열 변환, `unsafe.SliceData` / `String` / `StringData`
- **Go 1.21–1.24**: 내장 함수 `min` / `max` / `clear`, 확장된 타입 추론, `for` 반복별 변수 스코프, 정수 `range`, 이터레이터 함수 `range`, 제네릭 타입 별칭
- **Go 1.27**: 메서드 선언의 타입 매개변수(제네릭 메서드), 모든 함수 할당 문맥에서의 타입 추론, 구조체 합성 리터럴의 중첩 필드 선택자 키

### 3. 외부 의존성 0개 순수 Go 웹 뷰어 & 자동 무결성 검증
- 외부 패키지 의존성이 전혀 없는 **순수 Go 표준 라이브러리 기반 정적 사이트 생성기(`internal/specweb`)**로 `golangkorea.github.io/golang-spec/` 웹 뷰어를 자동 빌드·배포합니다.
- **한·영(`한국어 ↔ EN`) 원클릭 대조 전환**, `⌘K` 검색, EBNF 문법 블록 및 원문 앵커 100% 보존, 라이트·다크 테마를 지원합니다.
- `ko/GLOSSARY.md` 표준 용어 통일과 함께 `verify_spec.py` 및 `go test -race`로 모든 HTML 내부 링크·앵커·EBNF 무결성을 자동 검증합니다.

---

## 채널별 포스팅 파일

- [instagram.md](./instagram.md) — 인스타그램 피드 캐러셀 캡션 + 스토리 문구
- [threads.md](./threads.md) — Threads 5부작 타래 초안
- [x.md](./x.md) — X(구 트위터) 단문 + 타래 초안 (추천 첨부 4장 포함)
- [facebook_linkedin.md](./facebook_linkedin.md) — Facebook 페이지 & LinkedIn 상세 본문

---

## 카드뉴스 이미지 세트 (4:5 세로형 · 1080×1350, 인스타 3:4 그리드 안전 여백 적용, 7장)

> **아트 디렉션**: *Architectural Blueprint / Drafting (Matte Prussian Blue)* (매트 프러시안 블루 청사진 지면 `#1B365D` + 미세 모눈선 + 매트 오프화이트 `#F5F3EC`·초크 골드 `#E6C77A`·스카이 블루 `#76D1E8` 제도 잉크 + 제도 펜화 스타일 공식 Go Gopher) — Nano Banana 3(`image-generator`)로 제작하고 전수 한글·기술 식별자 검수를 마쳤습니다.

| 순서 | 파일 | 슬라이드 주제 | 미리보기 |
| :---: | :--- | :--- | :--- |
| 01 | `images/01_cover.png` | 커버 — Go 언어 명세 한국어판 Go 1.27 전면 리뉴얼 | ![01_cover](./images/01_cover.png) |
| 02 | `images/02_scale.png` | 완역 규모 — Go 1.27 공식 명세 19개 장 · 127개 섹션 100% 동기화 | ![02_scale](./images/02_scale.png) |
| 03 | `images/03_evolution_1.png` | 언어 진화 ① — Go 1.13–1.20 리터럴부터 제네릭 도입까지 | ![03_evolution_1](./images/03_evolution_1.png) |
| 04 | `images/04_evolution_2.png` | 언어 진화 ② — Go 1.21–1.27 제네릭 메서드 · 이터레이터 range까지 | ![04_evolution_2](./images/04_evolution_2.png) |
| 05 | `images/05_web_viewer.png` | 웹 뷰어 — 외부 의존성 0개 순수 Go · 한/영 대조 · ⌘K 검색 | ![05_web_viewer](./images/05_web_viewer.png) |
| 06 | `images/06_glossary_qa.png` | 품질 관리 — ko/GLOSSARY.md 용어 통일 & 자동 무결성 검증 | ![06_glossary_qa](./images/06_glossary_qa.png) |
| 07 | `images/07_outro.png` | 아웃트로 — 웹 뷰어 바로가기 & 교정 기여 안내 | ![07_outro](./images/07_outro.png) |
