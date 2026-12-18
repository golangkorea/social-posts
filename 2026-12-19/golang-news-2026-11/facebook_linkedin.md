# Facebook & LinkedIn 포스팅 원고

- **대상 채널**:
  - Facebook 페이지: `facebook.com/gdggo`
  - LinkedIn 공식 페이지: `linkedin.com/company/gdg-golang-korea/`
  - LinkedIn 커뮤니티 그룹: `linkedin.com/groups/14515625/`
- **첨부 이미지**: `images/01_cover.png` ~ `images/07_outro.png` (전체 7장)

---

## 복붙용 본문

Golang News 2026년 11월호 핵심 소식 정리

Golang Weekly #623-#626과 The Go Blog에서 다룬 2026년 11월의 주요 Go 기술 소식 16편을 7장 카드뉴스로 정리했습니다.

1. Go 공식 새소식
- Go 오픈소스 공개 17주년: Go 1.26·1.27의 제네릭 메서드, new(expr), encoding/json/v2 성과를 되짚고, 2027년에는 Go 1.28 SIMD 정식 졸업과 메모리 절감, proposal 프로세스 개편을 추진하겠다고 밝혔습니다.
- encoding/json/v2 & jsontext 공식 가이드: 유효하지 않은 UTF-8과 중복 키를 거부하는 안전한 기본값, 최대 10배 빨라진 언마샬링 성능, v1과 v2를 병행하며 전환하는 마이그레이션 방법을 안내합니다.
- 제네릭 컬렉션 승인 & Go 1.28 개발 동결: 해시 기반 Set·Map 및 정렬 컬렉션이 x/exp/collection에서 실험 제공(향후 Go 1.29 표준 편입 목표)되며, 11월 24일 Go 1.28 개발 동결과 함께 AMD64·ARM64 NEON·Wasm SIMD API가 기본 활성화되었습니다.

2. 새로운 프로젝트 & 릴리스
- go-yaml v4.0.0: gopkg.in/yaml.v3의 공식 후속작으로 Load/Dump 옵션, 플러그인 시스템, 디버깅 CLI가 추가되었습니다.
- Yaegi v2: go/types와 SSA 기반으로 전면 재작성되어 Go 표준 테스트 1,066개 중 1,044개를 통과(기존 641개)했습니다.
- Ekuma: Ebitengine 제작자 Hajime Hoshi의 순수 Go ES2026 자바스크립트 엔진으로 test262 99.99% 통과와 goja 대비 약 8배 성능을 보여줍니다.
- GoLand 2026.3 & tabc: JetBrains Air 에이전트 통합과 VS Code/Cursor 무료 코드 인텔리전스 프리뷰, 그리고 헤드리스 Chromium Wasm 리눅스에서 컨테이너를 구동하는 Go OCI 런타임 tabc가 공개되었습니다.

3. 튜토리얼 & 실무 기술 회고
- Alex Edwards의 2026년판 Go 툴링 총정리, 컴파일러·링커 소스 코드로 추적하는 //go:embed 동작 원리, 100만 개 문자열을 16KB 메모리로 집계하는 확률적 자료구조(Bloom Filter·HyperLogLog 등)
- Resend의 이메일 API Node.js→Go 마이그레이션 경험기, Fyne·Cogent Core·Wails·templ+htmx·Qt GUI 5종 비교, Go 컴파일러 PGO 내부 최적화, Go 1.28 타입 생략 복합 리터럴(return {}, err) 분석

11월 소식 중 가장 인상 깊었거나 팀 프로젝트에 바로 적용해 보고 싶은 기술은 무엇인가요? 댓글로 의견을 나눠주세요.

웹 아카이브에서 전체 보기: https://golangkorea.github.io/social-posts/news/2026-11/
GitHub 마크다운 원문: https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md

#Golang #Go언어 #GolangNews #GDGGolangKorea #Go128 #백엔드개발자 #시스템프로그래밍 #개발자커뮤니티
