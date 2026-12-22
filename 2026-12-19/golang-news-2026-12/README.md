# 2026-12-19 · Golang News 2026년 12월호: Go 1.28 RC1부터 Laravel Go·PG Proxy까지

## 메타데이터

- **정리일**: 2026-12-19
- **원문 제목**: Golang News 2026-12 (리부트호 · Season 2)
- **원문 작성**: GDG Golang Korea (2026-12-18)
- **원문 URL**: https://github.com/golangkorea/golang-news/blob/master/issues/2026-12.md
- **웹 아카이브**: https://golangkorea.github.io/social-posts/news/2026-12/
- **배포 대상 채널**: Instagram (`@golang.korea`), Threads (`@golang.korea`), X (`@GolangKorea`), Facebook (`facebook.com/gdggo`), LinkedIn (`company/gdg-golang-korea`, `groups/14515625`)

---

## 핵심 요약

### 1. Go 새소식: 보안 패치와 Go 1.28 RC1 미리보기
- **Go 1.27.5 & Go 1.26.12**: 미국 NSA의 PQC 전환 권고에 맞춰 Go Checksum DB가 Ed25519와 함께 ML-DSA-44 이중 서명을 검증하고, `crypto/tls`가 하이브리드 `X25519MLKEM768` 및 P-384/P-521을 우선 사용하도록 업데이트되었습니다.
- **Go 1.28 RC1 준비**: 2027년 2월 정식 출시를 앞두고 타입 생략 복합 리터럴(`return {}, err`), `simd` 정식 지원, `go/analysis` 표준 라이브러리 편입, HTTP/1·HTTP/2 통합 커넥션 풀, `GOCACHE` 자동 정리 등이 초안에 포함되었습니다.
- **LLM 시대의 Go 기여 원칙**: 최근 3개월간 CL 제출량은 2배 이상 늘었지만 머지율은 30%로 낮아졌으며, Go 팀은 셀프 리뷰와 AI 공동 저자 표기 금지를 포함한 6대 기여 원칙을 발표했습니다.

### 2. 새로운 프로젝트 & 릴리스 (웹 · AI · 인프라 · 임베디드)
- **Laravel Go (베타)**: `net/http`와 고루틴 기반 풀스택 웹 프레임워크로, 코딩 에이전트를 위한 기본 스킬까지 함께 공개되었습니다.
- **Next.js `route.go` 실험 지원**: 별도 복잡한 래퍼 없이 Go `net/http` 스타일로 Next.js 네이티브 라우트 핸들러를 작성할 수 있습니다.
- **Crush 1.0**: Charm이 개발해 온 Go 기반 터미널 코딩 에이전트가 공식 문서와 함께 1.0 정식 버전에 도달했습니다.
- **PG Proxy (Datadog)**: 매달 수조 건의 쿼리를 처리해 온 Go 기반 Postgres 프록시·커넥션 풀러가 오픈소스로 공개되었습니다.
- **go-linux & TinyGo 0.45**: 데몬·cgo 없이 Go 프로세스 안에서 리눅스 바이너리와 OCI 이미지를 띄우는 실험 프로젝트 `go-linux`와, 컴파일 속도 및 `reflect` 지원을 확대한 `TinyGo 0.45`가 주목받았습니다.

### 3. 튜토리얼 & 실무 기술 회고
- **실전 튜토리얼 3선**: `cilium/ebpf`로 Docker 모니터링 에이전트 만들기, Fyne 제작자가 해설한 GUI 렌더링 파이프라인 내부 동작, `//go:embed` + `go/ast`로 패키지 주석과 CLI `flag.Usage`를 동기화하는 패턴이 소개되었습니다.
- **장애 분석과 회고 4선**: Honeycomb의 `RWMutex`·`GOMEMLIMIT` 병목 포스트모템(Go 1.28에 수정 반영), `cgo` 포인터 검사 구문 재작성 함정, 4만 줄 AI 백엔드 대상 뮤테이션 테스팅 실험, Ebitengine의 데스크톱 전 플랫폼 순수 Go 전환 회고까지 총 18편의 소식이 담겼습니다.

---

## 채널별 포스팅 파일

- [instagram.md](./instagram.md) — 인스타그램 피드 캐러셀 캡션 + 스토리 문구
- [threads.md](./threads.md) — Threads 8부작 타래 초안 (요약 카드 + 원문/코드 하이라이트 페어링 + 링크 단독 분리)
- [x.md](./x.md) — X(구 트위터) 단문 + 7연속 타래 초안 (`images/` 7장 + `highlights/` 6장 페어링 + 링크 단독 분리)
- [facebook_linkedin.md](./facebook_linkedin.md) — Facebook 페이지 & LinkedIn 상세 본문

---

## 카드뉴스 이미지 세트 (4:5 세로형 · 1080×1350, 인스타 3:4 그리드 안전 여백 적용, 7장)

> **아트 디렉션**: *Swiss Typographic Minimal* (따뜻한 오프화이트 지면 `#FAF9F6` + 딥 차콜·Go 틸 `#007D9C`·버밀리온 `#D94F30` 인쇄 잉크 + 좌측 정렬 타이포 그리드 + 미니멀 라인 스타일 공식 Go Gopher) — Nano Banana 3(`image-generator`)로 제작하고 전수 한글·기술 식별자 검수를 마쳤습니다.

| 순서 | 파일 | 슬라이드 주제 | 미리보기 |
| :---: | :--- | :--- | :--- |
| 01 | `images/01_cover.png` | 커버 — 2026년 12월 Go 핵심 소식 총정리 | ![01_cover](./images/01_cover.png) |
| 02 | `images/02_go_official.png` | Go 새소식 — PQC 보안 패치 · Go 1.28 RC1 · LLM 기여 원칙 | ![02_go_official](./images/02_go_official.png) |
| 03 | `images/03_new_projects_web.png` | 신규 프로젝트 ① — Laravel Go · Next.js route.go · Crush 1.0 | ![03_new_projects_web](./images/03_new_projects_web.png) |
| 04 | `images/04_new_projects_infra.png` | 신규 프로젝트 ② — PG Proxy · go-linux · TinyGo 0.45 | ![04_new_projects_infra](./images/04_new_projects_infra.png) |
| 05 | `images/05_tutorials.png` | 튜토리얼 — eBPF Docker 모니터 · GUI 내부 동작 · AST flag.Usage | ![05_tutorials](./images/05_tutorials.png) |
| 06 | `images/06_deep_dives.png` | 기술글 & 포스트모템 — Honeycomb 장애 · cgo · 뮤테이션 테스트 · Ebitengine | ![06_deep_dives](./images/06_deep_dives.png) |
| 07 | `images/07_outro.png` | 아카이브 안내 — 전체 원문 링크 & 커뮤니티 질문 | ![07_outro](./images/07_outro.png) |

---

## 원문 & 코드 하이라이트 (`highlights/`, Threads · X 타래 병행 첨부용)

| 순서 | 파일 | 종류 | 내용 | 미리보기 |
| :---: | :--- | :--- | :--- | :--- |
| 01 | `highlights/01_excerpt_pqc_go128_dark.png` | 원문 형광펜 클립 (다크) | Go 1.27.5·1.26.12 PQC 패치, Go 1.28 RC1 초안, LLM 시대 6대 기여 원칙 | ![01_excerpt_pqc_go128_dark](./highlights/01_excerpt_pqc_go128_dark.png) |
| 02 | `highlights/02_excerpt_web_ai_dark.png` | 원문 형광펜 클립 (다크) | Laravel Go 베타, Next.js `route.go` 실험 지원, Charm Crush 1.0 | ![02_excerpt_web_ai_dark](./highlights/02_excerpt_web_ai_dark.png) |
| 03 | `highlights/03_code_embed_ast_usage_card.png` | 코드 하이라이트 카드 (`4:5`) | `//go:embed` + `go/ast`로 패키지 주석과 CLI `flag.Usage` 동기화 | ![03_code_embed_ast_usage_card](./highlights/03_code_embed_ast_usage_card.png) |
| 04 | `highlights/04_excerpt_infra_kernel_dark.png` | 원문 형광펜 클립 (다크) | Datadog PG Proxy, `go-linux`, TinyGo 0.45 `reflect` 확대 | ![04_excerpt_infra_kernel_dark](./highlights/04_excerpt_infra_kernel_dark.png) |
| 05 | `highlights/05_code_cgo_pointer_trap_card.png` | 코드 하이라이트 카드 (`4:5`) | `cgo` 포인터 검사 구문 수준 함정 Before/After 코드 비교 | ![05_code_cgo_pointer_trap_card](./highlights/05_code_cgo_pointer_trap_card.png) |
| 06 | `highlights/06_excerpt_postmortems_dark.png` | 원문 형광펜 클립 (다크) | Honeycomb `RWMutex`/`GOMEMLIMIT`, AI 뮤테이션 테스트, eBPF/Fyne, Ebitengine | ![06_excerpt_postmortems_dark](./highlights/06_excerpt_postmortems_dark.png) |
