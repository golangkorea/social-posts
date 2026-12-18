# Instagram 포스팅 원고 (`@golang.korea`)

- **첨부 이미지 (캐러셀 7장, `4:5` · `1080×1350`)**: `images/01_cover.png` ~ `images/07_outro.png`
- **업로드 팁**: 인스타 업로드 화면 좌측 하단 비율 확장 버튼(`<>`)을 눌러 `1:1` 대신 `4:5` 원본 비율로 선택해 올려주세요 (좌우 `34px` 안전 여백이 있어 `3:4` 프로필 그리드에서도 글자가 잘리지 않습니다).
- **원문 링크**: https://github.com/golangkorea/golang-news/blob/master/issues/2026-12.md (웹 아카이브: https://golangkorea.github.io/social-posts/news/2026-12/, 프로필 링크 `golangkorea.github.io/social` 안내)

---

## 복붙용 피드 본문

2026년 12월 Go 생태계에서 놓치기 아까운 핵심 소식을 7장 카드뉴스로 모았습니다.
GDG Golang Korea의 월간 큐레이션 「Golang News 2026년 12월 리부트호」에 담긴 주요 업데이트입니다.

1. Go 공식 업데이트
- Go 1.27.5 & 1.26.12: 양자 내성 암호(PQC) 전환에 맞춰 Checksum DB가 ML-DSA-44 이중 서명을 검증하고 TLS 기본 키 교환이 X25519MLKEM768 우선으로 조정되었습니다.
- Go 1.28 RC1 준비: 타입 생략 복합 리터럴(return {}, err), simd 정식 지원, go/analysis 표준 라이브러리 편입, GOCACHE 자동 정리가 눈에 띕니다.
- LLM 시대 기여 원칙: 최근 CL 제출은 2배 늘고 머지율은 30%로 떨어지며 '왜' 중심의 6대 기여 기준이 정리되었습니다.

2. 새로운 프로젝트와 릴리스
- Laravel Go 베타: net/http 기반 풀스택 웹 프레임워크와 에이전트 스킬 공개
- Next.js route.go 실험 지원: 표준 net/http 스타일 네이티브 라우트 핸들러
- Crush 1.0: Charm의 터미널 기반 Go 코딩 에이전트 정식 출시
- PG Proxy: Datadog이 매달 수조 건 쿼리를 처리하던 Postgres 프록시 오픈소스화
- go-linux & TinyGo 0.45: cgo 없이 Go 프로세스 내 리눅스 부팅 실험, TinyGo reflect 지원 확대

3. 튜토리얼 & 실전 포스트모템
- cilium/ebpf 기반 Docker 실시간 모니터링 에이전트 구축
- Fyne 제작자가 풀어낸 GUI 렌더링 파이프라인 내부 구조
- go:embed와 go/ast로 패키지 주석과 flag.Usage 자동 동기화
- Honeycomb의 RWMutex·GOMEMLIMIT 장애 포스트모템(Go 1.28 수정 반영), cgo 포인터 검사 함정, 4만 줄 AI 백엔드 뮤테이션 테스팅, Ebitengine 순수 Go 데스크톱 전환 회고

18편의 원문 링크와 상세 요약은 프로필 링크의 Golang News 웹 아카이브(golangkorea.github.io/social-posts/news/2026-12)와 GitHub 저장소에서 바로 확인하실 수 있습니다.

이번 12월 소식 중 가장 관심 있게 본 프로젝트나 Go 1.28 기능은 무엇인가요? 댓글로 의견을 나눠주세요.

#Golang #Go언어 #GolangNews #GDGGolangKorea #Go128 #백엔드개발자 #오픈소스 #개발자커뮤니티

---

## Instagram 스토리 티저 문구 (링크 스티커용)

- 상단 문구: `Golang News 2026년 12월 리부트호`
- 하단 문구: `Go 1.28 RC1부터 Laravel Go·PG Proxy까지 핵심 7장 요약`
- 링크 스티커 URL: `https://golangkorea.github.io/social-posts/news/2026-12/`
