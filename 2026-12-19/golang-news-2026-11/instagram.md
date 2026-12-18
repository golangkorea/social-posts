# Instagram 포스팅 원고 (`@golang.korea`)

- **첨부 이미지 (캐러셀 7장, `4:5` · `1080×1350`)**: `images/01_cover.png` ~ `images/07_outro.png`
- **업로드 팁**: 인스타 업로드 화면 좌측 하단 비율 확장 버튼(`<>`)을 눌러 `1:1` 대신 `4:5` 원본 비율로 선택해 올려주세요 (좌우 `34px` 안전 여백이 있어 `3:4` 프로필 그리드에서도 글자가 잘리지 않습니다).
- **원문 링크**: https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md (웹 아카이브: https://golangkorea.github.io/social-posts/news/2026-11/, 프로필 링크 `golangkorea.github.io/social` 안내)

---

## 복붙용 피드 본문

Golang News 2026년 11월호에 모인 Go 생태계 핵심 소식 16편을 7장 카드뉴스로 정리했습니다.

Go 오픈소스 17주년부터 Go 1.28 개발 동결, 그리고 눈에 띄는 신규 오픈소스 릴리스까지 한눈에 훑어보실 수 있습니다.

1. Go 공식 소식과 표준 변화
- Go 오픈소스 17주년: Go 1.26·1.27 성과를 되짚고, 2027년 SIMD 정식 졸업과 메모리 절감·proposal 개편 계획을 공유했습니다.
- encoding/json/v2 & jsontext 가이드: 잘못된 UTF-8·중복 키 거부 기본값과 최대 10배 빨라진 언마샬링 성능, v1↔v2 병행 마이그레이션 전략을 안내합니다.
- 제네릭 컬렉션 승인 & Go 1.28 동결: Set·Map 통합 제안이 승인되어 x/exp/collection에 공개됐고, 11월 24일 Go 1.28 동결과 함께 AMD64·ARM64·Wasm SIMD가 기본 활성화되었습니다.

2. 주요 프로젝트 & 릴리스
- go-yaml v4.0.0: yaml.v3의 공식 후속작으로 Load/Dump 옵션·플러그인·디버깅 CLI 도입
- Yaegi v2: go/types·SSA 기반 전면 재작성으로 표준 테스트 통과 수 641→1,044개 향상
- Ekuma: Ebitengine 제작자의 순수 Go ES2026 JS 엔진(test262 99.99%, goja 대비 약 8배)
- GoLand 2026.3 & VS Code/Cursor 프리뷰, Wasm 리눅스 기반 브라우저 OCI 런타임 tabc

3. 튜토리얼 & 실전 경험담
- Alex Edwards의 2026년판 Go 툴링 총정리
- 컴파일러·링커 소스 코드로 살펴보는 //go:embed 동작 원리
- 100만 개 문자열을 16KB로 집계하는 확률적 자료구조 5종(Bloom Filter·HyperLogLog 등)
- Resend의 Node.js→Go 이메일 API 전환기, Go GUI 5종 비교, 컴파일러 PGO 내부 동작, Go 1.28 return {}, err 분석

16편의 전체 요약과 원문 링크는 프로필 링크의 웹 아카이브(golangkorea.github.io/social-posts/news/2026-11)와 GitHub에서 바로 확인하실 수 있습니다.

11월 소식 중 가장 기대되는 변화(json/v2, 제네릭 Set/Map, return {}, err 등)는 무엇인가요? 댓글로 알려주세요.

#Golang #Go언어 #GolangNews #GDGGolangKorea #Go128 #백엔드개발자 #오픈소스 #개발자커뮤니티

---

## Instagram 스토리 티저 문구 (링크 스티커용)

- 상단 문구: `Golang News 2026년 11월호 요약`
- 하단 문구: `Go 17주년 · json/v2 · 제네릭 Set/Map · Yaegi v2까지 7장 정리`
- 링크 스티커 URL: `https://golangkorea.github.io/social-posts/news/2026-11/`
