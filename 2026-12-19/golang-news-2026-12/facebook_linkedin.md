# Facebook & LinkedIn 포스팅 원고

- **대상 채널**:
  - Facebook 페이지: `facebook.com/gdggo`
  - LinkedIn 공식 페이지: `linkedin.com/company/gdg-golang-korea/`
  - LinkedIn 커뮤니티 그룹: `linkedin.com/groups/14515625/`
- **첨부 이미지**: `images/01_cover.png` ~ `images/07_outro.png` (전체 7장)

---

## 복붙용 본문

Golang News 2026년 12월호(리부트호) 핵심 소식 정리

GDG Golang Korea가 운영하는 월간 한국어 Go 큐레이션 「Golang News」 2026년 12월호에 담긴 주요 소식 18편을 7장 카드뉴스로 요약했습니다. Golang Weekly #627-#628과 The Go Blog의 12월 핵심 업데이트를 한눈에 살펴보실 수 있습니다.

1. Go 공식 새소식
- Go 1.27.5 & Go 1.26.12 보안 패치: 미국 NSA의 PQC 전환 권고에 맞춰 Go Checksum Database가 Ed25519와 ML-DSA-44 이중 서명을 검증하기 시작했고, crypto/tls는 하이브리드 X25519MLKEM768 및 P-384/P-521을 우선 사용하도록 조정되었습니다.
- Go 1.28 RC1 미리보기: 2027년 2월 출시를 앞두고 타입 생략 복합 리터럴(return {}, err), simd 정식 지원, go/analysis 표준 라이브러리 편입, HTTP/1·HTTP/2 통합 커넥션 풀, GOCACHE 자동 정리 등이 초안에 포함되었습니다.
- LLM 시대의 Go 기여 원칙: 최근 3개월간 CL 제출량은 2배 이상 늘었지만 머지율은 30%로 낮아졌으며, Go 팀은 셀프 리뷰와 AI 공동 저자 표기 금지를 포함한 6대 기여 원칙을 공식화했습니다.

2. 새로운 프로젝트 & 릴리스
- Laravel Go (베타): net/http와 고루틴 기반으로 라우팅·모델·큐·워크플로우·Inertia 통합을 재구성하고 기본 에이전트 스킬까지 제공합니다.
- Next.js route.go 실험 지원: 표준 net/http 스타일 핸들러 코드로 Next.js 네이티브 Go 라우트를 작성할 수 있습니다.
- Crush 1.0: Charm의 Go 기반 터미널 코딩 에이전트가 공식 문서와 함께 1.0 정식 출시되었습니다.
- PG Proxy (Datadog): 매달 수조 건의 쿼리를 처리해 온 Go 기반 Postgres 프록시·커넥션 풀러가 오픈소스로 공개되었습니다.
- go-linux & TinyGo 0.45: 데몬·cgo 없이 Go 프로세스 내부에서 리눅스 바이너리를 부팅하는 실험 프로젝트 go-linux, 그리고 컴파일 속도와 reflect 지원을 대폭 넓힌 TinyGo 0.45도 주목할 만합니다.

3. 튜토리얼 & 실전 기술 회고
- cilium/ebpf로 Docker 실시간 모니터링 에이전트 구축하기
- Fyne 제작자가 해설하는 GUI 렌더링 파이프라인·컴포지터 내부 동작
- //go:embed와 go/ast로 패키지 주석과 CLI flag.Usage를 컴파일 타임에 동기화하는 패턴
- Honeycomb의 RWMutex·GOMEMLIMIT 장애 포스트모템(Go 1.28 수정 반영), cgo 포인터 검사의 구문 수준 재작성 함정, AI 에이전트가 작성한 4만 줄 Go 백엔드 뮤테이션 테스팅 실험, Ebitengine의 데스크톱 전 플랫폼 순수 Go 전환 회고

이번 12월호에서 가장 흥미롭게 보신 업데이트나 프로젝트는 무엇인가요? 댓글로 여러분의 생각을 들려주세요.

웹 아카이브에서 전체 보기: https://golangkorea.github.io/social-posts/news/2026-12/
GitHub 마크다운 원문: https://github.com/golangkorea/golang-news/blob/master/issues/2026-12.md

#Golang #Go언어 #GolangNews #GDGGolangKorea #Go128 #백엔드개발자 #시스템프로그래밍 #개발자커뮤니티
