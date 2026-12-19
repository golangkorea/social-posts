# 2026-12-19 · Golang News 2026년 11월호: Go 17주년, json/v2 GA, 제네릭 컬렉션 승인까지

## 메타데이터

- **정리일**: 2026-12-19
- **원문 제목**: Golang News 2026-11
- **원문 작성**: GDG Golang Korea (Golang Weekly #623–#626 & The Go Blog)
- **원문 URL**: https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md
- **웹 아카이브**: https://golangkorea.github.io/social-posts/news/2026-11/
- **배포 대상 채널**: Instagram (`@golang.korea`), Threads (`@golang.korea`), X (`@GolangKorea`), Facebook (`facebook.com/gdggo`), LinkedIn (`company/gdg-golang-korea`, `groups/14515625`)

---

## 핵심 요약

### 1. Go 새소식: 17주년, `encoding/json/v2`, 제네릭 컬렉션, Go 1.28 동결
- **Go 오픈소스 17주년**: 2009년 11월 10일 공개 이후 17주년을 맞아 Go 1.26·1.27 성과(제네릭 메서드, `new(expr)`, `encoding/json/v2`)를 되짚고, 2027년 SIMD 정식 졸업·메모리 절감·proposal 프로세스 개편 방향을 공유했습니다.
- **`encoding/json/v2` & `jsontext` 공식 가이드**: Go 1.27 정식(GA) 기능으로 유효하지 않은 UTF-8·중복 키 거부 등 안전한 기본값과 최대 10배 빨라진 언마샬링 성능, v1↔v2 점진 마이그레이션 가이드를 안내합니다.
- **제네릭 컬렉션(`Set`, `Map`) 제안 승인**: 해시 기반 `Set`·`Map`과 정렬 컬렉션이 `golang.org/x/exp/collection`에서 우선 실험 제공되며, 향후 Go 1.29 표준 라이브러리 편입을 목표로 합니다.
- **Go 1.28 개발 동결(11월 24일)**: AMD64·ARM64 NEON·WebAssembly를 아우르는 `simd`/`simd/archsimd` API가 실험 플래그 없이 기본 활성화되었고 `go/analysis` 표준 이동과 `GOCACHE` 자동 정리가 포함되었습니다.

### 2. 새로운 프로젝트 & 릴리스
- **`go-yaml` v4.0.0**: `gopkg.in/yaml.v3`의 공식 후속작으로 옵션 기반 `Load`/`Dump`, 플러그인 시스템, 디버깅 CLI가 추가되었습니다.
- **Yaegi v2**: `go/types`와 SSA 기반으로 전면 재작성되어 Go 표준 테스트 스위트 1,066개 중 1,044개를 통과(기존 641개)했습니다.
- **Ekuma**: Ebitengine 제작자 Hajime Hoshi의 순수 Go ES2026 자바스크립트 엔진으로 `test262` 99.99% 통과율과 `goja` 대비 약 8배 성능을 보입니다.
- **GoLand 2026.3 & `tabc`**: JetBrains Air 워크트리 에이전트 통합 및 VS Code/Cursor 무료 코드 인텔리전스 프리뷰가 공개되었으며, `tabc`는 헤드리스 Chromium Wasm 리눅스 위에서 별도 VM 없이 컨테이너를 구동하는 실험을 선보였습니다.

### 3. 튜토리얼 & 실무 기술 회고
- **심층 가이드 3선**: Alex Edwards의 2026년판 Go 툴링 총정리, 컴파일러·링커 소스 코드로 추적하는 `//go:embed`와 `import _ "embed"`의 동작 원리, 100만 개 고유 문자열을 16KB로 집계하는 확률적 자료구조 5종(Bloom Filter·HyperLogLog 등)이 소개되었습니다.
- **실전 경험과 컴파일러 딥다이브 4선**: Resend의 Node.js→Go 이메일 API 마이그레이션, Fyne·Cogent Core·Wails·`templ`+`htmx`·Qt 5종 GUI 비교, Go 컴파일러 PGO(핫 콜 인라이닝·루프 정렬) 내부 원리, Go 1.28에 도입되는 `return {}, err` 타입 생략 복합 리터럴까지 총 16편이 정리되었습니다.

---

## 채널별 포스팅 파일

- [instagram.md](./instagram.md) — 인스타그램 피드 캐러셀 캡션 + 스토리 문구
- [threads.md](./threads.md) — Threads 6부작 타래 초안 (요약 카드 + 원문/코드 하이라이트 페어링)
- [x.md](./x.md) — X(구 트위터) 단문 + 5연속 타래 초안 (`images/` 7장 + `highlights/` 6장 페어링)
- [facebook_linkedin.md](./facebook_linkedin.md) — Facebook 페이지 & LinkedIn 상세 본문

---

## 카드뉴스 이미지 세트 (4:5 세로형 · 1080×1350, 인스타 3:4 그리드 안전 여백 적용, 7장)

> **아트 디렉션**: *Risograph / Indie Zine (Cobalt & Mustard)* (매트 오프화이트 지면 `#F6F2E9` + 딥 차콜·코발트 블루 `#1D4E89`·머스타드 앰버 `#D4881A` 리소그래프 잉크 + `1px` 구분선 + 판화 질감 공식 Go Gopher) — Nano Banana 3(`image-generator`)로 제작하고 전수 한글·기술 식별자 검수를 마쳤습니다.

| 순서 | 파일 | 슬라이드 주제 | 미리보기 |
| :---: | :--- | :--- | :--- |
| 01 | `images/01_cover.png` | 커버 — 2026년 11월 Go 핵심 소식 총정리 | ![01_cover](./images/01_cover.png) |
| 02 | `images/02_go_official.png` | Go 새소식 — Go 17주년 · `json/v2` · 제네릭 `Set`/`Map` · Go 1.28 동결 | ![02_go_official](./images/02_go_official.png) |
| 03 | `images/03_new_projects_1.png` | 신규 프로젝트 ① — `go-yaml` v4 · Yaegi v2 · Ekuma | ![03_new_projects_1](./images/03_new_projects_1.png) |
| 04 | `images/04_new_projects_2.png` | 신규 프로젝트 ② — GoLand 2026.3 · `tabc` 브라우저 OCI 런타임 | ![04_new_projects_2](./images/04_new_projects_2.png) |
| 05 | `images/05_tutorials.png` | 튜토리얼 — 2026 Go 툴링 · `//go:embed` 내부 · 확률적 자료구조 | ![05_tutorials](./images/05_tutorials.png) |
| 06 | `images/06_deep_dives.png` | 기술글 & 회고 — Resend 전환 · GUI 5종 · PGO · `return {}, err` | ![06_deep_dives](./images/06_deep_dives.png) |
| 07 | `images/07_outro.png` | 아카이브 안내 — 11월호 전체 보기 & 커뮤니티 질문 | ![07_outro](./images/07_outro.png) |

---

## 원문 & 코드 하이라이트 (`highlights/`, Threads · X 타래 병행 첨부용)

| 순서 | 파일 | 종류 | 내용 | 미리보기 |
| :---: | :--- | :--- | :--- | :--- |
| 01 | `highlights/01_excerpt_17years_dark.png` | 원문 형광펜 클립 (다크) | `go.dev/blog/17years` — Go 1.26·1.27 성과, Go 1.28 SIMD & 2027 로드맵 발췌 | ![01_excerpt_17years_dark](./highlights/01_excerpt_17years_dark.png) |
| 02 | `highlights/02_excerpt_jsonv2_dark.png` | 원문 형광펜 클립 (다크) | `go.dev/blog/jsonv2` — 안전한 기본값, 언마샬링 최대 10배 성능, v1↔v2 호환 | ![02_excerpt_jsonv2_dark](./highlights/02_excerpt_jsonv2_dark.png) |
| 03 | `highlights/03_code_jsonv2_migration_card.png` | 코드 하이라이트 카드 (`4:5`) | `encoding/json/v2` 옵션 기반 점진 전환 & `MarshalJSONTo` 스트리밍 인터페이스 | ![03_code_jsonv2_migration_card](./highlights/03_code_jsonv2_migration_card.png) |
| 04 | `highlights/04_excerpt_oss_releases_dark.png` | 원문 형광펜 클립 (다크) | `go-yaml v4`, Yaegi v2(1,044/1,066), Ekuma(99.99%, 8배), GoLand 2026.3, `tabc` | ![04_excerpt_oss_releases_dark](./highlights/04_excerpt_oss_releases_dark.png) |
| 05 | `highlights/05_code_go128_literals_card.png` | 코드 하이라이트 카드 (`4:5`) | Go 1.26 `new(expr)` & Go 1.28 `return {}, err` Before/After 코드 비교 | ![05_code_go128_literals_card](./highlights/05_code_go128_literals_card.png) |
| 06 | `highlights/06_excerpt_deepdives_dark.png` | 원문 형광펜 클립 (다크) | 16KB 확률적 자료구조, `//go:embed`, Resend 전환, GUI 5종 & PGO 내부 | ![06_excerpt_deepdives_dark](./highlights/06_excerpt_deepdives_dark.png) |
