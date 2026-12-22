# Threads 타래 원고 (`@golang.korea`)

- **발행 방식**: 8개 연속 스레드(타래), 각 글에 요약 카드(`images/`) + 원문/코드 하이라이트(`highlights/`) 페어링 첨부
- **원문 링크**: 마지막 타래 뒤에 링크별로 1개씩 단독 분리 배치 (7/8 웹 아카이브, 8/8 GitHub 원문 — 이미지 없이 링크 미리보기 카드 노출)

---

## [1/8] 훅 + Go 새소식 (`images/01_cover.png`, `images/02_go_official.png`, `highlights/01_excerpt_pqc_go128_dark.png`)

Golang News 2026년 12월 리부트호 핵심 소식을 요약 카드와 원문·코드 하이라이트로 함께 정리했습니다.

이번 달 Go 공식 진영에서는 보안과 차기 버전 소식이 굵직합니다.
- Go 1.27.5 & 1.26.12: 양자 내성 암호(PQC) 전환에 맞춰 Checksum DB ML-DSA-44 이중 서명과 TLS 하이브리드 X25519MLKEM768 적용
- Go 1.28 RC1 준비: return {}, err 타입 생략 리터럴, simd 정식 지원, go/analysis 표준 편입, GOCACHE 자동 정리 예고
- LLM 시대 기여 원칙: CL 제출량 2배 이상 증가·머지율 30% 상황에서 '왜' 중심 6대 기여 원칙 공식화

---

## [2/8] 웹·AI 신규 프로젝트 (`images/03_new_projects_web.png`, `highlights/02_excerpt_web_ai_dark.png`)

웹과 터미널 AI 에이전트 생태계에서도 흥미로운 Go 릴리스가 이어졌습니다.

- Laravel Go (베타): PHP 대표 프레임워크 Laravel이 net/http와 고루틴 기반 Go 버전을 베타로 공개하고 기본 에이전트 스킬을 포함했습니다.
- Next.js route.go 실험 지원: 표준 net/http 스타일의 Go 코드로 Next.js 라우트 핸들러를 작성할 수 있습니다.
- Crush 1.0: Bubble Tea로 유명한 Charm의 터미널 기반 Go 코딩 에이전트가 정식 1.0을 출시했습니다.

---

## [3/8] 인프라·커널·임베디드 (`images/04_new_projects_infra.png`, `highlights/04_excerpt_infra_kernel_dark.png`)

인프라와 저수준 영역의 소식도 만만치 않습니다.

- PG Proxy (Datadog): 자사 Postgres 플릿에서 매달 수조 건의 쿼리를 처리하던 Go 기반 프록시·커넥션 풀러를 오픈소스로 공개했습니다.
- go-linux: 데몬이나 cgo 없이 일반 Go 프로그램 안에서 수 밀리초 만에 리눅스 바이너리와 OCI 이미지를 띄우는 실험 프로젝트가 화제입니다.
- TinyGo 0.45: 더 빨라진 컴파일러와 대폭 넓어진 reflect 지원으로 기존 Go 라이브러리 호환성이 크게 올라갔습니다.

---

## [4/8] 튜토리얼 & 표준 라이브러리 패턴 (`images/05_tutorials.png`, `highlights/03_code_embed_ast_usage_card.png`)

실무에 바로 참고할 튜토리얼과 깔끔한 Go 패턴도 알찹니다.

- cilium/ebpf 기반 Docker 실시간 모니터링 에이전트 구축기
- Fyne 제작자가 설명하는 GUI 렌더링 파이프라인과 컴포지터 구조
- //go:embed + go/ast로 패키지 주석과 CLI flag.Usage를 컴파일 타임에 동기화하는 패턴 (하이라이트 코드 참고)

---

## [5/8] 장애 포스트모템 & 심층 회고 (`images/06_deep_dives.png`, `highlights/05_code_cgo_pointer_trap_card.png`, `highlights/06_excerpt_postmortems_dark.png`)

실전 장애 분석과 저수준 함정도 놓치기 아깝습니다.

- Honeycomb의 RWMutex·GOMEMLIMIT 장애 포스트모템 (두 이슈 모두 Go 1.28에 수정 반영)
- cgo 포인터 검사의 구문 수준 함정: 임시 변수에 먼저 담지 말고 인자 식에 직접 전달해야 안전한 이유 (코드 비교 첨부)
- 4만 줄 AI 백엔드 뮤테이션 테스팅 실험 & Ebitengine의 데스크톱 전 플랫폼 순수 Go 전환 회고

---

## [6/8] 마무리 & 질문 (`images/07_outro.png`)

이번 12월호에 실린 18편의 전체 요약과 원문 링크는 아래 이어지는 스레드에서 바로 보실 수 있습니다.

12월 Go 소식 중 가장 관심 있게 보신 프로젝트나 기능은 무엇인가요?

---

## [7/8] 웹 아카이브 링크 (이미지 없음 · 링크 단독)

웹 아카이브에서 요약 카드와 코드 하이라이트를 한눈에 보실 수 있습니다.
https://golangkorea.github.io/social-posts/news/2026-12/

---

## [8/8] GitHub 원문 링크 (이미지 없음 · 링크 단독)

GitHub에서 Golang News 2026년 12월호 전체 원문과 링크를 확인하실 수 있습니다.
https://github.com/golangkorea/golang-news/blob/master/issues/2026-12.md
